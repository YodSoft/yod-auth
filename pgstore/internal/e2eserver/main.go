// Command e2eserver serves AuthService for the Dart client's end-to-end tests. It is a test
// fixture, never an example of a deployment: it hands out the mail it would have sent, and
// Google ID tokens under its own key, over HTTP.
//
// With YODAUTH_TEST_DATABASE_URL set it runs on pgstore, in a fresh schema; otherwise on
// memstore. It prints the base URL on the first line of stdout once it is listening.
package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5/pgxpool"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/connectauth"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/idtoken"
	"github.com/YodSoft/yod-auth/mcpoauth"
	"github.com/YodSoft/yod-auth/password"
	"github.com/YodSoft/yod-auth/pgstore"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

// legacyToken stands for a hosted provider's ID token during a cut-over.
const legacyToken = "legacy-token"

type outbox struct {
	mu   sync.Mutex
	last map[string]yodauth.LinkMail
}

func (o *outbox) Enqueue(_ context.Context, m yodauth.LinkMail) error {
	if m.Kind != yodauth.MailLink {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.last[m.To] = m
	return nil
}

func (o *outbox) serveHTTP(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	m, ok := o.last[r.URL.Query().Get("to")]
	o.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": m.URL, "short_code": m.ShortCode})
}

type fallback struct{ subject string }

func (f fallback) Authenticate(_ context.Context, tok string) (yodauth.Principal, bool, error) {
	if tok != legacyToken {
		return yodauth.Principal{}, false, nil
	}
	return yodauth.Principal{Subject: f.subject, Kind: yodauth.KindSession}, true, nil
}

// googleClient is the audience of the Google ID tokens /test/google-token mints.
const googleClient = "e2e.apps.example.com"

// fakeGoogle mints the ID tokens Google would, under a key made at start-up, so the tests
// exercise the real verification path without reaching Google.
type fakeGoogle struct{ key *rsa.PrivateKey }

func (g fakeGoogle) serveHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	enc := func(v any) string {
		b, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b)
	}
	now := time.Now()
	head := enc(map[string]string{"alg": "RS256", "kid": "e2e", "typ": "JWT"})
	body := enc(map[string]any{
		"iss": idtoken.GoogleIssuer, "aud": googleClient, "sub": "g-" + q.Get("email"),
		"email": q.Get("email"), "email_verified": true, "nonce": q.Get("nonce"),
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})
	sum := sha256.Sum256([]byte(head + "." + body))
	sig, err := rsa.SignPKCS1v15(rand.Reader, g.key, crypto.SHA256, sum[:])
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, head+"."+body+"."+base64.RawURLEncoding.EncodeToString(sig))
}

func main() {
	ctx := context.Background()
	s, err := openStore(ctx)
	if err != nil {
		log.Fatal(err)
	}
	legacy, err := s.Identities.Create(ctx, yodauth.NewSubject{
		ID: "0190a000-0000-7000-8000-000000000001", Email: "legacy@example.com",
		EmailVerifiedAt: time.Now(), CreatedAt: time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	out := &outbox{last: map[string]yodauth.LinkMail{}}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	base := "http://" + ln.Addr().String()
	srv, err := connectauth.New(connectauth.Config{
		Store:   s,
		Session: session.Config{Prefix: "exs"},
		EmailLink: emaillink.Config{
			RedeemURL: "https://app.example.com/auth/link", Prefix: "exl", DefaultRoute: "home",
			Admission: yodauth.AdmitAll, Mailer: out,
		},
		AppOrigins: []string{"https://app.example.com"},
		ClientIP:   connectauth.PeerIP,
		Fallback:   fallback{legacy.ID},
		OAuth: &mcpoauth.Config{
			Issuer: base, Resource: base + "/mcp", ConsentURL: "https://app.example.com/connect",
			Clients: []mcpoauth.Client{{
				Name: "Example Assistant", ClientID: "https://assistant.example.net/client.json",
				RedirectURIs: []string{"https://assistant.example.net/callback"},
			}},
			Scopes:       []string{"read", "operate"},
			AccessPrefix: "exa", RefreshPrefix: "exr",
		},
		Password: &password.Config{},
		IDToken: &idtoken.Config{
			GoogleClientIDs: []string{googleClient},
			GoogleKeys:      &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(srv.Handler())
	mux.HandleFunc("GET /test/mail", out.serveHTTP)
	mux.HandleFunc("GET /test/google-token", fakeGoogle{key}.serveHTTP)
	api := srv.Middleware(mux)
	oauth := srv.OAuth().Handler()
	// The MCP endpoint answers with the caller's subject: enough to see the guard work.
	mcp := srv.OAuth().Guard("read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := yodauth.PrincipalFrom(r.Context())
		fmt.Fprint(w, p.Subject)
	}))
	fmt.Println(base)
	log.Fatal(http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/mcp":
			mcp.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/oauth/"), strings.HasPrefix(r.URL.Path, "/.well-known/"):
			oauth.ServeHTTP(w, r)
		default:
			api.ServeHTTP(w, r)
		}
	})))
}

func openStore(ctx context.Context) (store.Store, error) {
	url := os.Getenv("YODAUTH_TEST_DATABASE_URL")
	if url == "" {
		return memstore.New(nil), nil
	}
	schema := fmt.Sprintf("yodauth_e2e_%d", os.Getpid())
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		return store.Store{}, err
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE; CREATE SCHEMA "+schema); err != nil {
		return store.Store{}, err
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return store.Store{}, err
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return store.Store{}, err
	}
	if err := pgstore.Migrate(ctx, pool); err != nil {
		return store.Store{}, err
	}
	log.Printf("pgstore in schema %s", schema)
	return pgstore.New(pool), nil
}

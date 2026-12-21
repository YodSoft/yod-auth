package mcpoauth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
	"github.com/YodSoft/yod-auth/internal/uuid7"
	"github.com/YodSoft/yod-auth/store"
)

// tokenAnswer is the token endpoint's success body (RFC 6749 §5.1).
type tokenAnswer struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// sealedAnswer is what a retry within the grace window gets back.
type sealedAnswer struct {
	Access    string    `json:"a"`
	Refresh   string    `json:"r"`
	ExpiresAt time.Time `json:"e"`
}

type oauthError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("Pragma", "no-cache")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code string) {
	status := http.StatusBadRequest
	if code == "invalid_client" {
		status = http.StatusUnauthorized
	}
	writeJSON(w, status, oauthError{Error: code})
}

// tokenEndpoint is POST /oauth/token. Clients are public: they prove nothing but PKCE.
func (s *Server) tokenEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.allow(w, r) {
		return
	}
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/x-www-form-urlencoded" {
		fail(w, "invalid_request")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		fail(w, "invalid_request")
		return
	}
	f, ok := single(r.PostForm)
	if !ok {
		fail(w, "invalid_request")
		return
	}
	if s.clients[f["client_id"]] == nil {
		fail(w, "invalid_client")
		return
	}
	if res := f["resource"]; res != "" && res != s.cfg.Resource {
		fail(w, "invalid_target")
		return
	}
	var (
		ans  tokenAnswer
		code string
		err  error
	)
	switch f["grant_type"] {
	case "authorization_code":
		ans, code, err = s.exchange(r.Context(), f)
	case "refresh_token":
		ans, code, err = s.refresh(r.Context(), f)
	default:
		code = "unsupported_grant_type"
	}
	switch {
	case err != nil:
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	case code != "":
		fail(w, code)
	default:
		writeJSON(w, http.StatusOK, ans)
	}
}

// pkceOK checks the verifier (RFC 7636: 43 to 128 unreserved characters) against the challenge.
func pkceOK(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	for _, c := range verifier {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", c)) {
			return false
		}
	}
	sum := sha256.Sum256([]byte(verifier))
	return subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
}

// used records which grant a code produced, so a second presentation can revoke it (RFC 6749
// §4.1.2).
type used struct {
	Subject string `json:"s"`
	Grant   string `json:"g"`
}

func (s *Server) exchange(ctx context.Context, f map[string]string) (tokenAnswer, string, error) {
	c := f["code"]
	if c == "" {
		return tokenAnswer{}, "invalid_request", nil
	}
	b, ok, err := s.cfg.Store.Ephemeral.Take(ctx, key("code", c))
	if err != nil {
		return tokenAnswer{}, "", err
	}
	if !ok {
		return tokenAnswer{}, "invalid_grant", s.codeReused(ctx, c)
	}
	var rec code
	if json.Unmarshal(b, &rec) != nil {
		return tokenAnswer{}, "invalid_grant", nil
	}
	now := s.cfg.Now()
	grantID, err := uuid7.New(now, s.cfg.Random)
	if err != nil {
		return tokenAnswer{}, "", err
	}
	// Recorded before anything can fail, so even a presentation racing this one finds the grant.
	if err := s.put(ctx, key("used", c), used{Subject: rec.Subject, Grant: grantID}, s.cfg.AccessTTL); err != nil {
		return tokenAnswer{}, "", err
	}
	if f["client_id"] != rec.ClientID || f["redirect_uri"] != rec.RedirectURI || !pkceOK(f["code_verifier"], rec.Challenge) {
		return tokenAnswer{}, "invalid_grant", nil
	}
	sub, err := s.cfg.Store.Identities.ByID(ctx, rec.Subject)
	if err != nil {
		return tokenAnswer{}, "", err
	}
	if sub == nil || sub.Disabled() {
		return tokenAnswer{}, "invalid_grant", nil
	}
	access, accessHash, err := token.New(s.cfg.AccessPrefix, s.cfg.Random)
	if err != nil {
		return tokenAnswer{}, "", err
	}
	refresh, refreshHash, err := token.New(s.cfg.RefreshPrefix, s.cfg.Random)
	if err != nil {
		return tokenAnswer{}, "", err
	}
	g := store.GrantRow{
		ID: grantID, SubjectID: rec.Subject, ClientID: rec.ClientID, Resource: rec.Resource,
		Scopes: rec.Scopes, CreatedAt: now, LastUsedAt: now,
	}
	err = s.cfg.Store.OAuthGrants.Create(ctx, g,
		store.TokenRow{Hash: accessHash, GrantID: grantID, ExpiresAt: now.Add(s.cfg.AccessTTL)},
		store.TokenRow{Hash: refreshHash, GrantID: grantID, ExpiresAt: now.Add(s.cfg.RefreshTTL)})
	if errors.Is(err, store.ErrNotFound) {
		return tokenAnswer{}, "invalid_grant", nil // the subject was deleted meanwhile
	}
	if err != nil {
		return tokenAnswer{}, "", err
	}
	s.emit(ctx, yodauth.Event{Type: yodauth.EventGrantCreated, Subject: rec.Subject, GrantID: grantID, ClientID: rec.ClientID})
	return s.answer(access, refresh, now.Add(s.cfg.AccessTTL), rec.Scopes), "", nil
}

func (s *Server) codeReused(ctx context.Context, c string) error {
	b, ok, err := s.cfg.Store.Ephemeral.Get(ctx, key("used", c))
	if err != nil || !ok {
		return err
	}
	var u used
	if json.Unmarshal(b, &u) != nil {
		return nil
	}
	if _, err := s.cfg.Store.OAuthGrants.Revoke(ctx, u.Subject, u.Grant, "code_reused", s.cfg.Now()); err != nil {
		return err
	}
	s.emit(ctx, yodauth.Event{Type: yodauth.EventCodeReused, Subject: u.Subject, GrantID: u.Grant})
	return nil
}

func (s *Server) answer(access, refresh string, exp time.Time, scopes []string) tokenAnswer {
	return tokenAnswer{
		AccessToken: access, TokenType: "Bearer", RefreshToken: refresh,
		ExpiresIn: max(1, int64(exp.Sub(s.cfg.Now()).Seconds())), Scope: strings.Join(scopes, " "),
	}
}

func (s *Server) refresh(ctx context.Context, f map[string]string) (tokenAnswer, string, error) {
	old := f["refresh_token"]
	if !token.Has(old, s.cfg.RefreshPrefix) {
		return tokenAnswer{}, "invalid_grant", nil
	}
	now := s.cfg.Now()
	access, accessHash, err := token.New(s.cfg.AccessPrefix, s.cfg.Random)
	if err != nil {
		return tokenAnswer{}, "", err
	}
	refresh, refreshHash, err := token.New(s.cfg.RefreshPrefix, s.cfg.Random)
	if err != nil {
		return tokenAnswer{}, "", err
	}
	exp := now.Add(s.cfg.AccessTTL)
	// The scope is not known before Rotate reads the grant; the sealed copy carries none and the
	// grant's scopes are added when it is opened.
	sealed, err := s.seal(old, sealedAnswer{Access: access, Refresh: refresh, ExpiresAt: exp})
	if err != nil {
		return tokenAnswer{}, "", err
	}
	res, err := s.cfg.Store.OAuthGrants.Rotate(ctx, token.Hash(old), store.RotationRow{
		ClientID: f["client_id"], Resource: s.cfg.Resource,
		Access:  store.TokenRow{Hash: accessHash, ExpiresAt: exp},
		Refresh: store.TokenRow{Hash: refreshHash, ExpiresAt: now.Add(s.cfg.RefreshTTL)},
		Sealed:  sealed, At: now,
	})
	if err != nil {
		return tokenAnswer{}, "", err
	}
	g := res.Grant
	switch res.Outcome {
	case store.RotateRotated:
		return s.answer(access, refresh, exp, g.Scopes), "", nil
	case store.RotateReused:
		if now.Sub(res.UsedAt) <= s.cfg.Grace {
			if a, ok := s.open(old, res.Sealed); ok {
				// A client retrying after a lost response gets the same pair, not a second one.
				return s.answer(a.Access, a.Refresh, a.ExpiresAt, g.Scopes), "", nil
			}
		}
		// Anything else is a replay: the token leaked, and the whole grant goes.
		if _, err := s.cfg.Store.OAuthGrants.Revoke(ctx, g.SubjectID, g.ID, "refresh_reused", now); err != nil {
			return tokenAnswer{}, "", err
		}
		s.emit(ctx, yodauth.Event{Type: yodauth.EventRefreshReused, Subject: g.SubjectID, GrantID: g.ID, ClientID: g.ClientID})
		return tokenAnswer{}, "invalid_grant", nil
	default:
		return tokenAnswer{}, "invalid_grant", nil
	}
}

// sealKey derives the grace-window key from the old refresh token, so the stored answer is
// useless to anyone who reads the database without that token.
func sealKey(old string) (cipher.AEAD, error) {
	k, err := hkdf.Key(sha256.New, []byte(old), nil, "yodauth mcpoauth refresh grace", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (s *Server) seal(old string, a sealedAnswer) ([]byte, error) {
	aead, err := sealKey(old)
	if err != nil {
		return nil, err
	}
	plain, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(s.cfg.Random, nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plain, nil), nil
}

func (s *Server) open(old string, sealed []byte) (sealedAnswer, bool) {
	aead, err := sealKey(old)
	if err != nil || len(sealed) < aead.NonceSize() {
		return sealedAnswer{}, false
	}
	plain, err := aead.Open(nil, sealed[:aead.NonceSize()], sealed[aead.NonceSize():], nil)
	var a sealedAnswer
	if err != nil || json.Unmarshal(plain, &a) != nil {
		return sealedAnswer{}, false
	}
	return a, true
}

func writeBody(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }

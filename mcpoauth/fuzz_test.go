package mcpoauth_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/YodSoft/yod-auth/mcpoauth"
	"github.com/YodSoft/yod-auth/store"
)

// FuzzAuthorize feeds arbitrary query strings to /oauth/authorize. Whatever arrives, it never
// redirects anywhere but the consent screen or a registered redirect URI.
func FuzzAuthorize(f *testing.F) {
	f.Add(strings.TrimPrefix(authorizeQuery(), issuer+"/oauth/authorize?"))
	f.Add("client_id=" + url.QueryEscape(clientID) + "&redirect_uri=http%3A%2F%2F127.0.0.1%3A1%2Fcallback%3F")
	f.Add("redirect_uri=%2F%2Fevil.example&client_id=" + url.QueryEscape(clientID))
	e := setup(f)
	cfg := config(e.store, e.clock, &e.events)
	cfg.PerIP = store.Rule{Limit: 1 << 30, Window: time.Hour}
	srv, err := mcpoauth.New(cfg)
	if err != nil {
		f.Fatal(err)
	}
	h := srv.Handler()
	f.Fuzz(func(t *testing.T, raw string) {
		r := httptest.NewRequest(http.MethodGet, issuer+"/oauth/authorize", nil)
		r.URL.RawQuery = raw
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		loc := w.Header().Get("Location")
		if loc == "" {
			if w.Code == http.StatusTooManyRequests {
				t.Fatal("rate limited: the fuzzer would test nothing")
			}
			return
		}
		u, err := url.Parse(loc)
		if err != nil {
			t.Fatalf("unparsable Location %q", loc)
		}
		switch {
		case u.Host == "app.example.com" && u.Path == "/connect":
		case strings.HasPrefix(loc, redirect+"?"):
		case u.Scheme == "http" && u.Hostname() == "127.0.0.1" && u.Path == "/callback":
		default:
			t.Fatalf("redirected to %q from %q", loc, raw)
		}
	})
}

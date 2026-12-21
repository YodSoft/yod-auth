package idtoken

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
)

func urlQueryEscape(s string) string { return url.QueryEscape(s) }

// appleToken is what is kept, sealed, for RevokeApple: the refresh token and the client it was
// issued to, which the revoke call must name.
type appleToken struct {
	RefreshToken string `json:"r"`
	ClientID     string `json:"c"`
}

// clientSecret signs the ES256 JWT Apple takes as the client secret for one client ID.
func (f *Flow) clientSecret(clientID string) (string, error) {
	a := f.cfg.Apple
	now := f.cfg.Now()
	enc := func(v any) string {
		b, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b)
	}
	head := enc(map[string]string{"alg": "ES256", "kid": a.KeyID, "typ": "JWT"})
	body := enc(map[string]any{
		"iss": a.TeamID, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(),
		"aud": AppleIssuer, "sub": clientID,
	})
	digest := sha256.Sum256([]byte(head + "." + body))
	r, s, err := ecdsa.Sign(f.cfg.Random, a.PrivateKey, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return head + "." + body + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func (f *Flow) post(ctx context.Context, path string, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.cfg.Apple.Endpoint+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := f.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		// Apple's error bodies carry an error code, never a secret.
		return nil, fmt.Errorf("idtoken: apple %s: %d %s", path, res.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// keepAppleToken exchanges the authorization code for Apple's refresh token and keeps it sealed.
// A failure does not fail the sign-in, which already happened; it is reported, because without
// the token deleting the account cannot revoke the Apple sign-in.
func (f *Flow) keepAppleToken(ctx context.Context, subjectID, code string, c claims, web bool) {
	a := f.cfg.Apple
	if a.PrivateKey == nil {
		return
	}
	err := func() error {
		clientID := c.aud
		secret, err := f.clientSecret(clientID)
		if err != nil {
			return err
		}
		form := url.Values{"client_id": {clientID}, "client_secret": {secret}, "code": {code}, "grant_type": {"authorization_code"}}
		if web && a.RedirectURI != "" {
			form.Set("redirect_uri", a.RedirectURI)
		}
		body, err := f.post(ctx, "/auth/token", form)
		if err != nil {
			return err
		}
		var tr struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.Unmarshal(body, &tr); err != nil || tr.RefreshToken == "" {
			return errors.New("idtoken: apple answered no refresh token")
		}
		plain, _ := json.Marshal(appleToken{RefreshToken: tr.RefreshToken, ClientID: clientID})
		sealed, err := a.Sealer.Seal(plain)
		if err != nil {
			return err
		}
		if f.store.ExternalTokens == nil {
			return errors.New("idtoken: the store has no ExternalTokens")
		}
		return f.store.ExternalTokens.Put(ctx, subjectID, AppleIssuer, sealed)
	}()
	if err != nil {
		f.emit(ctx, yodauth.Event{Type: yodauth.EventAppleTokenFailed, Subject: subjectID, Err: err})
	}
}

// RevokeApple revokes the subject's Apple sign-in with the kept refresh token and forgets the
// token. It does nothing for a subject without one. connectauth.Server.DeleteSubject calls it
// first, and does not delete when it fails, so the product can retry.
func (f *Flow) RevokeApple(ctx context.Context, subjectID string) error {
	a := f.cfg.Apple
	if a == nil || a.PrivateKey == nil || f.store.ExternalTokens == nil {
		return nil
	}
	sealed, err := f.store.ExternalTokens.Get(ctx, subjectID, AppleIssuer)
	if err != nil || sealed == nil {
		return err
	}
	plain, err := a.Sealer.Open(sealed)
	if err != nil {
		return fmt.Errorf("idtoken: open apple token: %w", err)
	}
	var t appleToken
	if err := json.Unmarshal(plain, &t); err != nil {
		return fmt.Errorf("idtoken: apple token: %w", err)
	}
	secret, err := f.clientSecret(t.ClientID)
	if err != nil {
		return err
	}
	if _, err := f.post(ctx, "/auth/revoke", url.Values{
		"client_id": {t.ClientID}, "client_secret": {secret}, "token": {t.RefreshToken}, "token_type_hint": {"refresh_token"},
	}); err != nil {
		return err
	}
	if err := f.store.ExternalTokens.Delete(ctx, subjectID, AppleIssuer); err != nil {
		return err
	}
	f.emit(ctx, yodauth.Event{Type: yodauth.EventAppleRevoked, Subject: subjectID})
	return nil
}

type aesSealer struct {
	aead   cipher.AEAD
	random io.Reader
}

// NewAESSealer seals with AES-256-GCM under a 32-byte key the product keeps outside the
// database. Rotating the key needs a Sealer that can still open the old one.
func NewAESSealer(key []byte) (Sealer, error) {
	if len(key) != 32 {
		return nil, errors.New("idtoken: the sealing key must be 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return aesSealer{aead, rand.Reader}, nil
}

func (s aesSealer) Seal(plain []byte) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := io.ReadFull(s.random, nonce); err != nil {
		return nil, err
	}
	return s.aead.Seal(nonce, nonce, plain, nil), nil
}

func (s aesSealer) Open(sealed []byte) ([]byte, error) {
	n := s.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("idtoken: sealed value too short")
	}
	return s.aead.Open(nil, sealed[:n], sealed[n:], nil)
}

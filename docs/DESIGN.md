# yod-auth — design

Status: v0. Phase 1 (§15) is implemented; the rest is the contract later phases are built
against; change the document in the same change that changes the design.

## 1. What this is

A Go library that a product embeds to sign people in and to keep them signed in. It replaces a
hosted identity provider (Firebase Auth, Supabase Auth) in products built on:

- a Go backend serving ConnectRPC (plus a few plain HTTP routes),
- PostgreSQL,
- Flutter clients (web, Android, iOS) and, later, TypeScript web clients.

Each product runs its own copy inside its own backend process. There is no shared auth service.

### Non-goals

- **Not a hosted identity provider.** No admin console, no hosted login pages, no SAML. A product
  that needs enterprise SSO over SAML should put a real IdP in front (Keycloak) and talk OIDC to it.
- **Not authorization.** The library answers *who* is calling. Accounts, tenants, memberships,
  roles and invitations belong to the product. The library never stores a tenant or a role.
- **Not multi-tenant.** Isolation between customers of a product is the product's job, in its own
  tables. One embedding = one product = one user base.
- **No UI.** Every screen (sign-in, consent, "link sent") is the product's. The library returns
  typed outcomes; the product words them.

## 2. The boundary

```
            product                                   yod-auth
 ┌────────────────────────────────┐      ┌──────────────────────────────────────┐
 │ screens, copy, e-mail templates│      │ methods: e-mail link, password,      │
 │ accounts, roles, invitations   │◄────►│   ID-token (Google/Apple), passkey   │
 │ "may this subject sign in?"    │ hooks│ sessions, OAuth 2.1 server for MCP   │
 │ Store implementations (its ORM)│      │ ConnectRPC service + interceptor     │
 └────────────────────────────────┘      └──────────────────────────────────────┘
```

- **Subject.** Every person is a `Subject`: an opaque string id, stable forever. New subjects get a
  random UUIDv7 from the library. Imported subjects keep the id they had (a Firebase uid, a
  Supabase UUID), so every product row that points at a person keeps working. The library never
  parses a subject id.
- **Principal.** What the interceptor puts in the context of an authenticated call:
  `{Subject, SessionID, Method, AuthenticatedAt, Kind}` where `Kind` is `session` or `oauth_access`
  (an MCP assistant), and for `oauth_access` also `{ClientID, Scopes, GrantID}`.
- **Hooks** (interfaces the product passes in at construction):
  - `Admission.MaySignIn(ctx, AdmissionRequest) (Decision, error)` — called before a subject is
    created or a session issued. Invite-only products refuse unknown e-mails here. The request
    carries the method, the verified e-mail (if any) and whether the subject already exists.
  - `Mailer.SendLink(ctx, LinkMail) error` — the library builds the URL; the product renders and
    sends the e-mail.
  - `Events.Emit(ctx, Event)` — optional audit stream (signed in, session revoked, grant revoked,
    code reuse detected…). Never carries a secret.

## 3. Packages

| Package | Holds |
|---|---|
| `yodauth` (root) | `Subject`, `Principal`, typed errors and reasons, the hooks (`Admission`, `Mailer`, `Events`), e-mail normalisation. It imports no other package of the library, so every package can import it |
| `session` | opaque session tokens: issue, resolve, touch, revoke, list |
| `emaillink` | one-time links: start, redeem; purposes `sign_in`, `verify_email`, `change_email`, `invite` |
| `password` | Argon2id hashing (PHC strings), policy, rehash-on-verify, legacy verifiers (bcrypt) |
| `idtoken` | verify Google and Apple ID tokens from native and web sign-in; link by `(issuer, sub)` |
| `passkey` | WebAuthn registration and login (later phase, on `go-webauthn`) |
| `mcpoauth` | OAuth 2.1 authorization server for MCP clients (Claude, ChatGPT, …) |
| `connectauth` | `Server`, which wires the methods together from one `Config`; the ConnectRPC interceptor, the `yodauth.v1.AuthService` handler, HTTP middleware (CORS, cross-origin protection), cookies |
| `store` | the storage interfaces (§4) |
| `store/memstore` | in-memory implementation, for tests and examples |
| `authtest` | conformance suite every `Store` implementation must pass |
| `proto/yodauth/v1` | the wire contract; Dart and TypeScript clients are generated from it |
| `clients/dart` | Flutter package: session handling, link redemption, ID-token sign-in glue |

Dependencies are kept to: the standard library, `golang.org/x/crypto`, `golang.org/x/text` (NFC
normalisation of e-mails and passwords), `connectrpc.com/connect`, `google.golang.org/protobuf`
(generated code), `github.com/coreos/go-oidc/v3`, `golang.org/x/oauth2`, and later
`github.com/go-webauthn/webauthn`. A new dependency needs a reason in the PR. The module needs
Go 1.26 or later (`net/http.CrossOriginProtection`, and the current `connect` release).

## 4. Storage

The library ships **no SQL**. Products differ in ORM and migration tooling, and some forbid raw SQL.
The library defines narrow interfaces; the product implements them on its own database; the
`authtest` suite proves the implementation keeps the invariants the library relies on.

```go
type Identities interface {
    Create(ctx, NewSubject) (Subject, error)                // ErrExists on duplicate id or e-mail
    ByID(ctx, id string) (*Subject, error)                  // nil, nil when absent
    ByEmail(ctx, normalizedEmail string) (*Subject, error)
    ByExternal(ctx, issuer, sub string) (*Subject, error)
    LinkExternal(ctx, subjectID, issuer, sub string) error  // ErrExists if the pair is linked
    SetEmail(ctx, subjectID, normalizedEmail string, verifiedAt time.Time) error // ErrExists if taken
    SetEmailVerified(ctx, subjectID string, at time.Time) error
    Disable(ctx, subjectID string, at time.Time) error
}
// Disabled subjects are still returned, with DisabledAt set; the library refuses them
// (ErrDisabled). Writes on a missing subject return store.ErrNotFound.

type Sessions interface {
    Insert(ctx, SessionRow) error
    ByHash(ctx, hash []byte) (*SessionRow, error)
    Touch(ctx, hash []byte, at time.Time) error
    Delete(ctx, hash []byte) (bool, error)
    DeleteAllFor(ctx, subjectID string, except []byte) (int, error)
    ListFor(ctx, subjectID string) ([]SessionRow, error)
}

type Passwords interface {
    Get(ctx, subjectID string) (phc string, err error)      // "" when none
    Set(ctx, subjectID, phc string) error                   // also used by rehash-on-verify
}

type OAuthGrants interface { /* grants, access/refresh hashes, rotation, revocation — see §9 */ }

// Ephemeral is short-lived state with a TTL: pending OAuth requests, authorization codes,
// e-mail link codes, nonces. Take MUST read and delete atomically (GETDEL), because every
// single-use guarantee in this library rests on it.
type Ephemeral interface {
    Set(ctx, key string, value []byte, ttl time.Duration) error
    SetNX(ctx, key string, value []byte, ttl time.Duration) (bool, error)
    Get(ctx, key string) ([]byte, bool, error)
    Take(ctx, key string) ([]byte, bool, error)
}

type Limiter interface {
    Allow(ctx, key string, rule Rule) (bool, time.Duration, error)
}
```

`Ephemeral` can be Redis/Dragonfly or a Postgres table; `authtest` includes a concurrent test
that two `Take` calls for one key never both succeed.

The interfaces are grouped in a `store.Store` struct rather than one interface, so the parts can
live on different backends (`Ephemeral` and `Limiter` on Redis, the rest on the database).
`authtest.Run(t, factory)` hands the factory a clock; a store must take TTLs and rate windows from
it, which is how the suite tests expiry without sleeping.

Hashes stored are SHA-256 of the full token string (prefix included). No column ever holds a
usable secret.

## 5. Tokens

All bearer secrets have the same shape: `<prefix>_<base64url(32 random bytes)>`.

- The **prefix** is per product and per kind, configured, e.g. `hbs_` (session), `hba_` (OAuth
  access), `hbr_` (OAuth refresh). It lets the interceptor route a token without a lookup, lets
  secret scanners recognise a leaked token, and lets logs say which kind failed.
- 256 bits of entropy: a fast hash (SHA-256) is the right storage, a slow hash would only add a
  denial-of-service lever. Grover's algorithm leaves 128 bits.
- Compared in constant time wherever a comparison is not a hash lookup.
- Never logged. Logs may carry the prefix and the first 8 hex characters of the hash.

## 6. Sessions

A session is a server-side row; the token is a pointer to it.

- **Lifetime:** idle limit (default 30 days) and absolute limit (default 180 days). `Touch` writes
  at most once per `TouchEvery` (default 1 h) so a busy client does not write per request.
- **Revocation:** delete the row. Sign-out, "sign out everywhere", password change (all sessions
  except the current one), subject disabled (all).
- **Cap per subject** (default 20): issuing past it evicts the least recently used.
- **No refresh token for first-party clients.** The session token itself slides. Refresh tokens
  exist only in `mcpoauth`, where the spec requires them.
- **Step-up:** `Principal.AuthenticatedAt` lets the product require a recent sign-in before a
  sensitive action (change e-mail, delete account).

### Transport

- **Browser clients:** cookie `__Host-<name>`, `HttpOnly; Secure; SameSite=Lax; Path=/`, no
  `Domain` (host-only, set by the API host). The token never reaches JavaScript.
  - The API must answer CORS with the exact app origin and `Access-Control-Allow-Credentials:
    true`; `*` is incompatible with cookies and the library refuses to start with it.
  - CSRF: every cookie-authenticated request passes `net/http.CrossOriginProtection` with the app
    origin as the only trusted origin. ConnectRPC calls are POSTs, so they are always checked.
- **Native clients (Android, iOS) and CLIs:** `Authorization: Bearer <token>`, stored in the
  platform keystore (`flutter_secure_storage`).
- A request carrying both is refused (`ErrAmbiguousCredentials`), so a stale cookie can never
  shadow an explicit bearer or the other way round.
- **Which one a sign-in gets** is decided by the server, not asked of the client: a request with
  an `Origin` or `Sec-Fetch-Site` header comes from a browser and gets the cookie, with the token
  left out of the response; anything else gets the token in the response. A browser therefore
  never sees a token, whatever the page asks for.
- `SameSite=Lax` means the app and the API must be **same-site** (e.g. `app.example.com` and
  `api.example.com`); a browser does not send a Lax cookie on a cross-site `fetch`.
- **The interceptor fails closed.** Every procedure needs a principal except the ones listed as
  public (`StartEmailLink`, `RedeemEmailLink` and the product's own list). On a public procedure
  an invalid credential is ignored rather than refused, so a stale cookie never blocks signing in
  again.

## 7. E-mail links

The default method. Possession of the mailbox is the factor.

- `Start(email, purpose, continuePath)`:
  - Normalises the e-mail (trim, NFC, lowercase the domain; the local part keeps its case, which
    RFC 5321 lets a server treat as significant). Only a bare `local@domain` is accepted.
  - Rate limits per e-mail and per IP.
  - Asks `Admission.MaySignIn`.
  - Draws a 32-byte code and stores `hash → {email, purpose, continuePath}` in `Ephemeral` with a
    TTL: 15 min for `sign_in`, product-configured for `invite` (e.g. 7 days).
  - Calls `Mailer.SendLink` with `https://<app>/<redeemPath>#code=<code>`. The code travels in the
    fragment, so it never reaches a server log, a proxy or a `Referer`.
  - **Answers the same whether or not the e-mail is known or admitted** (no account enumeration).
    The refusal is visible only in `Events` and logs.
- **Mail scanners.** Corporate mail security (Outlook Safe Links and similar) fetches links
  before the person does. Redemption is therefore never a GET: the link opens an app page that
  shows the address and a button; the button calls `Redeem(code)`. A scanner that renders
  JavaScript and clicks is out of scope; the code survives a plain fetch.
- `Redeem(code)`:
  - `Take`s the code; single use.
  - Resolves or creates the subject (asking `Admission` again: the answer may have changed in
    15 min).
  - Marks the e-mail verified and issues a session.
  - An unknown, used or expired code gives one error, `ErrLinkGone`; the product words it ("ask
    for a new link").
- Cross-device redemption (requested on a laptop, opened on a phone) is allowed: the session goes
  to the device that redeems.
- **Mail failures answer like success.** A `Mailer` error is reported in `Events`, never to the
  caller, for the same no-enumeration reason; a `Mailer` should enqueue rather than send inline,
  so timing tells nothing either.
- **Purposes:**
  - `sign_in` and `invite` resolve or create the subject and issue a session. `invite` is started
    only by the product's own code (`connectauth.Server.Links()`), never through the API.
  - `verify_email` needs a signed-in caller and the subject's current address; redemption marks it
    verified, and fails with `ErrLinkGone` if the address changed meanwhile. It issues no session.
  - `change_email` needs a signed-in caller. A taken address gets no link and the same answer.
    Redemption works only for the subject that asked; anyone else consumes the link and gets
    `ErrLinkGone`, so a forwarded link dies for everyone.
- `continuePath` must be an absolute path on the app (`/…`); anything a browser could read as
  another origin (`//host`, `/\host`, a scheme, control characters) is refused, so it can never be
  an open redirect.

## 8. Passwords (optional method)

- **Algorithm:** Argon2id, stored as a PHC string:
  `$argon2id$v=19$m=19456,t=2,p=1$<salt b64>$<hash b64>` (OWASP minimum; configurable upward).
  - Base64 is standard alphabet without padding, as libsodium, PHP `password_hash`, Python
    `argon2-cffi`, Node `argon2` and Spring's `Argon2PasswordEncoder` read it.
  - A test verifies hashes produced by libsodium, so the format can never drift into a private
    dialect.
- **Rehash on verify:** a successful verification whose stored parameters (or algorithm) are below
  the current policy rewrites the hash in the same call.
- **Legacy verifiers** are pluggable by PHC prefix. `bcrypt` (`$2a$`, `$2b$`, `$2y$`) ships, for
  importing from Supabase. A legacy hash is replaced by Argon2id at the first successful sign-in.
- **Policy** (defaults follow NIST SP 800-63B-4):
  - Minimum 15 characters when the password is the only factor; the product may lower it to 8
    when it enforces a second factor.
  - Maximum 256 bytes after NFC normalisation; longer is refused before hashing.
  - No composition rules.
  - A blocklist hook (`Blocklist.Contains(ctx, password, context)`) where the product adds common
    and breached passwords and context words (the product's name, the person's e-mail and business
    name).
- **Concurrency bound:** a semaphore caps concurrent hash computations (default 4). Each costs
  ~19 MiB; unbounded, a burst of sign-ins is a memory exhaustion attack.
- Failed attempts are rate limited per subject and per IP. Lockout is time-based, never permanent
  (a permanent lockout is a denial-of-service on the victim).
- **Reset is an e-mail link** with purpose `reset_password`. A completed reset revokes every
  session of the subject.

## 9. OAuth 2.1 server for MCP clients (`mcpoauth`)

Implements the authorization side of the MCP authorization spec for a product that exposes an
MCP server, so assistants can act for a person with a token the person granted and can revoke.

- **Metadata:**
  - RFC 9728 protected resource metadata at `/.well-known/oauth-protected-resource`.
  - RFC 8414 authorization server metadata at `/.well-known/oauth-authorization-server`.
  - `client_id_metadata_document_supported: true`.
- **Clients are an allowlist.** Each entry is `{Name, ClientID (https URL), RedirectURIs}`. A
  request is recognised by the exact `redirect_uri` and must carry the matching `client_id`.
  - No dynamic registration.
  - No fetching of client metadata documents (no SSRF surface) in v0. Fetching CIMD with an SSRF
    guard is a possible later extension, behind configuration.
- **Authorization code + PKCE (S256 only),** `resource` (RFC 8707) checked against the configured
  resource, `iss` in every redirect (RFC 9207), `state` echoed.
- **Consent is the product's screen.**
  1. `/oauth/authorize` validates the request, stores it in `Ephemeral` (10 min), sets a
     browser-binding cookie, and redirects to the product's consent URL with the request id.
  2. The product's screen, signed in with a normal session, calls `Decide(requestID, allow,
     scopes)`; the library answers a one-use ticket (2 min).
  3. The screen sends the browser to `/oauth/authorize/complete?request=…&ticket=…`.
  4. That route checks the binding cookie, takes the request, and redirects to the client with a
     code.

  The binding means a consent link forwarded to someone else yields no code.
- **Codes:** 60 s, single use. A second presentation revokes the grant the first one produced
  (RFC 6749 §4.1.2).
- **Tokens:** opaque, prefixed. Access tokens last 1 h. Refresh tokens rotate on every use.
  - Presenting the previous refresh token within a short grace window (default 30 s, to survive a
    client retry after a lost response) returns the same new pair. The pair is sealed with a key
    derived from the old token, so the stored copy is useless without it.
  - Any other reuse revokes the whole grant.
- **Grants** are first-class rows `{ID, Subject, ClientID, Scopes, CreatedAt, LastUsedAt,
  RevokedAt, RevokedReason}`, so the product can show "connected assistants" with a revoke button.
- **Scopes** are declared by the product (`read`, `operate`, …). The library enforces that a token
  is used only within its granted scopes only where the product asks (`Principal.Scopes`); what a
  scope allows is the product's rule.

## 10. ID-token sign-in: Google and Apple (`idtoken`)

- **Native** (Android, iOS, and web with Google Identity Services):
  1. The client asks the server for a nonce (`Ephemeral`, 10 min, single use).
  2. It runs the platform SDK with it, then sends the ID token to `SignInWithIDToken`.
- **Verification:** signature against the issuer's JWKS (cached by `go-oidc`), `iss`, `aud` ∈ the
  configured client IDs (one per platform), `exp`/`iat` with bounded skew, and the nonce. Google
  echoes the raw nonce; Apple echoes its SHA-256, and the library knows which.
- **Linking:** a subject is found by `(iss, sub)`. Linking to an existing subject by e-mail happens
  only when the token says `email_verified` and the subject's e-mail is verified too. Apple
  private-relay addresses are treated as distinct e-mails.
- **Apple account deletion:** the App Store requires revoking the Apple token when an account is
  deleted.
  - The library exchanges the authorization code at sign-in for an Apple refresh token, stored
    encrypted by the product's key.
  - `RevokeApple(subject)` calls Apple's revoke endpoint with a client secret JWT (ES256) built
    from the configured key.
- A redirect-based web flow (authorization code + PKCE via `x/oauth2`) covers providers without a
  web SDK.

## 11. Wire contract

`proto/yodauth/v1/auth.proto`, service `AuthService`. Each phase adds its RPCs; phase 1 ships
`StartEmailLink`, `RedeemEmailLink`, `GetSession`, `ListSessions`, `RevokeSession` and `SignOut`.
The full set:

- `StartEmailLink`, `RedeemEmailLink`
- `GetIDTokenNonce`, `SignInWithIDToken`
- `SignInWithPassword`, `SetPassword`, `StartPasswordReset`
- `GetSession`, `ListSessions`, `RevokeSession`, `SignOut`
- `GetOAuthRequest`, `DecideOAuthRequest`, `ListGrants`, `RevokeGrant`

Errors are Connect codes plus a typed detail (`yodauth.v1.Failure{reason, retry_after}`), so
clients branch on a reason enum and never on a message. The reason numbers equal
`yodauth.Reason`'s and are never renumbered. An error that is not typed reaches the wire as a bare
`internal`, because its text may name internals.

The OAuth endpoints and `/.well-known/*` are plain HTTP routes the product mounts beside its
ConnectRPC handlers.

## 12. Clients

- **Dart (`clients/dart`, package `yod_auth`)**
  - Generated Connect client.
  - A `SessionStore` (web: nothing, the cookie does it; mobile: secure storage).
  - Link redemption from the URL fragment.
  - Helpers for `google_sign_in` / `sign_in_with_apple` that fetch the nonce and call
    `SignInWithIDToken`.
  - It has no widgets.
- **TypeScript** is generated with `connect-es` when the first TypeScript product adopts the
  library.

## 13. Migrating a product off a hosted provider

- **Identities** are imported with their existing ids as subjects.
- **Firebase password hashes are not imported** (Firebase uses a modified scrypt). Those people
  sign in once by e-mail link.
- **Supabase bcrypt hashes are imported as they are** and upgraded on first sign-in (§8).
- **Social links** are imported as `(issuer, sub)` rows.
- **During the cut-over** the product's interceptor may accept the old provider's tokens beside
  the library's for a fixed window. The library offers a `Fallback` authenticator hook for that;
  the product removes it when the window ends.

## 14. Engineering rules

- **Every invariant** (single-use, rotation, revocation, binding) has a test that fails without the
  code that keeps it, plus a line in `authtest` if a `Store` could break it.
- **Fuzz tests** cover every parser of untrusted input: PHC strings, token strings, OAuth query
  and form, ID-token claims.
- **CI:** `go vet`, `staticcheck`, `govulncheck`, `-race`.
- **Clock and randomness are injected** (`Now func() time.Time`, `Random io.Reader`); no test
  sleeps.
- **Every unauthenticated endpoint has a rate limit**, and the library refuses to start without a
  `Limiter`.
- **Releases:**
  - Semantic versions, and a CHANGELOG entry per change.
  - v0.x until two products run it in production.
  - A published tag is immutable (the Go module proxy keeps it); a bad release is fixed with a new
    version and a `retract` directive.
- **Security reports** go through GitHub private vulnerability reporting (`SECURITY.md`).

## 15. Phases

1. **Core:** `Subject`, `session`, `emaillink`, `connectauth` (cookie + bearer, CSRF, CORS
   check), `store` + `memstore` + `authtest`, proto, Dart client.
   This is enough for a product that signs in only by e-mail link.
2. **`mcpoauth`.**
3. **`idtoken`:** Google, then Apple with revocation.
4. **`password`** with the bcrypt legacy verifier.
5. **`passkey`.**
6. **TypeScript client.**

## 16. Open questions

- Ship a reference PostgreSQL `Store` (pgx + plain migrations) for products without an ORM, or
  keep only interfaces? Two implementations double the maintenance; `authtest` bounds the risk.
- Default idle and absolute session limits for consumer vs. business products.
- Whether `Ephemeral` on Postgres needs a sweeper, or relies on `expires_at` checks plus a periodic
  delete the product schedules.

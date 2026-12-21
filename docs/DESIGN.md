# yod-auth — design

Status: v0. Phases 1 to 4 (§15), the whole of v0, are implemented; §17 records what implementing them decided. This document is the contract; change it in the same change that changes the design.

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
  `{Subject, Kind, Method}` and then, by kind:
  - `session`: `{SessionID, AuthenticatedAt}`.
  - `oauth_access` (an MCP assistant): `{GrantID, ClientID, Scopes, Resource}`. `AuthenticatedAt`
    is unset, so no step-up check (§6) can ever pass on an assistant's token.
- **Hooks** (interfaces the product passes in at construction):
  - `Admission.MaySignIn(ctx, AdmissionRequest) (Decision, error)` — called before a subject is
    created or a session issued. Invite-only products refuse unknown e-mails here. The request
    carries the method, the purpose, the verified e-mail (if any), the ID-token issuer and hosted
    domain (`hd`) when there is one, and whether the subject already exists.
  - `Mailer.Enqueue(ctx, LinkMail) error` — the library builds the URL; the product renders the
    e-mail and **queues** it. Sending inline is a contract violation: the time it takes would
    tell an attacker which addresses are admitted (§7).
  - `Events.Emit(ctx, Event)` — optional audit stream (signed in, session revoked, grant revoked,
    code reuse detected…). Never carries a secret.
  - `OnSubjectCreated(ctx, Subject) error` — runs inside the same transaction as
    `Identities.Create` (§4), so the product's own rows (a profile, a membership) commit or roll
    back with the subject.
- **Required configuration** beyond the stores: `ClientIP func(*http.Request) netip.Addr` with the
  product's trusted-proxy rule. Behind a reverse proxy `RemoteAddr` is the proxy, and a per-IP
  limit keyed on it throttles everyone at once. The library refuses to start without it.

## 3. Packages

| Package | Holds |
|---|---|
| `yodauth` (root) | `Subject`, `Principal`, typed errors and reasons, the hooks, `NormalizeEmail`, `RequireRecentSignIn`. It imports no other package of the library (§17) |
| `session` | opaque session tokens: issue, resolve, touch, revoke, list |
| `emaillink` | one-time links and codes: start, describe, redeem; purposes `sign_in`, `change_email`, `reset_password` |
| `password` | Argon2id hashing (PHC strings), policy, rehash-on-verify, legacy verifiers (bcrypt) |
| `idtoken` | verify Google and Apple ID tokens; link by `(issuer, sub)` |
| `passkey` | WebAuthn registration and login (after v0, on `go-webauthn`) |
| `mcpoauth` | OAuth 2.1 authorization server for MCP clients (Claude, ChatGPT, …) and the guard for the MCP endpoint itself |
| `connectauth` | `Server`, which wires the rest from one `Config` and holds `RevokeAll`, `DisableSubject` and `DeleteSubject`; the ConnectRPC interceptor, the `yodauth.v1.AuthService` handler, cookies, the HTTP middleware (CORS, cross-origin protection, client address) |
| `store` | the storage interfaces (§4) |
| `store/memstore` | in-memory implementation, for tests and examples |
| `authtest` | conformance suite every `Store` implementation must pass |
| `proto/yodauth/v1` | the wire contract; Dart and TypeScript clients are generated from it |
| `clients/dart` | Flutter package: session handling, link redemption, ID-token sign-in glue |
| `pgstore` (own `go.mod`) | reference PostgreSQL `Store` on `pgx` with plain migrations (§4) |

Dependencies are kept to: the standard library, `golang.org/x/crypto`, `golang.org/x/net/idna`,
`golang.org/x/text/unicode/norm`, `connectrpc.com/connect`, `google.golang.org/protobuf` (the
generated wire code), `github.com/coreos/go-oidc/v3`, and later `github.com/go-webauthn/webauthn`.
The module needs Go 1.27. `pgstore` adds `pgx` in its own module, so products that
bring their own `Store` never download it. A new dependency needs a reason in the PR. CI builds with the latest Go 1.27
patch release, because `govulncheck` reports the standard library fixes of every earlier one.

## 4. Storage

The library ships **no SQL in the main module**. Products differ in ORM and migration tooling,
and some forbid raw SQL. The library defines narrow interfaces; the product implements them on
its own database; the `authtest` suite proves the implementation keeps the invariants the library
relies on.

```go
// Tx runs fn in one database transaction; every Store call made with the ctx it passes joins it.
type Tx interface {
    InTx(ctx, fn func(ctx context.Context) error) error
}

type Identities interface {
    Create(ctx, NewSubject) (Subject, error)                // ErrExists on duplicate e-mail/link
    ByID(ctx, id string) (*Subject, error)                  // nil, nil when absent
    ByEmail(ctx, normalizedEmail string) (*Subject, error)
    ByExternal(ctx, issuer, sub string) (*Subject, error)
    LinkExternal(ctx, subjectID, issuer, sub string) error
    UnlinkAllExternal(ctx, subjectID string) error
    SetEmail(ctx, subjectID, normalizedEmail string, verifiedAt time.Time) error
    SetEmailVerified(ctx, subjectID string, at time.Time) error
    Disable(ctx, subjectID string, at time.Time) error      // disabled subjects resolve to ErrDisabled
    Delete(ctx, subjectID string) error                     // removes the subject and everything below
}

type Sessions interface {
    Insert(ctx, SessionRow) error
    ByHash(ctx, hash []byte) (*SessionRow, error)
    Touch(ctx, hash []byte, at time.Time) error
    Delete(ctx, hash []byte) error
    DeleteFor(ctx, subjectID, sessionID string) (bool, error) // scoped: an id alone never deletes
    DeleteAllFor(ctx, subjectID string, exceptSessionID string) (int, error)
    ListFor(ctx, subjectID string) ([]SessionRow, error)
}

type Passwords interface {
    Get(ctx, subjectID string) (phc string, err error)      // "" when none
    Set(ctx, subjectID, phc string) error                   // set or reset: unconditional
    Replace(ctx, subjectID, oldPHC, newPHC string) (bool, error) // rehash: only if still oldPHC
    Delete(ctx, subjectID string) error
}

type OAuthGrants interface {
    Create(ctx, GrantRow, access, refresh TokenRow) error
    ByAccessHash(ctx, hash []byte) (*TokenRow, *GrantRow, error)
    // Rotate atomically: marks the old refresh used, stores the new pair and the sealed answer
    // for the grace window, and reports what it found (with the sealed answer when the token
    // was already used). One transaction; see §9.
    Rotate(ctx, oldRefreshHash []byte, next RotationRow) (RotateResult, error)
    Revoke(ctx, subjectID, grantID, reason string, at time.Time) (bool, error) // scoped, like DeleteFor
    RevokeAllFor(ctx, subjectID string, reason string, at time.Time) (int, error)
    ListFor(ctx, subjectID string) ([]GrantRow, error)
}

// ExternalTokens holds provider tokens the library must keep (Apple's refresh token, needed to
// revoke on account deletion). Values arrive already encrypted with the product's key.
type ExternalTokens interface {
    Put(ctx, subjectID, issuer string, sealed []byte) error // replaces; ErrNotFound without the subject
    Get(ctx, subjectID, issuer string) ([]byte, error)       // nil, nil when there is none
    Delete(ctx, subjectID, issuer string) error              // a missing one is not an error
}

// Ephemeral is short-lived state with a TTL: pending OAuth requests, authorization codes,
// e-mail link codes, nonces. Take MUST read and delete atomically (GETDEL), because every
// single-use guarantee in this library rests on it.
type Ephemeral interface {
    Set(ctx, key string, value []byte, ttl time.Duration) error
    SetNX(ctx, key string, value []byte, ttl time.Duration) (bool, error)
    Get(ctx, key string) ([]byte, bool, error)
    Take(ctx, key string) ([]byte, bool, error)
    Incr(ctx, key string, ttl time.Duration) (int64, error) // attempt counters, link generations
}

type Limiter interface {
    Allow(ctx, key string, rule Rule) (bool, time.Duration, error)
}
```

- **Atomicity the library relies on**, each with a concurrent `authtest` case: two `Take`s of one
  key never both succeed; two `Rotate`s of one refresh hash never both rotate; a `Replace` racing
  a `Set` never restores the old hash; `DeleteFor` with another subject's session id deletes
  nothing.
- **`Ephemeral` on Redis/Dragonfly** maps directly. **On PostgreSQL** correctness comes from
  checking `expires_at` in every statement, never from a sweeper: `Take` is
  `DELETE … WHERE key = $1 AND expires_at > now() RETURNING value`, and `SetNX` upserts only over
  an expired row. `authtest` asserts that expired rows are invisible to every method. Space is
  reclaimed by an exported `Sweep(ctx, batch)` that the product schedules.
- **`memstore` proves little about concurrency** (one mutex passes every race test). `pgstore`
  runs `authtest` against a real PostgreSQL in CI, and a product with its own `Store` runs the
  same suite against its own database.
- Hashes stored are SHA-256 of the full token string (prefix included). No column ever holds a
  usable secret.
- **`RevokeAll(subject)`** deletes every session and revokes every OAuth grant of a subject in one
  transaction. Reset, disable and "sign out everywhere" all go through it, so an assistant an
  attacker connected does not survive the remedy.

## 5. Tokens

All bearer secrets have the same shape: `<prefix>_<base64url(32 random bytes)>`.

- The **prefix** is per product and per kind, configured, e.g. `xxs_` (session), `xxa_` (OAuth
  access), `xxr_` (OAuth refresh). It lets the interceptor route a token without a lookup, lets
  secret scanners recognise a leaked token, and lets logs say which kind failed.
- 256 bits of entropy: a fast hash (SHA-256) is the right storage, a slow hash would only add a
  denial-of-service lever. Grover's algorithm leaves 128 bits.
- Compared in constant time wherever a comparison is not a hash lookup.
- Never logged. Logs may carry the prefix and the first 8 hex characters of the hash.

## 6. Sessions

A session is a server-side row; the token is a pointer to it.

- **Lifetime** depends on the transport, not on the product:

  | Client | Idle | Absolute |
  |---|---|---|
  | Browser (cookie) | 7 days | 30 days |
  | Native (bearer) | 30 days | 180 days |

  Both are configurable; a product handling sensitive personal data should go lower (24 h idle on
  the web). `Touch` writes at most once per `TouchEvery` (default 1 h), and a touch re-issues the
  cookie so its `Max-Age` follows the sliding expiry.
- **Revocation:** sign-out deletes the row; "sign out everywhere", password reset and disabling a
  subject go through `RevokeAll` (§4); a password change keeps the current session only.
- **Cap per subject** (default 20): issuing past it evicts the least recently used.
- **No refresh token for first-party clients.** The session token itself slides. Refresh tokens
  exist only in `mcpoauth`, where the spec requires them.
- **Step-up:** `Principal.AuthenticatedAt` lets the product require a recent sign-in (default 10
  minutes) before a sensitive action (change e-mail, delete account, connect an assistant).

### Who may call what

- The interceptor **refuses `oauth_access` principals by default.** The product lists the
  procedures an assistant may call (in practice: only the MCP endpoint, which is plain HTTP and
  guarded by `mcpoauth`, §9). `AuthService` never accepts an assistant's token, whatever the list
  says, so a leaked one-hour read token cannot set a password, change an e-mail or approve
  another assistant.
- An access token is accepted only for the resource it was issued for (§9).

### Transport

- **Browser clients:** cookie `__Host-<name>`, `HttpOnly; Secure; SameSite=Lax; Path=/`, no
  `Domain` (host-only, set by the API host). The token never reaches JavaScript.
  - This works when the web app and the API are on the **same site** (`app.example.com` and
    `api.example.com`): a Lax cookie rides a credentialed cross-origin fetch between them. Across
    sites (different registrable domains) it does not, and the library does not try.
  - **CORS:** `connectauth` exports the CORS handler, and the product must use it rather than its
    own or its proxy's. It answers preflights itself, echoes only origins on an exact allow-list,
    sends `Access-Control-Allow-Credentials: true` and `Vary: Origin`, and refuses to start with
    `*` or with an empty list. A reverse proxy in front must pass CORS through untouched; a proxy
    that answers preflights or overwrites `Access-Control-Allow-Origin` breaks sign-in in
    production while development passes.
  - The Dart client sets `credentials: "include"` on web; Connect's default (`same-origin`) never
    sends the cookie to an API on another origin.
  - A CI probe in each product sends a real preflight and a credentialed request through the
    public hostname, because only that path shows what the proxy does.
  - **Safari** caps cookies set by a host whose IP address differs from the page's to 7 days.
    Serving the app and the API from the same front door avoids it; an app on a CDN with the API
    elsewhere gets weekly sign-outs on Safari.
  - **CSRF:** every cookie-authenticated request passes `net/http.CrossOriginProtection` with the
    app origins as the only trusted ones. That check lets every `GET` through, and connect-go
    serves `GET` for procedures marked `NO_SIDE_EFFECTS`, so the interceptor **refuses `GET`
    under cookie authentication** outright.
- **Native clients (Android, iOS) and CLIs:** `Authorization: Bearer <token>`, stored in the
  platform keystore (`flutter_secure_storage`).
- A request carrying a library cookie **and** a library bearer is refused
  (`ErrAmbiguousCredentials`), so a stale cookie can never shadow an explicit bearer or the other
  way round. A bearer that only the cut-over `Fallback` recognises (§13) is ignored when a library
  credential is present.

## 7. E-mail links

The default method. Possession of the mailbox is the factor.

- **Normalisation** (`NormalizeEmail`, exported so the product stores the same form): trim, NFC,
  lowercase the whole address, domain to ASCII with IDNA. Lowercasing the local part departs from
  RFC 5321 and matches every mailbox provider in practice; two rows for `Ana@` and `ana@` are the
  worse failure.
- **Purpose is fixed by the entry point, never taken from an anonymous caller:**
  - `StartEmailLink` (public RPC) starts `sign_in` only. `reset_password` has its own public RPC.
  - `change_email` needs a session with a recent sign-in (§6), sends the link to the new address
    and a notice to the old one.
  - Invitations are the product's: its invite e-mail opens the product's sign-in screen with the
    address filled in, and the person asks for a normal link there. There is no long-lived invite
    code.
- **Where the person lands afterwards** is a route **name** from a product allow-list
  (`"home"`, `"connect-assistant"`), never a path or URL. A free path is an open redirect inside
  the product's own e-mail (`//evil.example`).
- `Start`:
  - Rate limits per e-mail and per client IP.
  - Asks `Admission.MaySignIn`.
  - Draws a 32-byte code and a 6-digit short code, and stores `hash → {email, purpose, route,
    flowID, generation}` in `Ephemeral` with a 15-minute TTL. Nothing lives longer.
  - Enqueues the mail with `https://<app>/<redeemPath>#code=<code>` and the short code.
  - **Answers the same, in the same time, whether or not the e-mail is known or admitted** (no
    account enumeration): both branches do the same work up to the queue, and the queue is the
    only difference. The refusal is visible only in `Events` and logs.
  - Returns a `flowID` to the device that asked.
- **The fragment protects less than it seems.** It never reaches the API's own logs or a
  `Referer`, but link rewriters (Microsoft Safe Links and similar) copy the whole URL, fragment
  included, into their own query string and click logs. That is why codes live 15 minutes, and
  why nothing long-lived ever travels in a link.
- **Mail scanners** fetch links before the person does. Redemption is therefore never a `GET`: the
  link opens an app page that calls `DescribeEmailLink(code)` (masked address and purpose, does
  not spend the code, rate limited) and shows a button; the button calls `Redeem(code)`. A
  scanner that renders JavaScript and clicks is out of scope.
- **The short code** covers what links cannot: rewriters stop a link from opening a mobile app
  (universal/app links), and some people read mail on another device. `RedeemShortCode(flowID,
  code)` works only with the `flowID` of the `Start` that sent it, allows 5 tries per flow
  (`Ephemeral.Incr`), and then the flow is dead.
- `Redeem`:
  - `Take`s the code; single use.
  - Checks the generation: every completed redeem for an address bumps it, so the other links
    still in that inbox die with it.
  - Resolves or creates the subject (asking `Admission` again: the answer may have changed in
    15 min), inside `Tx` with `OnSubjectCreated`.
  - **When it verifies an address for the first time** on a subject that existed unverified, it
    removes that subject's password and external links before marking it verified. Otherwise
    whoever registered the address first keeps a way in.
  - Marks the e-mail verified and issues a session.
  - An unknown, used or expired code gives one error, `ErrLinkGone`; the product words it ("ask
    for a new link").
- Cross-device redemption (requested on a laptop, opened on a phone) is allowed: the session goes
  to the device that redeems.

## 8. Passwords (optional method)

- **Algorithm:** Argon2id, stored as a PHC string:
  `$argon2id$v=19$m=19456,t=2,p=1$<salt b64>$<hash b64>` (OWASP minimum; configurable upward).
  - Base64 is standard alphabet without padding, as libsodium, PHP `password_hash`, Python
    `argon2-cffi`, Node `argon2` and Spring's `Argon2PasswordEncoder` read it.
  - A test verifies hashes produced by libsodium, so the format can never drift into a private
    dialect.
  - The parser refuses parameters above configured caps (memory, time, parallelism), so a
    planted hash cannot make one verification cost gigabytes.
- **Rehash on verify:** a successful verification whose stored parameters (or algorithm) are below
  the current policy writes the new hash with `Passwords.Replace`, which succeeds only if the
  stored hash is still the one verified. A reset that landed in between wins.
- **Legacy verifiers** are pluggable by PHC prefix. `bcrypt` ships, for importing from Supabase:
  - `$2a$`, `$2b$`, `$2y$` are accepted; `$2x$` (the broken-implementation marker) is refused.
  - The cost is capped when parsing.
  - Legacy hashes are verified on the raw bytes the person typed, before the normalisation that
    new hashes use, because that is what the old system hashed.
  - Input over 72 bytes is refused for bcrypt (`x/crypto/bcrypt` does not check it).
  - A legacy hash is replaced by Argon2id at the first successful sign-in.
- **Policy** (defaults follow NIST SP 800-63B-4):
  - Minimum 15 characters when the password is the only factor; the product may lower it to 8
    when it enforces a second factor.
  - Maximum 256 bytes after normalisation; longer is refused before hashing.
  - No composition rules.
  - A blocklist hook (`Blocklist.Contains(ctx, password, context)`) where the product adds common
    and breached passwords and context words (the product's name, the person's e-mail and business
    name).
- **Concurrency bound:** a semaphore caps concurrent hash computations (default 4). Each costs
  ~19 MiB; unbounded, a burst of sign-ins is a memory exhaustion attack. Acquisition is bounded
  (a try with a short timeout that answers "busy, retry"), and one acquisition covers verify and
  rehash together.
- **Unknown e-mails cost the same:** a sign-in for an address with no password verifies against a
  dummy hash, so timing does not reveal which addresses exist.
- Failed attempts are rate limited per subject and per client IP. Lockout is time-based, never
  permanent (a permanent lockout is a denial-of-service on the victim).
- **Reset is an e-mail link** with purpose `reset_password`. A completed reset calls `RevokeAll`
  (§4): every session and every assistant grant. Redeeming it also removes the password and signs
  the person in, so the app asks for a new one with `SetPassword` (§17, phase 4).

## 9. OAuth 2.1 server for MCP clients (`mcpoauth`)

Implements the authorization side of the MCP authorization spec, and the resource-server checks
for the MCP endpoint, for a product that exposes an MCP server, so assistants can act for a
person with a token the person granted and can revoke.

- **Metadata:**
  - RFC 9728 protected resource metadata at `/.well-known/oauth-protected-resource` **and** at
    the path-suffixed form for the MCP endpoint (`/.well-known/oauth-protected-resource/mcp`),
    which current clients try first.
  - RFC 8414 authorization server metadata at `/.well-known/oauth-authorization-server`.
  - `client_id_metadata_document_supported: true`.
- **Clients are an allowlist.** Each entry is `{Name, ClientID (https URL), RedirectURIs}`. A
  request is recognised by the exact `redirect_uri` and must carry the matching `client_id`.
  - A loopback redirect (`http://127.0.0.1`, `http://[::1]`) matches on any port, as RFC 8252
    requires for native clients, and the consent screen shows that it goes to this computer.
  - No dynamic registration.
  - No fetching of client metadata documents (no SSRF surface) in v0. Fetching CIMD with an SSRF
    guard is a possible later extension, behind configuration.
- **Authorization code + PKCE (S256 only),** `resource` (RFC 8707) checked against the configured
  resource and **stored on the grant**, `iss` in every redirect (RFC 9207), `state` echoed.
- **Consent is the product's screen.**
  1. `/oauth/authorize` validates the request, stores it in `Ephemeral` (10 min), sets a
     browser-binding cookie, and redirects to the product's consent URL with the request id.
  2. The product's screen, signed in with a normal session and a recent sign-in (§6), calls
     `Decide(requestID, allow, scopes)`. `Decide` takes the request (one-shot: a second decision
     on the same request fails), checks the binding cookie, and answers a one-use ticket (2 min).
  3. The screen sends the browser to `/oauth/authorize/complete?request=…&ticket=…`.
  4. That route checks the binding cookie again, takes the ticket, and redirects to the client
     with a code.

  The binding means a consent link forwarded to someone else yields no code.
- **Codes:** 60 s, single use. A second presentation revokes the grant the first one produced
  (RFC 6749 §4.1.2).
- **Tokens:** opaque, prefixed. Access tokens last 1 h. Refresh tokens rotate on every use.
  - A refresh checks that `client_id` and `resource` match the grant.
  - Rotation is **one** `OAuthGrants.Rotate` call: the old refresh is marked used, the new pair
    stored and the sealed answer written in the same transaction. Writing the sealed answer
    after the commit, in another store, loses a race: a concurrent retry that was blocked on the
    row wakes at the commit, finds no answer and revokes a live grant — the exact case the grace
    window exists for. `authtest` has the concurrent-refresh case.
  - Presenting the previous refresh token within the grace window (default 30 s, to survive a
    client retry after a lost response) returns the same new pair. The pair is sealed with a key
    derived from the old token, so the stored copy is useless without it.
  - Any other reuse revokes the whole grant.
- **Grants** are first-class rows `{ID, Subject, ClientID, Resource, Scopes, CreatedAt,
  LastUsedAt, RevokedAt, RevokedReason}`, so the product can show "connected assistants" with a
  revoke button.
- **Scopes** are declared by the product (`read`, `operate`, …). What a scope allows is the
  product's rule; the library hands the scopes over in the `Principal`.
- **The MCP endpoint guard** (`mcpoauth.Guard`, an HTTP middleware the product wraps its MCP
  handler in):
  - Refuses browser requests whose `Origin` is not allowed (DNS-rebinding defence the MCP spec
    asks for).
  - No or bad token: `401` with `WWW-Authenticate: Bearer resource_metadata="…", scope="…"`.
  - A token whose grant's resource is not this endpoint: `401`, never accepted (audience check).
  - A valid token without the scope the product requires for the call: `403` with
    `error="insufficient_scope"`.

## 10. ID-token sign-in: Google and Apple (`idtoken`)

- **Native** (Android, iOS, and web with Google Identity Services):
  1. The client asks the server for a nonce (`Ephemeral`, 10 min, single use).
  2. It runs the platform SDK with it, then sends the ID token to `SignInWithIDToken`.
- **Verification:** signature against the issuer's JWKS (cached by `go-oidc`), `iss`, `aud` ∈ the
  configured client IDs (one per platform), `exp`/`iat` with bounded skew, and the nonce. A token
  without a nonce is refused.
  - Google: the client passes the raw nonce, the token carries it as is.
  - Apple: the client passes `SHA-256(raw nonce)` to Apple, the token carries that, and the
    library compares it with the hash of the nonce it issued. Apple echoes whatever it receives,
    so the convention is the library's and the Dart helper applies it.
- **Linking:** a subject is found by `(iss, sub)`. Linking a new `(iss, sub)` to an existing
  subject by e-mail happens automatically only when the provider vouches for the address
  *today* and the subject's e-mail is verified too:
  - Google vouches for `@gmail.com` addresses, and for addresses whose domain equals the token's
    `hd` claim (a managed Workspace domain). For any other address Google's own documentation
    says ownership may have changed since the account was created (a former employee's personal
    Google account on the company address).
  - Apple: private-relay addresses are distinct e-mails and never link; other Apple addresses
    follow the same rule as non-vouched Google ones.
  - Otherwise the person proves the mailbox with a fresh e-mail link first, then the link is made
    (`REASON_EMAIL_PROOF_REQUIRED` says so; §17, phase 3).
- **Apple account deletion:** the App Store requires revoking the Apple token when an account is
  deleted.
  - The library exchanges the authorization code at sign-in for an Apple refresh token, stored
    sealed by the product's key in `ExternalTokens`.
  - `RevokeApple(subject)` calls Apple's revoke endpoint with the `client_id` that matches the
    token's `aud` and a client secret JWT (ES256) built from the configured key. `DeleteSubject`
    calls it first.
- **Platform traps** the product must know about:
  - Sign in with Apple on Android and on the web answers with a cross-site `POST`
    (`response_mode=form_post`). A Lax cookie does not ride it, so the library's route stores the
    result in `Ephemeral` under the `state` and answers `303` to the app page, which collects it
    with a normal same-site request.
  - Google's web sign-in popup breaks under `Cross-Origin-Opener-Policy: same-origin` unless the
    browser uses FedCM; the product uses `same-origin-allow-popups` on the sign-in page or FedCM.

## 11. Wire contract

`proto/yodauth/v1/auth.proto`, service `AuthService`:

- `StartEmailLink`, `DescribeEmailLink`, `RedeemEmailLink`, `RedeemShortCode`
- `StartEmailChange`, `StartPasswordReset`
- `GetIDTokenNonce`, `SignInWithIDToken`
- `SignInWithPassword`, `SetPassword`
- `ExchangeLegacyToken` (§13)
- `GetSession`, `ListSessions`, `RevokeSession`, `SignOut`, `SignOutEverywhere`
- `GetOAuthRequest`, `DecideOAuthRequest`, `ListGrants`, `RevokeGrant`

Errors are Connect codes plus a typed detail (`yodauth.v1.Failure{reason}`), so clients branch on
a reason enum and never on a message.

The OAuth endpoints, the Apple `form_post` route and `/.well-known/*` are plain HTTP routes the
product mounts beside its ConnectRPC handlers. Subject deletion and invitations are Go calls the
product makes from its own authorised RPCs; they are not on the public service.

## 12. Clients

- **Dart (`clients/dart`, package `yod_auth`)**
  - Generated Connect client, with `credentials: "include"` on web (§6).
  - A `SessionStore` (web: nothing, the cookie does it; mobile: secure storage).
  - Link redemption from the URL fragment, and the short-code path.
  - Helpers for `google_sign_in` / `sign_in_with_apple` that fetch the nonce, apply the Apple
    hashing convention and call `SignInWithIDToken`.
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
  the library's for a fixed window, through a `Fallback` authenticator hook. A Fallback principal
  still goes through `Identities.ByID`, so a disabled or deleted subject is refused there too.
  The product removes the hook when the window ends.
- **`ExchangeLegacyToken`** trades a valid old-provider token (checked by the `Fallback`) for a
  library session once, so people already signed in never have to sign in again.

## 14. Engineering rules

- **Every invariant** (single-use, rotation, revocation, binding) has a test that fails without the
  code that keeps it, plus a line in `authtest` if a `Store` could break it.
- **Fuzz tests** cover every parser of untrusted input: PHC strings, token strings, OAuth query
  and form, ID-token claims.
- **CI:** `go vet`, `staticcheck`, `govulncheck`, `-race`; `pgstore` runs `authtest` against a
  real PostgreSQL.
- **Clock and randomness are injected** (`Now func() time.Time`, `Random io.Reader`); no test
  sleeps.
- **Every unauthenticated endpoint has a rate limit** keyed by `ClientIP` (§2), and the library
  refuses to start without a `Limiter` and a `ClientIP`.
- **Releases:**
  - Semantic versions, and a CHANGELOG entry per change.
  - v0.x until two products run it in production.
  - A published tag is immutable (the Go module proxy keeps it); a bad release is fixed with a new
    version and a `retract` directive.
- **Security reports** go through GitHub private vulnerability reporting (`SECURITY.md`).

## 15. Phases

1. **Core**, enough for a product that signs in only by e-mail link:
   - `Subject`, `NormalizeEmail`, `ClientIP`, `RevokeAll`, `DeleteSubject`;
   - `session`; `emaillink` with `DescribeEmailLink` and the short code;
   - `connectauth` (cookie + bearer, CSRF, the CORS handler, the assistant-token refusal);
   - `store` + `memstore` + `authtest`, and `pgstore`;
   - the `Fallback` hook and `ExchangeLegacyToken`;
   - proto, Dart client.
2. **`mcpoauth`**, with the endpoint guard.
3. **`idtoken`:** Google. Apple when a product ships Google sign-in in an iOS app (App Store
   guideline 4.8 then requires it), with revocation.
4. **`password`** with the bcrypt legacy verifier.

Not in v0: passkeys, the TypeScript client, a generic redirect-based OAuth client for other
providers, a separate `verify_email` purpose (a redeemed link already verifies), long-lived
invitation codes.

## 16. Open questions

None. Password normalisation was settled at phase 4: NFC (§17).

## 17. Implementation notes

### Phase 1

Decisions taken while building phase 1, where the text above left room or could not be followed
literally.

- **Package layout.** Every package imports the root for its vocabulary, so the root cannot also
  import them to wire a `Service`: that would be an import cycle. The wiring, and `RevokeAll`,
  `DisableSubject` and `DeleteSubject`, live on `connectauth.Server`.
- **`store.Store` is a struct** of the interfaces (`Tx`, `Identities`, `Sessions`, `Passwords`,
  `Ephemeral`, `Limiter`), so the parts can sit on different backends. `OAuthGrants` and
  `ExternalTokens` join with the phases that use them; `RevokeAll` will then revoke grants in the
  same transaction. `Passwords` is in phase 1 because the first verification of an address
  removes the subject's password (§7).
- **`authtest.Run(t, factory)`** hands the factory a clock; a store must take TTLs and rate
  windows from it, which is how the suite tests expiry without sleeping. `memstore` implements
  `Tx` with an undo log, so the rollback cases run against it too.
- **Link generations** are kept as the time of the address's last redemption, in `Ephemeral` with
  the link TTL, rather than as a counter: a link created at or before it is dead. A counter key
  needs to outlive every link it guards and `Ephemeral` cannot extend a TTL atomically; a
  timestamp only needs to outlive the links older than it, which the link TTL guarantees.
- **Equal work for refused starts.** A refused or taken address still gets a stored link, short
  code and flow, marked as not admitted, so `Start` costs the same; only the queueing differs.
  Such a link can never be redeemed.
- **Short codes** are six uniform digits, compared in constant time against a hash bound to the
  flow id. The fifth wrong guess kills the flow and its link; a counter also stops guesses racing
  that kill. Spending the link spends its short code and the other way round.
- **Mail.** `Mailer.Enqueue` receives a `LinkMail` with a `Kind`: `link` (URL and short code) or
  `change_notice` (to the old address, with the new one masked, and no secret).
- **The middleware is mandatory.** `Server.Middleware` does CORS, `CrossOriginProtection` and the
  `ClientIP` call, and the interceptor refuses (`unavailable`) any call that did not pass through
  it, so forgetting it fails closed instead of losing CSRF protection and per-IP limits.
- **Cookie or token** is decided by the server: a request with `Origin` or `Sec-Fetch-Site` is a
  browser and gets the cookie, never the token; anything else gets the token in the response. A
  touch re-issues the cookie with `Max-Age` set to the new expiry.
- **`ExchangeLegacyToken`** accepts each legacy token once (remembered for 7 days, longer than
  hosted providers' ID tokens live). The session it issues has method `legacy` and no
  `AuthenticatedAt`, so no step-up passes on it until the person signs in here.
- **Wire contract.** Phase 1 ships the RPCs of §11 it needs: `StartEmailLink`,
  `DescribeEmailLink`, `RedeemEmailLink`, `RedeemShortCode`, `StartEmailChange`,
  `ExchangeLegacyToken`, `GetSession`, `ListSessions`, `RevokeSession`, `SignOut`,
  `SignOutEverywhere`. Redemptions answer a shared `Redemption` message. No procedure is marked
  side-effect free, so connect-go serves none of them over `GET`. `Failure.reason` numbers equal
  `yodauth.Reason`'s and are never renumbered; an untyped error reaches the wire as a bare
  `internal`.
- **Dart.** The package is pure Dart (no Flutter dependency), so it tests with `dart test`.
  `yodAuthHttpClient()` picks the platform client by conditional import, with
  `credentials: "include"` on the web; the keystore adapter is a few lines in the app, shown in
  `SessionStore`'s documentation.
- **`pgstore`** is its own module (`github.com/YodSoft/yod-auth/pgstore`) so `pgx` never reaches
  products that bring their own store. `Migrate` applies the embedded SQL files under an advisory
  lock and records them in `yodauth_migrations`; products that run their own migration tool take
  the same files from `Migrations()`. The transaction rides in the context, so the store parts
  join it without new parameters. Expiry is compared against the injected clock in every
  statement, never against the database's `now()`, which is what lets `authtest` run against it;
  `Sweep` deletes expired rows in batches and is the product's to schedule. Sessions have no
  foreign key to subjects, so deleting a subject deletes its sessions explicitly in the same
  transaction. Until the root module is tagged, `pgstore/go.mod` points at it with a `replace`.
- **End to end.** `connectauth`'s tests drive the generated Go client over real HTTP on
  `memstore`. The Dart client's `test/e2e_test.dart` runs against `pgstore/internal/e2eserver`,
  a fixture that serves `AuthService` on `pgstore` and hands out the mail it would have sent, so
  the wire contract, both clients and the PostgreSQL store meet in one CI job.

### Phase 2 (`mcpoauth`)

- **`OAuthGrants` as built** (§4 shows it): `Rotate` returns the sealed answer with
  `RotateReused`, so there is no separate `SealedAnswer` call, and a reused token's answer is read
  in the same locked read that detects the reuse. `Rotate` also compares the client and the
  resource with the grant's inside the transaction and writes nothing on a mismatch
  (`RotateMismatch`). `Revoke` takes the subject, so a grant id alone revokes nothing, like
  `Sessions.DeleteFor`. `OAuthGrants` is optional in `store.Store`; `authtest` skips it for stores
  without it.
- **Refresh tokens live 30 days each.** §9 left their lifetime open; every rotation issues a fresh
  one, so an assistant used at least monthly stays connected until revoked.
- **Mounting.** `connectauth.Config.OAuth` turns the server on and `Server.OAuth()` returns it.
  Its `Handler` (metadata, `/oauth/authorize`, `/oauth/authorize/complete`, `/oauth/token`) is
  mounted at the root of the API host, **outside** `connectauth.Middleware`: those routes carry
  no session cookie, and the token endpoint and metadata answer any origin
  (`Access-Control-Allow-Origin: *`, no credentials). The issuer must be the host that serves the
  AuthService, because the binding cookie set by `/oauth/authorize` must ride the consent screen's
  `DecideOAuthRequest`.
- **The binding cookie** (`__Host-oauth-binding`, Lax, HttpOnly) is checked by
  `GetOAuthRequest`, `DecideOAuthRequest` and `/oauth/authorize/complete`. A request opened in
  another browser answers `REASON_REQUEST_GONE` (14), new in the wire contract.
- **Refusals at `/oauth/authorize`.** An unknown `client_id`, a `redirect_uri` not registered for
  it, or a repeated parameter answers `400` without redirecting: redirecting to an unverified URI
  is an open redirect. Everything else redirects to the client with the RFC 6749 error, `state`
  and `iss`. `resource` is required there (`invalid_target` otherwise); at the token endpoint it is
  optional but must match when sent.
- **Code reuse.** The code is taken first; the grant id it will produce is recorded right after,
  before any check can fail, so a second presentation finds the grant and revokes it. A failed
  check spends the code.
- **Decide** checks the step-up and the binding before taking the request, so a stale sign-in
  does not burn it; denying needs no step-up. `Decide` refuses an assistant principal outright.
- **`Authenticate`** reads the subject on every call, so a subject disabled by the product
  directly, without `DisableSubject`, loses its assistants too. `LastUsedAt` moves on refresh
  (hourly), not on every call, so the guard does not write per request.
- **Not built:** token revocation (RFC 7009) and introspection. A person revokes from the
  product's screen (`RevokeGrant`); an assistant that wants to disconnect stops using its tokens.

### Phase 3 (`idtoken`)

- **Wire contract.** `GetIDTokenNonce` and `SignInWithIDToken` (provider, `id_token`, raw nonce,
  Apple's `authorization_code`, or `apple_state` for Apple's web flow) on the AuthService; both
  run without a principal. `REASON_EMAIL_PROOF_REQUIRED` (15, `FailedPrecondition`) is new.
- **Mounting.** `connectauth.Config.IDToken` turns it on; `Admission` and `OnSubjectCreated`
  default to `EmailLink`'s. `Server.IDToken().AppleCallback()` is mounted at Apple's redirect URI
  **outside** `connectauth.Middleware`, whose cross-origin protection would refuse Apple's
  `POST`.
- **Proving the mailbox, as built.** A token whose address the provider does not vouch for, on an
  existing subject, answers `REASON_EMAIL_PROOF_REQUIRED`. The person signs in by e-mail link and
  calls `SignInWithIDToken` again with that session: a signed-in caller with a recent sign-in
  (the step-up window) links the provider to its own subject, whatever address the token names.
  An assistant's token never links. A provider account already linked to another subject answers
  `REASON_EXISTS`.
- **New subjects from unvouched addresses** are created with the address **unverified**, so a
  later e-mail link for it claims the subject (as §7's first redemption does) and unlinks the
  provider. A vouched token for an unverified existing subject claims it the same way: the
  password and other provider links go, and the address becomes verified.
- **One issuer string per provider.** Google signs with `https://accounts.google.com` and
  `accounts.google.com`; both are accepted and stored as the first, so `(iss, sub)` never splits.
- **`AdmissionRequest.EmailVouched`** tells `Admission` whether the provider vouched for the
  address, for products that admit by e-mail domain.
- **The nonce is spent before verification**, whatever follows: one nonce, one attempt. The
  Apple web flow's `state` slot is taken on use only to free it; its single use comes from the
  nonce in the token it holds.
- **Apple's refresh token.** A failed code exchange does not fail the sign-in, which already
  happened; it emits `EventAppleTokenFailed`, because without the token deletion cannot revoke.
  `DeleteSubject` revokes before its transaction and deletes nothing when Apple cannot be told,
  so the product retries. Tokens are sealed with the product's `Sealer`; `NewAESSealer` is
  AES-256-GCM.
- **Verification** uses `go-oidc` for signatures and key caching only; issuer, audience (any of
  the configured client IDs), expiry and `iat` (with `Skew`, default 1 minute) are checked by the
  library.

### Phase 4 (`password`)

- **Normalisation is NFC.** NIST SP 800-63B-4 says verifiers SHOULD apply NFC before
  hashing and count each code point as one character; NFKC would also fold compatibility
  characters, which the standard does not ask for and which a future library could fold
  differently. `password.Normalize` is exported. Invalid UTF-8 is refused. Nothing is trimmed or
  case-folded.
- **Format, as tested.** New hashes are `$argon2id$v=19$m=…,t=…,p=1$<22-char salt>$<43-char key>`
  (16-byte salt, 32-byte key, unpadded standard base64). Tests verify hashes written by libsodium
  1.0.18 (`crypto_pwhash_str`), PHP's `password_hash` (Argon2id and `$2y$` bcrypt), and a
  libsodium hash of an NFC password typed in decomposed form.
- **Caps** default to 64 MiB, 10 passes and 4 lanes, raised to the configured parameters when
  those are higher; bcrypt's cost cap defaults to 13. A hash over a cap, or malformed, verifies
  nothing (and is reported in `Events`). Repeated or unknown PHC parameters are malformed.
- **One error for every miss.** A wrong password, an unknown address and an address without a
  password answer `REASON_INVALID_CREDENTIALS` (16) after one Argon2id computation each, against
  a dummy hash computed at start-up. A disabled subject or an `Admission` refusal is reported only
  after the password matched.
- **Limits.** Attempts are counted per client IP (50) and per normalised address (10), per 15
  minutes, before any hashing; the window is the lockout. The hashing semaphore (4 slots) waits at
  most 2 seconds and then answers `REASON_UNAVAILABLE`.
- **Policy reasons.** `REASON_PASSWORD_TOO_SHORT` (17), `REASON_PASSWORD_TOO_LONG` (18) and
  `REASON_PASSWORD_BLOCKED` (19). The blocklist gets the person's e-mail and its local part, then
  `Config.ContextWords`. The minimum is not checked at sign-in, so imported shorter passwords keep
  working until changed.
- **`SetPassword`** needs the caller's own session with a recent sign-in (an assistant's
  `AuthenticatedAt` is zero, so it never passes) and ends the subject's other sessions; assistant
  grants stay, as §6 says for a change. "Sign out everywhere" is the remedy that ends them.
- **Reset, as built.** `StartPasswordReset` sends a link only to an existing, live subject and
  answers the same otherwise; it never creates one. Redeeming checks that the address still
  belongs to the subject the link was sent for, claims an unverified address (§7), removes the
  password, runs `RevokeAll` (connectauth wires `emaillink.Config.RevokeAll` to it, so grants go
  too) and issues a session in the same transaction. The app sees
  `LINK_PURPOSE_RESET_PASSWORD` and asks for a new password.

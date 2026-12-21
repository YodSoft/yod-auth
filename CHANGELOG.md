# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## Unreleased

- `password`: sign-in with Argon2id hashes in the PHC format libsodium reads, NFC normalisation,
  parameter caps, rehash on verify that never undoes a concurrent reset, imported bcrypt hashes
  replaced at the first sign-in, the NIST SP 800-63B-4 length policy with a blocklist hook, a
  bounded hashing semaphore, equal work for unknown addresses, and reset by e-mail link, which
  revokes every session and assistant. `StartPasswordReset`, `SignInWithPassword` and
  `SetPassword` on the AuthService and in the Dart client.
- `idtoken`: sign-in with Google and Apple ID tokens from native SDKs and the web, verified
  server-side with single-use nonces, e-mail linking only where the provider vouches for the
  address, linking by a signed-in caller, Apple's web `form_post` callback, and Apple token
  revocation on `DeleteSubject`. `ExternalTokens` in `store`, `memstore`, `pgstore` and
  `authtest`; `GetIDTokenNonce` and `SignInWithIDToken` on the AuthService and in the Dart client.
- `mcpoauth`: the OAuth 2.1 authorization server for assistants (MCP clients), with
  protected resource and authorization server metadata, PKCE, resource indicators, a consent
  flow bound to the browser, rotating refresh tokens with a grace window, and the guard for the
  MCP endpoint. `OAuthGrants` in `store`, `memstore`, `pgstore` and `authtest`; the consent and
  grant RPCs on the AuthService and in the Dart client; `RevokeAll` revokes grants.
- Requires Go 1.27.
- End-to-end tests: the Dart client against the real server on PostgreSQL, in CI.
- Phase 1: subjects, typed errors and hooks (`yodauth`); opaque sessions with
  lifetimes per transport (`session`); sign-in and e-mail change links with short codes,
  `Describe`, route names and generations (`emaillink`); `connectauth` with the fail-closed
  interceptor (assistant tokens and cookie `GET` refused), the CORS and cross-origin middleware,
  `RevokeAll`, `DisableSubject`, `DeleteSubject`, the `Fallback` hook and `ExchangeLegacyToken`;
  `store`, `store/memstore` and the `authtest` conformance suite; the `yodauth.v1` wire contract;
  the Dart client; and `pgstore`, the reference PostgreSQL store on `pgx`, with embedded
  migrations, run against `authtest` in CI.

- Design draft (`docs/DESIGN.md`), revised after a security review: assistant tokens refused
  outside the MCP endpoint, an exported CORS handler, atomic refresh rotation, e-mail linking only
  where the provider vouches for the address, purpose fixed per entry point, short codes beside
  links, `RevokeAll` over sessions and grants, required `ClientIP`, and a reference `pgstore`.
- Contribution rules (`CLAUDE.md`), security policy (`SECURITY.md`) and README.

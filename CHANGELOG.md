# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## Unreleased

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

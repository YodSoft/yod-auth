# yod-auth

Embeddable authentication for Go + ConnectRPC products. Read `docs/DESIGN.md` before changing
anything; it is the contract. A change to the design changes that document in the same commit.

## This repository is public

- Never write the name, internals, secrets, hostnames, customer data or internal spec references
  of any product that uses this library: not in code, tests, fixtures, comments, commit messages
  or issues. Examples use `example.com` and neutral names.
- Code, comments and docs are in English.
- Security problems are never discussed in a public issue or PR before a fix ships; see
  `SECURITY.md`.

## Rules

- **The library is not authorization and not multi-tenant.** It knows who is calling. Accounts,
  roles, tenants and invitations live in the product, behind the `Admission` hook. A change that
  stores a tenant or a role here is wrong.
- **No SQL in the library.** Storage is the product's, through the interfaces in `store/`. Every
  invariant a `Store` must keep has a test in `authtest`.
- **No UI and no user-facing text.** Return typed errors and reason enums; products word them.
- **Every single-use or rotation guarantee has a test that fails without the code that keeps it.**
  Prove it once by removing the guard and watching the test fail.
- **Clock and randomness are injected.** No `time.Now()` or `crypto/rand.Reader` read directly
  outside constructors' defaults; no test sleeps.
- **Never log a secret.** Logs may carry a token prefix and the first 8 hex chars of its hash.
- **Dependencies:** the standard library, `golang.org/x/crypto`, `golang.org/x/net/idna`,
  `golang.org/x/text/unicode/norm`, `connectrpc.com/connect`, `google.golang.org/protobuf`,
  `github.com/coreos/go-oidc/v3`, and later `github.com/go-webauthn/webauthn`; `pgx` only inside
  the `pgstore` module. Anything else
  needs a reason in the PR.
- **Comments explain why, never what.**

## Before every commit

```
go vet ./... && staticcheck ./... && govulncheck ./... && go test -race ./...
```

After changing `proto/`, run `buf lint && buf generate && buf generate --template
buf.gen.dart.yaml` and commit the generated code; CI fails if it is stale. The Dart client is
checked with `dart format`, `dart analyze --fatal-infos` and `dart test` in `clients/dart`. For
the end-to-end suite, run `go run ./internal/e2eserver` in `pgstore` (on PostgreSQL when
`YODAUTH_TEST_DATABASE_URL` is set) and `YODAUTH_E2E_URL=<printed url> dart test
test/e2e_test.dart` in `clients/dart`.

Add a line to `CHANGELOG.md` under `Unreleased`. Tags are immutable once pushed (the Go module
proxy keeps them): a bad release is fixed by a new version plus a `retract` directive, never by
moving a tag.

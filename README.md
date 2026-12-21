# yod-auth

Embeddable authentication for Go services that speak ConnectRPC, with Flutter (and later
TypeScript) clients. You run it inside your own backend, on your own database. There is no hosted
service and no per-user fee.

> **Status: v0, phase 1.** E-mail links and sessions work; the API may still change. The design
> is in [`docs/DESIGN.md`](docs/DESIGN.md).

## Available

- E-mail sign-in links that survive corporate mail scanners, plus invitations, address
  verification and address change.
- Opaque server-side sessions: HttpOnly cookies for browsers, bearer tokens for native apps.
- A ConnectRPC interceptor that fails closed, CORS and cross-origin protection for cookies.
- Storage through small interfaces you implement on your own database, with a conformance suite
  (`authtest`) and an in-memory implementation (`store/memstore`).
- A Dart client (`clients/dart`).

## Quick start

```go
srv, err := connectauth.New(connectauth.Config{
	Store:      myStore, // or memstore.New(nil) to try it out
	Session:    session.Config{Prefix: "exs"},
	EmailLink:  emaillink.Config{
		RedeemURL: "https://app.example.com/auth/link",
		Prefix:    "exl",
		Admission: yodauth.AdmitAll,
		Mailer:    myMailer,
	},
	AppOrigins: []string{"https://app.example.com"},
})
if err != nil {
	log.Fatal(err)
}
mux := http.NewServeMux()
mux.Handle(srv.Handler())
path, handler := mypbconnect.NewMyServiceHandler(svc, connect.WithInterceptors(srv.Interceptor()))
mux.Handle(path, handler)
log.Fatal(http.ListenAndServe(":8080", srv.Middleware(mux)))
```

Inside your handlers, `yodauth.RequirePrincipal(ctx)` says who is calling.

## Planned

- Passwords with Argon2id, including import of bcrypt hashes.
- Sign in with Google and Apple from native SDKs.
- Passkeys.
- An OAuth 2.1 authorization server for MCP clients.

## Not planned

Authorization, multi-tenancy, hosted login pages, SAML. Those stay in your product.

## License

Apache-2.0. See [LICENSE](LICENSE).

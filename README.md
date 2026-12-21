# yod-auth

Embeddable authentication for Go services that speak ConnectRPC, with Flutter (and later
TypeScript) clients. You run it inside your own backend, on your own database. There is no hosted
service and no per-user fee.

> **Status: v0, phase 1.** E-mail links and sessions work; the API may still change. The design
> is in [`docs/DESIGN.md`](docs/DESIGN.md).

## Quick start

```go
srv, err := connectauth.New(connectauth.Config{
	Store:   pgstore.New(pool), // after pgstore.Migrate(ctx, pool); memstore.New(nil) to try it out
	Session: session.Config{Prefix: "exs"},
	EmailLink: emaillink.Config{
		RedeemURL:    "https://app.example.com/auth/link",
		Prefix:       "exl",
		DefaultRoute: "home",
		Admission:    yodauth.AdmitAll,
		Mailer:       myQueue,
	},
	AppOrigins: []string{"https://app.example.com"},
	ClientIP:   myTrustedProxyRule, // connectauth.PeerIP only without a proxy
})
if err != nil {
	log.Fatal(err)
}
mux := http.NewServeMux()
mux.Handle(srv.Handler())
mux.Handle(mypbconnect.NewMyServiceHandler(svc, connect.WithInterceptors(srv.Interceptor())))
log.Fatal(http.ListenAndServe(":8080", srv.Middleware(mux)))
```

`pgstore` is a separate module, so `pgx` is only in your build if you use it. Inside your handlers, `yodauth.RequirePrincipal(ctx)` says who is calling. The Dart client is in
[`clients/dart`](clients/dart).

## Planned

- E-mail sign-in links that survive corporate mail scanners.
- Opaque server-side sessions: HttpOnly cookies for browsers, bearer tokens for native apps.
- Passwords with Argon2id, including import of bcrypt hashes.
- Sign in with Google and Apple from native SDKs, verified server-side.
- An OAuth 2.1 authorization server for MCP clients, with the guard for the MCP endpoint.
- Passkeys, after v0.

## Not planned

Authorization, multi-tenancy, hosted login pages, SAML. Those stay in your product.

## License

Apache-2.0. See [LICENSE](LICENSE).

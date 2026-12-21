# yod-auth

Embeddable authentication for Go services that speak ConnectRPC, with Flutter (and later
TypeScript) clients. You run it inside your own backend, on your own database. There is no hosted
service and no per-user fee.

> **Status: v0, phase 2.** E-mail links, sessions and the OAuth server for assistants (MCP)
> work; the API may still change. The design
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

`pgstore` is a separate module, so `pgx` is only in your build if you use it. To let assistants
(MCP clients) act for people, set `Config.OAuth`, mount `srv.OAuth().Handler()` at the root of the
API host outside the middleware, and wrap your MCP endpoint in `srv.OAuth().Guard(scope, h)`.

Inside your handlers, `yodauth.RequirePrincipal(ctx)` says who is calling. The Dart client is in
[`clients/dart`](clients/dart).

## Planned

- Passwords with Argon2id, including import of bcrypt hashes.
- Sign in with Google and Apple from native SDKs, verified server-side.
- Passkeys, after v0.

## Not planned

Authorization, multi-tenancy, hosted login pages, SAML. Those stay in your product.

## License

Apache-2.0. See [LICENSE](LICENSE).

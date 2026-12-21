# yod-auth

Embeddable authentication for Go services that speak ConnectRPC, with Flutter (and later
TypeScript) clients. You run it inside your own backend, on your own database. There is no hosted
service and no per-user fee.

> **Status: v0, feature-complete.** E-mail links, sessions, the OAuth server for assistants
> (MCP), sign-in with Google and Apple, and passwords (with bcrypt import) work; the API may still
> change before v1. The design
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
For Google and Apple sign-in, set `Config.IDToken`; with Apple on the web or Android, mount
`srv.IDToken().AppleCallback()` at Apple's redirect URI, outside the middleware. For passwords,
set `Config.Password`; resets go out through the same mailer as sign-in links.

Inside your handlers, `yodauth.RequirePrincipal(ctx)` says who is calling. The Dart client is in
[`clients/dart`](clients/dart).

## Planned

- Passkeys, after v0.

## Not planned

Authorization, multi-tenancy, hosted login pages, SAML. Those stay in your product.

## License

Apache-2.0. See [LICENSE](LICENSE).

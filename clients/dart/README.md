# yod_auth (Dart)

Dart client for [yod-auth](../../README.md): e-mail link and short-code sign-in and session
handling over ConnectRPC, for Flutter apps on the web, Android and iOS. Pure Dart, no widgets, no
user-facing text.

```dart
final store = SecureSessionStore(const FlutterSecureStorage()); // see SessionStore's docs
final transport = Transport(
  baseUrl: 'https://api.example.com',
  codec: const ProtoCodec(),
  httpClient: yodAuthHttpClient(), // credentials: 'include' on the web
  interceptors: [bearerInterceptor(store)],
);
final auth = YodAuth(transport, store);

final flowId = await auth.startSignIn('ana@example.com', route: 'home');
// Either the person types the 6-digit code from the e-mail on this device…
await auth.redeemShortCode(flowId, code);
// …or opens https://app.example.com/auth/link#code=… : show auth.describe(Uri.base) and a
// button, and on press:
await auth.redeem(Uri.base);
```

- On the web use `CookieSessionStore()`: the server keeps the session in an HttpOnly cookie, and
  the API must be same-site with the app.
- Redeem from a button, never on page load: mail scanners open links before people do.
- Branch on `reasonOf(error)` (a `Failure_Reason`), never on messages.

The generated code in `lib/src/gen` comes from `proto/yodauth/v1` via
`buf generate --template buf.gen.dart.yaml` at the repository root.

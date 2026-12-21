import 'package:connectrpc/connect.dart';
import 'package:connectrpc/test.dart';
import 'package:test/test.dart';
import 'package:yod_auth/src/gen/yodauth/v1/auth.connect.spec.dart' as specs;
import 'package:yod_auth/yod_auth.dart';

ConnectException failure(Code code, Failure_Reason reason) => ConnectException(
  code,
  reason.name,
  details: [
    ErrorDetail('yodauth.v1.Failure', Failure(reason: reason).writeToBuffer()),
  ],
);

Redemption signedIn() => Redemption(
  purpose: LinkPurpose.LINK_PURPOSE_SIGN_IN,
  subject: Subject(id: 's1', email: 'ana@example.com', emailVerified: true),
  token: 'exs_token',
  route: 'home',
);

void main() {
  group('linkCode', () {
    test('reads the code from the fragment', () {
      expect(
        linkCode(Uri.parse('https://app.example.com/auth/link#code=exl_abc')),
        'exl_abc',
      );
    });
    test('ignores the query, where a code would leak to logs', () {
      expect(
        linkCode(Uri.parse('https://app.example.com/auth/link?code=exl_abc')),
        isNull,
      );
    });
    test('null without a code', () {
      expect(linkCode(Uri.parse('https://app.example.com/auth/link')), isNull);
      expect(
        linkCode(Uri.parse('https://app.example.com/auth/link#code=')),
        isNull,
      );
      expect(
        linkCode(Uri.parse('https://app.example.com/auth/link#%zz')),
        isNull,
      );
    });
  });

  group('failureOf', () {
    test('reads the Failure detail', () {
      final e = failure(Code.notFound, Failure_Reason.REASON_LINK_GONE);
      expect(reasonOf(e), Failure_Reason.REASON_LINK_GONE);
      expect(YodAuth.isLinkGone(e), isTrue);
    });
    test('null for other errors', () {
      expect(failureOf(StateError('x')), isNull);
      expect(failureOf(ConnectException(Code.internal, 'x')), isNull);
      expect(reasonOf(Exception()), Failure_Reason.REASON_UNSPECIFIED);
    });
  });

  group('YodAuth', () {
    late MemorySessionStore store;
    late List<String?> seenAuth;
    var live = false;

    YodAuth build() {
      seenAuth = [];
      final transport = FakeTransportBuilder()
          .unary(specs.AuthService.startEmailLink, (req, ctx) {
            seenAuth.add(ctx.requestHeaders['authorization']);
            return StartEmailLinkResponse(flowId: 'flow-1');
          })
          .unary(specs.AuthService.describeEmailLink, (req, ctx) {
            return DescribeEmailLinkResponse(
              purpose: LinkPurpose.LINK_PURPOSE_SIGN_IN,
              emailMasked: 'a**@example.com',
            );
          })
          .unary(specs.AuthService.redeemEmailLink, (req, ctx) {
            if (req.code != 'exl_good') {
              throw failure(Code.notFound, Failure_Reason.REASON_LINK_GONE);
            }
            live = true;
            return RedeemEmailLinkResponse(redemption: signedIn());
          })
          .unary(specs.AuthService.redeemShortCode, (req, ctx) {
            if (req.flowId != 'flow-1' || req.shortCode != '123456') {
              throw failure(Code.notFound, Failure_Reason.REASON_LINK_GONE);
            }
            live = true;
            return RedeemShortCodeResponse(redemption: signedIn());
          })
          .unary(specs.AuthService.getSession, (req, ctx) {
            seenAuth.add(ctx.requestHeaders['authorization']);
            if (!live) {
              throw failure(
                Code.unauthenticated,
                Failure_Reason.REASON_UNAUTHENTICATED,
              );
            }
            return GetSessionResponse(subject: Subject(id: 's1'));
          })
          .unary(specs.AuthService.signOut, (req, ctx) {
            if (!live) {
              throw failure(
                Code.unauthenticated,
                Failure_Reason.REASON_UNAUTHENTICATED,
              );
            }
            live = false;
            return SignOutResponse();
          })
          .unary(specs.AuthService.signOutEverywhere, (req, ctx) {
            live = false;
            return SignOutEverywhereResponse();
          })
          .build(interceptors: [bearerInterceptor(store)]);
      return YodAuth(transport, store);
    }

    setUp(() {
      store = MemorySessionStore();
      live = false;
    });

    final link = Uri.parse('https://app.example.com/auth/link#code=exl_good');

    test('link sign-in stores the token and sends it afterwards', () async {
      final auth = build();
      expect(await auth.startSignIn('ana@example.com'), 'flow-1');
      expect(seenAuth.single, isNull);
      expect((await auth.describe(link)).emailMasked, 'a**@example.com');
      final r = await auth.redeem(link);
      expect(r.route, 'home');
      expect(await store.read(), 'exs_token');
      final s = await auth.currentSession();
      expect(s?.subject.id, 's1');
      expect(seenAuth.last, 'Bearer exs_token');
    });

    test('short code sign-in', () async {
      final auth = build();
      final flow = await auth.startSignIn('ana@example.com');
      await auth.redeemShortCode(flow, ' 123456 ');
      expect(await store.read(), 'exs_token');
    });

    test('a gone link is reported and stores nothing', () async {
      final auth = build();
      await expectLater(
        auth.redeem(
          Uri.parse('https://app.example.com/auth/link#code=exl_used'),
        ),
        throwsA(predicate(YodAuth.isLinkGone)),
      );
      expect(await store.read(), isNull);
    });

    test('redeem without a code is an argument error', () {
      expect(
        () => build().redeem(Uri.parse('https://app.example.com/')),
        throwsArgumentError,
      );
    });

    test('a rejected session is cleared', () async {
      store = MemorySessionStore('exs_stale');
      final auth = build();
      expect(await auth.currentSession(), isNull);
      expect(await store.read(), isNull);
    });

    test('sign-out clears the token even if the server forgot it', () async {
      store = MemorySessionStore('exs_stale');
      await build().signOut();
      expect(await store.read(), isNull);
    });

    test('sign-out everywhere clears the token', () async {
      store = MemorySessionStore('exs_token');
      await build().signOutEverywhere();
      expect(await store.read(), isNull);
    });
  });

  test('CookieSessionStore refuses tokens', () async {
    expect(() => const CookieSessionStore().write('exs_x'), throwsStateError);
    expect(await const CookieSessionStore().read(), isNull);
  });

  test('yodAuthHttpClient builds on this platform', () {
    expect(yodAuthHttpClient(), isNotNull);
  });

  test('assistant consent and grants', () async {
    DecideOAuthRequestRequest? decided;
    final transport =
        FakeTransportBuilder()
            .unary(specs.AuthService.getOAuthRequest, (req, ctx) {
              if (req.requestId != 'r1') {
                throw failure(
                  Code.notFound,
                  Failure_Reason.REASON_REQUEST_GONE,
                );
              }
              return GetOAuthRequestResponse(clientName: 'Example Assistant');
            })
            .unary(specs.AuthService.decideOAuthRequest, (req, ctx) {
              decided = req;
              return DecideOAuthRequestResponse(
                redirectUrl:
                    'https://api.example.com/oauth/authorize/complete?t=1',
              );
            })
            .unary(
              specs.AuthService.listGrants,
              (req, ctx) => ListGrantsResponse(grants: [Grant(id: 'g1')]),
            )
            .build();
    final auth = YodAuth(transport, MemorySessionStore());
    expect((await auth.oauthRequest('r1')).clientName, 'Example Assistant');
    await expectLater(
      auth.oauthRequest('r2'),
      throwsA(predicate(YodAuth.isRequestGone)),
    );
    final next = await auth.decideOAuthRequest(
      'r1',
      allow: true,
      scopes: ['read'],
    );
    expect(next.path, '/oauth/authorize/complete');
    expect(decided!.allow, isTrue);
    expect(decided!.scopes, ['read']);
    expect((await auth.listGrants()).single.id, 'g1');
  });

  test('ID-token sign-in stores the token', () async {
    SignInWithIDTokenRequest? sent;
    final store = MemorySessionStore();
    final transport =
        FakeTransportBuilder()
            .unary(
              specs.AuthService.getIDTokenNonce,
              (req, ctx) => GetIDTokenNonceResponse(nonce: 'n1'),
            )
            .unary(specs.AuthService.signInWithIDToken, (req, ctx) {
              sent = req;
              if (req.idToken == 'unvouched') {
                throw failure(
                  Code.failedPrecondition,
                  Failure_Reason.REASON_EMAIL_PROOF_REQUIRED,
                );
              }
              return SignInWithIDTokenResponse(token: 'exs_t', created: true);
            })
            .build();
    final auth = YodAuth(transport, store);
    final nonce = await auth.idTokenNonce();
    expect(nonce, 'n1');
    final res = await auth.signInWithIdToken(
      IDTokenProvider.ID_TOKEN_PROVIDER_APPLE,
      idToken: 'tok',
      nonce: nonce,
      authorizationCode: 'c1',
    );
    expect(res.created, isTrue);
    expect(await store.read(), 'exs_t');
    expect(sent!.authorizationCode, 'c1');
    await expectLater(
      auth.signInWithIdToken(
        IDTokenProvider.ID_TOKEN_PROVIDER_GOOGLE,
        idToken: 'unvouched',
        nonce: nonce,
      ),
      throwsA(predicate(YodAuth.isEmailProofRequired)),
    );
  });

  test('appleNonce is the SHA-256 hex the server expects', () {
    expect(
      YodAuth.appleNonce('abc'),
      'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
    );
  });

  test('password sign-in stores the token', () async {
    final store = MemorySessionStore();
    final transport =
        FakeTransportBuilder()
            .unary(specs.AuthService.signInWithPassword, (req, ctx) {
              if (req.password != 'right') {
                throw failure(
                  Code.unauthenticated,
                  Failure_Reason.REASON_INVALID_CREDENTIALS,
                );
              }
              return SignInWithPasswordResponse(token: 'exs_p');
            })
            .unary(
              specs.AuthService.startPasswordReset,
              (req, ctx) => StartPasswordResetResponse(flowId: 'f1'),
            )
            .build();
    final auth = YodAuth(transport, store);
    await expectLater(
      auth.signInWithPassword('ana@example.com', 'wrong'),
      throwsA(predicate(YodAuth.isInvalidCredentials)),
    );
    expect(await store.read(), isNull);
    await auth.signInWithPassword('ana@example.com', 'right');
    expect(await store.read(), 'exs_p');
    expect(await auth.startPasswordReset('ana@example.com'), 'f1');
  });
}

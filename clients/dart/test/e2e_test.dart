// End-to-end tests against the real Go server in pgstore/internal/e2eserver. CI starts it and
// sets YODAUTH_E2E_URL; without it these tests are skipped.
@TestOn('vm')
library;

import 'dart:convert';
import 'dart:io' as io;

import 'package:connectrpc/connect.dart';
import 'package:crypto/crypto.dart';
import 'package:connectrpc/protobuf.dart';
import 'package:connectrpc/protocol/connect.dart' as protocol;
import 'package:test/test.dart';
import 'package:yod_auth/yod_auth.dart';

final baseUrl = io.Platform.environment['YODAUTH_E2E_URL'];

var _n = 0;
String freshEmail() =>
    'e2e-${DateTime.now().microsecondsSinceEpoch}-${_n++}@example.com';

YodAuth client([SessionStore? store, String? cookie]) {
  store ??= MemorySessionStore();
  final transport = protocol.Transport(
    baseUrl: baseUrl!,
    codec: const ProtoCodec(),
    httpClient: yodAuthHttpClient(),
    interceptors: [
      bearerInterceptor(store),
      // Stands in for the browser, which sends the OAuth binding cookie by itself.
      if (cookie != null)
        <I extends Object, O extends Object>(next) => (req) {
          req.headers['cookie'] = cookie;
          return next(req);
        },
    ],
  );
  return YodAuth(transport, store);
}

/// A plain request that follows no redirect, as the browser's first hop would be seen.
Future<io.HttpClientResponse> raw(
  String method,
  Uri url, {
  String? cookie,
  String? bearer,
  String? form,
}) async {
  final http = io.HttpClient();
  final req = await http.openUrl(method, url);
  req.followRedirects = false;
  if (cookie != null) req.headers.set('cookie', cookie);
  if (bearer != null) req.headers.set('authorization', 'Bearer $bearer');
  if (form != null) {
    req.headers.contentType = io.ContentType(
      'application',
      'x-www-form-urlencoded',
    );
    req.write(form);
  }
  final res = await req.close();
  http.close();
  return res;
}

typedef Mail = ({Uri link, String shortCode});

/// The last link mail the server would have sent to [to].
Future<Mail> mailTo(String to) async {
  final http = io.HttpClient();
  try {
    final req = await http.getUrl(
      Uri.parse('$baseUrl/test/mail').replace(queryParameters: {'to': to}),
    );
    final res = await req.close();
    final body = await res.transform(utf8.decoder).join();
    expect(res.statusCode, 200, reason: 'no mail to $to');
    final json = jsonDecode(body) as Map<String, dynamic>;
    return (
      link: Uri.parse(json['url'] as String),
      shortCode: json['short_code'] as String,
    );
  } finally {
    http.close();
  }
}

/// A Google ID token for [email] and [nonce], minted by the server under its test key.
Future<String> googleToken(String email, String nonce) async {
  final http = io.HttpClient();
  try {
    final req = await http.getUrl(
      Uri.parse(
        '$baseUrl/test/google-token',
      ).replace(queryParameters: {'email': email, 'nonce': nonce}),
    );
    final res = await req.close();
    expect(res.statusCode, 200);
    return await res.transform(utf8.decoder).join();
  } finally {
    http.close();
  }
}

Future<Redemption> signIn(YodAuth auth, String email) async {
  await auth.startSignIn(email);
  return auth.redeem((await mailTo(email)).link);
}

void main() {
  if (baseUrl == null) {
    test('e2e', () {}, skip: 'YODAUTH_E2E_URL not set');
    return;
  }

  test('link sign-in, session and sign-out', () async {
    final store = MemorySessionStore();
    final auth = client(store);
    final email = freshEmail();

    expect(await auth.currentSession(), isNull);
    await auth.startSignIn(email);
    final mail = await mailTo(email);

    final described = await auth.describe(mail.link);
    expect(described.purpose, LinkPurpose.LINK_PURPOSE_SIGN_IN);
    expect(described.emailMasked, isNot(contains(email.split('@').first)));

    final r = await auth.redeem(mail.link);
    expect(r.created, isTrue);
    expect(r.subject.email, email);
    expect(r.subject.emailVerified, isTrue);
    expect(r.route, 'home');
    expect(await store.read(), startsWith('exs_'));

    final s = await auth.currentSession();
    expect(s!.subject.id, r.subject.id);
    expect(s.session.method, 'email_link');
    final sessions = await auth.listSessions();
    expect(sessions, hasLength(1));
    expect(sessions.single.current, isTrue);

    await auth.signOut();
    expect(await store.read(), isNull);
    expect(await auth.currentSession(), isNull);
  });

  test(
    'a link works once, and a second sign-in finds the same subject',
    () async {
      final email = freshEmail();
      final first = client();
      final r1 = await signIn(first, email);
      final link = (await mailTo(email)).link;

      await expectLater(
        client().redeem(link),
        throwsA(predicate(YodAuth.isLinkGone)),
      );

      final r2 = await signIn(client(), email);
      expect(r2.created, isFalse);
      expect(r2.subject.id, r1.subject.id);
    },
  );

  test(
    'short code on the device that asked, and the link dies with it',
    () async {
      final email = freshEmail();
      final auth = client();
      final flow = await auth.startSignIn(email);
      final mail = await mailTo(email);

      await expectLater(
        auth.redeemShortCode(
          flow,
          mail.shortCode == '000000' ? '111111' : '000000',
        ),
        throwsA(predicate(YodAuth.isLinkGone)),
      );
      final r = await auth.redeemShortCode(flow, ' ${mail.shortCode} ');
      expect(r.subject.email, email);
      expect(await auth.currentSession(), isNotNull);

      await expectLater(
        client().redeem(mail.link),
        throwsA(predicate(YodAuth.isLinkGone)),
      );
    },
  );

  test('revoking a device and signing out everywhere', () async {
    final email = freshEmail();
    final phone = client();
    final laptop = client();
    final tablet = client();
    await signIn(phone, email);
    await signIn(laptop, email);
    await signIn(tablet, email);

    final laptopId = (await laptop.currentSession())!.session.id;
    await phone.revokeSession(laptopId);
    expect(await laptop.currentSession(), isNull);
    expect(await tablet.currentSession(), isNotNull);

    await phone.signOutEverywhere();
    expect(await tablet.currentSession(), isNull);
    expect(await phone.currentSession(), isNull);
  });

  test('e-mail change after a fresh sign-in', () async {
    final email = freshEmail();
    final next = freshEmail();
    final auth = client();
    final r = await signIn(auth, email);

    await auth.startEmailChange(next);
    final mail = await mailTo(next);
    expect(
      (await auth.describe(mail.link)).purpose,
      LinkPurpose.LINK_PURPOSE_CHANGE_EMAIL,
    );
    final changed = await auth.redeem(mail.link);
    expect(changed.subject.id, r.subject.id);
    expect(changed.subject.email, next);
    expect((await auth.currentSession())!.subject.email, next);
  });

  test('a legacy token is exchanged once, without step-up', () async {
    final auth = client();
    final res = await auth.exchangeLegacyToken('legacy-token');
    expect(res.subject.email, 'legacy@example.com');
    expect(res.session.method, 'legacy');
    expect(await auth.currentSession(), isNotNull);

    await expectLater(
      auth.startEmailChange(freshEmail()),
      throwsA(
        predicate(
          (Object e) => reasonOf(e) == Failure_Reason.REASON_STALE_SIGN_IN,
        ),
      ),
    );
    await expectLater(
      client().exchangeLegacyToken('legacy-token'),
      throwsA(isA<ConnectException>()),
    );
  });

  test('an assistant connects, works, and is disconnected', () async {
    final email = freshEmail();
    const verifier = 'a-verifier-that-is-long-enough-for-pkce-0123456789';
    const clientId = 'https://assistant.example.net/client.json';
    const redirect = 'https://assistant.example.net/callback';
    final challenge = base64Url
        .encode(sha256.convert(utf8.encode(verifier)).bytes)
        .replaceAll('=', '');

    final start = await raw(
      'GET',
      Uri.parse('$baseUrl/oauth/authorize').replace(
        queryParameters: {
          'response_type': 'code',
          'client_id': clientId,
          'redirect_uri': redirect,
          'code_challenge': challenge,
          'code_challenge_method': 'S256',
          'state': 'st',
          'resource': '$baseUrl/mcp',
          'scope': 'read',
        },
      ),
    );
    await start.drain<void>();
    expect(start.statusCode, 303);
    final consent = Uri.parse(start.headers.value('location')!);
    final binding = start.cookies.singleWhere(
      (c) => c.name == '__Host-oauth-binding',
    );
    final cookie = '${binding.name}=${binding.value}';
    final requestId = consent.queryParameters['request']!;

    final store = MemorySessionStore();
    final person = client(store, cookie);
    await signIn(person, email);
    final info = await person.oauthRequest(requestId);
    expect(info.clientName, 'Example Assistant');
    expect(info.scopes, ['read']);

    await expectLater(
      client(store).oauthRequest(requestId),
      throwsA(predicate(YodAuth.isRequestGone)),
    );

    final next = await person.decideOAuthRequest(requestId, allow: true);
    final done = await raw('GET', next, cookie: cookie);
    await done.drain<void>();
    final back = Uri.parse(done.headers.value('location')!);
    expect(back.queryParameters['state'], 'st');
    final code = back.queryParameters['code']!;

    final tokenRes = await raw(
      'POST',
      Uri.parse('$baseUrl/oauth/token'),
      form:
          Uri(
            queryParameters: {
              'grant_type': 'authorization_code',
              'code': code,
              'client_id': clientId,
              'redirect_uri': redirect,
              'code_verifier': verifier,
            },
          ).query,
    );
    final tokens =
        jsonDecode(await tokenRes.transform(utf8.decoder).join())
            as Map<String, dynamic>;
    expect(tokenRes.statusCode, 200, reason: '$tokens');
    final access = tokens['access_token'] as String;

    final mcp = await raw('POST', Uri.parse('$baseUrl/mcp'), bearer: access);
    expect(await mcp.transform(utf8.decoder).join(), isNotEmpty);
    expect(mcp.statusCode, 200);

    final grants = await person.listGrants();
    expect(grants, hasLength(1));
    expect(grants.single.clientName, 'Example Assistant');
    await person.revokeGrant(grants.single.id);

    final after = await raw('POST', Uri.parse('$baseUrl/mcp'), bearer: access);
    await after.drain<void>();
    expect(after.statusCode, 401);
    expect(
      after.headers.value('www-authenticate'),
      contains('resource_metadata'),
    );
  });

  test('Google: an unvouched address needs proof, then links', () async {
    final email = freshEmail();
    final store = MemorySessionStore();
    final auth = client(store);
    final first = await signIn(auth, email);

    final other = client();
    var nonce = await other.idTokenNonce();
    await expectLater(
      other.signInWithIdToken(
        IDTokenProvider.ID_TOKEN_PROVIDER_GOOGLE,
        idToken: await googleToken(email, nonce),
        nonce: nonce,
      ),
      throwsA(predicate(YodAuth.isEmailProofRequired)),
    );

    nonce = await auth.idTokenNonce();
    final linked = await auth.signInWithIdToken(
      IDTokenProvider.ID_TOKEN_PROVIDER_GOOGLE,
      idToken: await googleToken(email, nonce),
      nonce: nonce,
    );
    expect(linked.linked, isTrue);
    expect(linked.subject.id, first.subject.id);

    nonce = await other.idTokenNonce();
    final again = await other.signInWithIdToken(
      IDTokenProvider.ID_TOKEN_PROVIDER_GOOGLE,
      idToken: await googleToken(email, nonce),
      nonce: nonce,
    );
    expect(again.subject.id, first.subject.id);
    expect(again.session.method, 'id_token');
    expect((await other.currentSession())!.subject.id, first.subject.id);

    // The nonce was spent by that sign-in.
    await expectLater(
      other.signInWithIdToken(
        IDTokenProvider.ID_TOKEN_PROVIDER_GOOGLE,
        idToken: await googleToken(email, nonce),
        nonce: nonce,
      ),
      throwsA(predicate(YodAuth.isSignedOut)),
    );
  });

  test('password: set, sign in, reset', () async {
    const pw = 'a long and memorable passphrase';
    final email = freshEmail();
    final auth = client();
    await signIn(auth, email);
    await auth.setPassword(pw);

    final other = client();
    await expectLater(
      other.signInWithPassword(email, '$pw!'),
      throwsA(predicate(YodAuth.isInvalidCredentials)),
    );
    final res = await other.signInWithPassword(email, pw);
    expect(res.session.method, 'password');

    await other.startPasswordReset(email);
    final r = await other.redeem((await mailTo(email)).link);
    expect(r.purpose, LinkPurpose.LINK_PURPOSE_RESET_PASSWORD);
    expect(await auth.currentSession(), isNull);
    await expectLater(
      client().signInWithPassword(email, pw),
      throwsA(predicate(YodAuth.isInvalidCredentials)),
    );
    await other.setPassword('$pw!');
    await client().signInWithPassword(email, '$pw!');
  });

  test('a made-up token is not a session', () async {
    final store = MemorySessionStore();
    await store.write('exs_${'A' * 43}');
    expect(await client(store).currentSession(), isNull);
    expect(await store.read(), isNull);
  });
}

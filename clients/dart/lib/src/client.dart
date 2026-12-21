import 'dart:convert';

import 'package:connectrpc/connect.dart';
import 'package:crypto/crypto.dart';

import 'failure.dart';
import 'gen/yodauth/v1/auth.connect.client.dart';
import 'gen/yodauth/v1/auth.pb.dart';
import 'link.dart';
import 'session_store.dart';

/// Signs people in by e-mail link, short code, Google, Apple or password, and manages their
/// sessions.
///
/// Build the transport with [yodAuthHttpClient] and [bearerInterceptor] over the same
/// [SessionStore]:
///
/// ```dart
/// final store = SecureSessionStore(const FlutterSecureStorage()); // CookieSessionStore() on web
/// final transport = Transport(
///   baseUrl: 'https://api.example.com',
///   codec: const ProtoCodec(),
///   httpClient: yodAuthHttpClient(),
///   interceptors: [bearerInterceptor(store)],
/// );
/// final auth = YodAuth(transport, store);
/// ```
final class YodAuth {
  YodAuth(Transport transport, this.store)
    : client = AuthServiceClient(transport);

  final AuthServiceClient client;
  final SessionStore store;

  /// Asks for a sign-in link and short code, and returns the flow id that
  /// [redeemShortCode] needs on this device. It completes the same way whether or not the
  /// address may sign in. [route] is a route name from the product's allow-list.
  Future<String> startSignIn(String email, {String route = ''}) async {
    final res = await client.startEmailLink(
      StartEmailLinkRequest(email: email, route: route),
    );
    return res.flowId;
  }

  /// Asks for a link that moves the signed-in person to [newEmail]. Needs a recent sign-in;
  /// otherwise it fails with [Failure_Reason.REASON_STALE_SIGN_IN].
  Future<String> startEmailChange(String newEmail, {String route = ''}) async {
    final res = await client.startEmailChange(
      StartEmailChangeRequest(newEmail: newEmail, route: route),
    );
    return res.flowId;
  }

  /// What the link the app was opened with is for, without spending it: show the masked
  /// address and a button.
  Future<DescribeEmailLinkResponse> describe(Uri link) =>
      client.describeEmailLink(DescribeEmailLinkRequest(code: _code(link)));

  /// Redeems the link the app was opened with. Call it from a button, never on page load. A
  /// used, expired or unknown link fails with [Failure_Reason.REASON_LINK_GONE].
  Future<Redemption> redeem(Uri link) async {
    final res = await client.redeemEmailLink(
      RedeemEmailLinkRequest(code: _code(link)),
    );
    return _keep(res.redemption);
  }

  /// Redeems the 6-digit code from the e-mail, on the device that called [startSignIn].
  Future<Redemption> redeemShortCode(String flowId, String shortCode) async {
    final res = await client.redeemShortCode(
      RedeemShortCodeRequest(flowId: flowId, shortCode: shortCode.trim()),
    );
    return _keep(res.redemption);
  }

  /// Trades a token of the identity provider the product is leaving for a session, once.
  Future<ExchangeLegacyTokenResponse> exchangeLegacyToken(
    String legacyToken,
  ) async {
    final res = await client.exchangeLegacyToken(
      ExchangeLegacyTokenRequest(legacyToken: legacyToken),
    );
    if (res.token.isNotEmpty) await store.write(res.token);
    return res;
  }

  /// The signed-in person and session, or null when signed out. A rejected session is cleared
  /// from the store.
  Future<GetSessionResponse?> currentSession() async {
    try {
      return await client.getSession(GetSessionRequest());
    } on ConnectException catch (e) {
      if (e.code == Code.unauthenticated) {
        await store.clear();
        return null;
      }
      rethrow;
    }
  }

  /// The person's live sessions, most recently used first.
  Future<List<Session>> listSessions() async =>
      (await client.listSessions(ListSessionsRequest())).sessions;

  /// Ends one of the person's sessions, for a "signed-in devices" screen.
  Future<void> revokeSession(String sessionId) async {
    await client.revokeSession(RevokeSessionRequest(sessionId: sessionId));
  }

  /// Signs out of this device. The local token is cleared even when the server has already
  /// forgotten the session.
  Future<void> signOut() => _clearing(() => client.signOut(SignOutRequest()));

  /// Signs out of every device and disconnects every assistant.
  Future<void> signOutEverywhere() =>
      _clearing(() => client.signOutEverywhere(SignOutEverywhereRequest()));

  /// What an assistant asks for, for the consent screen. On the web the browser sends the
  /// binding cookie that ties the request to it; a request started in another browser fails
  /// with [Failure_Reason.REASON_REQUEST_GONE].
  Future<GetOAuthRequestResponse> oauthRequest(String requestId) =>
      client.getOAuthRequest(GetOAuthRequestRequest(requestId: requestId));

  /// Allows or denies an assistant's request, once. Navigate the browser to the returned URL
  /// (a top-level navigation, e.g. `window.location`): it completes the flow. Allowing needs a
  /// recent sign-in; [scopes], when given, narrow the requested ones.
  Future<Uri> decideOAuthRequest(
    String requestId, {
    required bool allow,
    List<String> scopes = const [],
  }) async {
    final res = await client.decideOAuthRequest(
      DecideOAuthRequestRequest(
        requestId: requestId,
        allow: allow,
        scopes: scopes,
      ),
    );
    return Uri.parse(res.redirectUrl);
  }

  /// The person's connected assistants, oldest first.
  Future<List<Grant>> listGrants() async =>
      (await client.listGrants(ListGrantsRequest())).grants;

  /// Disconnects an assistant at once.
  Future<void> revokeGrant(String grantId) async {
    await client.revokeGrant(RevokeGrantRequest(grantId: grantId));
  }

  /// A single-use nonce for one Google or Apple sign-in. Give Google's SDK the nonce as is and
  /// Apple's [appleNonce] of it, then pass the same raw nonce to [signInWithIdToken].
  Future<String> idTokenNonce() async =>
      (await client.getIDTokenNonce(GetIDTokenNonceRequest())).nonce;

  /// What Apple's SDK takes for the raw [nonce]: its SHA-256, hex-encoded. The server applies the
  /// same before comparing.
  static String appleNonce(String nonce) =>
      sha256.convert(utf8.encode(nonce)).toString();

  /// Signs in with an ID token from Google or Apple. Pass Apple's [authorizationCode] too, so the
  /// account's deletion can revoke the Apple sign-in. On the web, Apple's flow returns to the
  /// product's page with a state instead of a token: pass [appleState] and no [idToken].
  ///
  /// Signed in with a recent sign-in, this links the provider to the current account instead.
  /// An address the provider does not vouch for, on an existing account, fails with
  /// [Failure_Reason.REASON_EMAIL_PROOF_REQUIRED]: sign in by e-mail link and call this again.
  Future<SignInWithIDTokenResponse> signInWithIdToken(
    IDTokenProvider provider, {
    required String nonce,
    String idToken = '',
    String authorizationCode = '',
    String appleState = '',
  }) async {
    final res = await client.signInWithIDToken(
      SignInWithIDTokenRequest(
        provider: provider,
        idToken: idToken,
        nonce: nonce,
        authorizationCode: authorizationCode,
        appleState: appleState,
      ),
    );
    if (res.token.isNotEmpty) await store.write(res.token);
    return res;
  }

  /// Asks for a password reset link and short code; it completes the same way whether or not the
  /// address is known. Redeeming it (with [redeem] or [redeemShortCode]) removes the password,
  /// signs out every device and assistant, and signs in here with purpose
  /// [LinkPurpose.LINK_PURPOSE_RESET_PASSWORD]: then ask for a new password and call
  /// [setPassword].
  Future<String> startPasswordReset(String email, {String route = ''}) async {
    final res = await client.startPasswordReset(
      StartPasswordResetRequest(email: email, route: route),
    );
    return res.flowId;
  }

  /// Signs in with an e-mail and password. A mismatch fails with
  /// [Failure_Reason.REASON_INVALID_CREDENTIALS], which never says whether the address exists.
  Future<SignInWithPasswordResponse> signInWithPassword(
    String email,
    String password,
  ) async {
    final res = await client.signInWithPassword(
      SignInWithPasswordRequest(email: email, password: password),
    );
    if (res.token.isNotEmpty) await store.write(res.token);
    return res;
  }

  /// Sets the signed-in person's password and signs out their other devices. Needs a recent
  /// sign-in. A password the policy refuses fails with [Failure_Reason.REASON_PASSWORD_TOO_SHORT],
  /// [Failure_Reason.REASON_PASSWORD_TOO_LONG] or [Failure_Reason.REASON_PASSWORD_BLOCKED].
  Future<void> setPassword(String password) async {
    await client.setPassword(SetPasswordRequest(password: password));
  }

  /// Whether an error means the e-mail and password do not match.
  static bool isInvalidCredentials(Object error) =>
      reasonOf(error) == Failure_Reason.REASON_INVALID_CREDENTIALS;

  /// Whether an error means the person must prove the address by e-mail link before the
  /// provider can be linked.
  static bool isEmailProofRequired(Object error) =>
      reasonOf(error) == Failure_Reason.REASON_EMAIL_PROOF_REQUIRED;

  /// Whether an error means the person must sign in again.
  static bool isSignedOut(Object error) =>
      error is ConnectException && error.code == Code.unauthenticated;

  /// Whether an error means the assistant must start its request over.
  static bool isRequestGone(Object error) =>
      reasonOf(error) == Failure_Reason.REASON_REQUEST_GONE;

  /// Whether an error means the link or short code must be requested again.
  static bool isLinkGone(Object error) =>
      reasonOf(error) == Failure_Reason.REASON_LINK_GONE;

  static String _code(Uri link) {
    final code = linkCode(link);
    if (code == null) {
      throw ArgumentError.value(link, 'link', 'carries no code');
    }
    return code;
  }

  Future<Redemption> _keep(Redemption r) async {
    if (r.token.isNotEmpty) await store.write(r.token);
    return r;
  }

  Future<void> _clearing(Future<Object> Function() call) async {
    try {
      await call();
    } on ConnectException catch (e) {
      if (e.code != Code.unauthenticated) rethrow;
    } finally {
      await store.clear();
    }
  }
}

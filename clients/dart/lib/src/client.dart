import 'package:connectrpc/connect.dart';

import 'failure.dart';
import 'gen/yodauth/v1/auth.connect.client.dart';
import 'gen/yodauth/v1/auth.pb.dart';
import 'link.dart';
import 'session_store.dart';

/// Signs people in by e-mail link and manages their sessions.
///
/// Build the transport with [bearerInterceptor] over the same [SessionStore]:
///
/// ```dart
/// final store = SecureSessionStore(const FlutterSecureStorage()); // CookieSessionStore() on web
/// final transport = Transport(
///   baseUrl: 'https://api.example.com',
///   codec: const ProtoCodec(),
///   httpClient: createHttpClient(), // on web: createHttpClient(credentials: 'include')
///   interceptors: [bearerInterceptor(store)],
/// );
/// final auth = YodAuth(transport, store);
/// ```
final class YodAuth {
  YodAuth(Transport transport, this.store)
    : client = AuthServiceClient(transport);

  final AuthServiceClient client;
  final SessionStore store;

  /// Asks for a sign-in link. It completes the same way whether or not the address may sign in.
  Future<void> startSignIn(String email, {String continuePath = ''}) async {
    await client.startEmailLink(
      StartEmailLinkRequest(
        email: email,
        purpose: LinkPurpose.LINK_PURPOSE_SIGN_IN,
        continuePath: continuePath,
      ),
    );
  }

  /// Asks for a link that verifies the signed-in person's current address.
  Future<void> startVerifyEmail(String email) async {
    await client.startEmailLink(
      StartEmailLinkRequest(
        email: email,
        purpose: LinkPurpose.LINK_PURPOSE_VERIFY_EMAIL,
      ),
    );
  }

  /// Asks for a link that moves the signed-in person to a new address.
  Future<void> startChangeEmail(String newEmail) async {
    await client.startEmailLink(
      StartEmailLinkRequest(
        email: newEmail,
        purpose: LinkPurpose.LINK_PURPOSE_CHANGE_EMAIL,
      ),
    );
  }

  /// Redeems the link the app was opened with. Call it from a button, never on page load (see
  /// [linkCode]). A used, expired or unknown link fails with [Failure_Reason.REASON_LINK_GONE].
  Future<RedeemEmailLinkResponse> redeem(Uri link) async {
    final code = linkCode(link);
    if (code == null) {
      throw ArgumentError.value(link, 'link', 'carries no code');
    }
    final res = await client.redeemEmailLink(
      RedeemEmailLinkRequest(code: code),
    );
    if (res.token.isNotEmpty) {
      await store.write(res.token);
    }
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

  /// Signs out of this device, or of every device. The local token is cleared even when the
  /// server has already forgotten the session.
  Future<void> signOut({bool everywhere = false}) async {
    try {
      await client.signOut(SignOutRequest(everywhere: everywhere));
    } on ConnectException catch (e) {
      if (e.code != Code.unauthenticated) rethrow;
    } finally {
      await store.clear();
    }
  }

  /// Whether an error means the person must sign in again.
  static bool isSignedOut(Object error) =>
      error is ConnectException && error.code == Code.unauthenticated;

  /// Whether an error means the link must be requested again.
  static bool isLinkGone(Object error) =>
      reasonOf(error) == Failure_Reason.REASON_LINK_GONE;
}

//
//  Generated code. Do not modify.
//  source: yodauth/v1/auth.proto
//

import "package:connectrpc/connect.dart" as connect;
import "auth.pb.dart" as yodauthv1auth;

/// AuthService is what first-party clients call to sign in and manage their sessions.
/// Browsers authenticate with an HttpOnly cookie the server sets; native clients send
/// "Authorization: Bearer <token>". A request carrying both is refused.
/// Every failure carries a Failure detail; clients branch on Failure.reason, never on a message.
abstract final class AuthService {
  /// Fully-qualified name of the AuthService service.
  static const name = 'yodauth.v1.AuthService';

  /// StartEmailLink e-mails a one-time link. For SIGN_IN it answers the same whether or not the
  /// address is known or admitted. VERIFY_EMAIL and CHANGE_EMAIL need a signed-in caller.
  static const startEmailLink = connect.Spec(
    '/$name/StartEmailLink',
    connect.StreamType.unary,
    yodauthv1auth.StartEmailLinkRequest.new,
    yodauthv1auth.StartEmailLinkResponse.new,
  );

  /// RedeemEmailLink consumes the code from a link. For SIGN_IN it starts a session: a browser
  /// caller gets a cookie, any other caller gets the token in the response.
  static const redeemEmailLink = connect.Spec(
    '/$name/RedeemEmailLink',
    connect.StreamType.unary,
    yodauthv1auth.RedeemEmailLinkRequest.new,
    yodauthv1auth.RedeemEmailLinkResponse.new,
  );

  /// GetSession returns the caller's subject and session.
  static const getSession = connect.Spec(
    '/$name/GetSession',
    connect.StreamType.unary,
    yodauthv1auth.GetSessionRequest.new,
    yodauthv1auth.GetSessionResponse.new,
    idempotency: connect.Idempotency.noSideEffects,
  );

  /// ListSessions returns the caller's live sessions, most recently used first.
  static const listSessions = connect.Spec(
    '/$name/ListSessions',
    connect.StreamType.unary,
    yodauthv1auth.ListSessionsRequest.new,
    yodauthv1auth.ListSessionsResponse.new,
    idempotency: connect.Idempotency.noSideEffects,
  );

  /// RevokeSession ends one of the caller's sessions.
  static const revokeSession = connect.Spec(
    '/$name/RevokeSession',
    connect.StreamType.unary,
    yodauthv1auth.RevokeSessionRequest.new,
    yodauthv1auth.RevokeSessionResponse.new,
  );

  /// SignOut ends the caller's session, or all of them.
  static const signOut = connect.Spec(
    '/$name/SignOut',
    connect.StreamType.unary,
    yodauthv1auth.SignOutRequest.new,
    yodauthv1auth.SignOutResponse.new,
  );
}

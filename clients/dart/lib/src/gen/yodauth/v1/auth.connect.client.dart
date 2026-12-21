//
//  Generated code. Do not modify.
//  source: yodauth/v1/auth.proto
//

import "package:connectrpc/connect.dart" as connect;
import "auth.pb.dart" as yodauthv1auth;
import "auth.connect.spec.dart" as specs;

/// AuthService is what first-party clients call to sign in and manage their sessions.
/// Browsers authenticate with an HttpOnly cookie the server sets; native clients send
/// "Authorization: Bearer <token>". A request carrying both is refused.
/// Every failure carries a Failure detail; clients branch on Failure.reason, never on a message.
extension type AuthServiceClient (connect.Transport _transport) {
  /// StartEmailLink e-mails a one-time link. For SIGN_IN it answers the same whether or not the
  /// address is known or admitted. VERIFY_EMAIL and CHANGE_EMAIL need a signed-in caller.
  Future<yodauthv1auth.StartEmailLinkResponse> startEmailLink(
    yodauthv1auth.StartEmailLinkRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.startEmailLink,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// RedeemEmailLink consumes the code from a link. For SIGN_IN it starts a session: a browser
  /// caller gets a cookie, any other caller gets the token in the response.
  Future<yodauthv1auth.RedeemEmailLinkResponse> redeemEmailLink(
    yodauthv1auth.RedeemEmailLinkRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.redeemEmailLink,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// GetSession returns the caller's subject and session.
  Future<yodauthv1auth.GetSessionResponse> getSession(
    yodauthv1auth.GetSessionRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.getSession,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// ListSessions returns the caller's live sessions, most recently used first.
  Future<yodauthv1auth.ListSessionsResponse> listSessions(
    yodauthv1auth.ListSessionsRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.listSessions,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// RevokeSession ends one of the caller's sessions.
  Future<yodauthv1auth.RevokeSessionResponse> revokeSession(
    yodauthv1auth.RevokeSessionRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.revokeSession,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// SignOut ends the caller's session, or all of them.
  Future<yodauthv1auth.SignOutResponse> signOut(
    yodauthv1auth.SignOutRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.signOut,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }
}

//
//  Generated code. Do not modify.
//  source: yodauth/v1/auth.proto
//

import "package:connectrpc/connect.dart" as connect;
import "auth.pb.dart" as yodauthv1auth;
import "auth.connect.spec.dart" as specs;

/// AuthService is what first-party clients call to sign in and manage their sessions.
/// Browsers authenticate with an HttpOnly cookie the server sets; native clients send
/// "Authorization: Bearer <token>". A request carrying both is refused, and so is any call made
/// with an assistant's (OAuth) token.
/// Every failure carries a Failure detail; clients branch on Failure.reason, never on a message.
extension type AuthServiceClient (connect.Transport _transport) {
  /// StartEmailLink e-mails a sign-in link and a short code. It answers the same whether or not
  /// the address is known or admitted.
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

  /// DescribeEmailLink tells a redemption page what a link is for without spending it, so the
  /// page can show a button. Mail scanners load pages; only people press buttons.
  Future<yodauthv1auth.DescribeEmailLinkResponse> describeEmailLink(
    yodauthv1auth.DescribeEmailLinkRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.describeEmailLink,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// RedeemEmailLink spends the code from a link's fragment.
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

  /// RedeemShortCode spends the short code from the same e-mail, on the device that started it.
  Future<yodauthv1auth.RedeemShortCodeResponse> redeemShortCode(
    yodauthv1auth.RedeemShortCodeRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.redeemShortCode,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// StartEmailChange e-mails a link to a new address and a notice to the current one. It needs
  /// a recent sign-in.
  Future<yodauthv1auth.StartEmailChangeResponse> startEmailChange(
    yodauthv1auth.StartEmailChangeRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.startEmailChange,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// ExchangeLegacyToken trades a valid token of the identity provider the product is leaving for
  /// a session, once, so people already signed in stay signed in.
  Future<yodauthv1auth.ExchangeLegacyTokenResponse> exchangeLegacyToken(
    yodauthv1auth.ExchangeLegacyTokenRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.exchangeLegacyToken,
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

  /// SignOut ends the caller's session.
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

  /// SignOutEverywhere ends every session of the caller and revokes every assistant grant.
  Future<yodauthv1auth.SignOutEverywhereResponse> signOutEverywhere(
    yodauthv1auth.SignOutEverywhereRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.signOutEverywhere,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// GetOAuthRequest returns what an assistant asks for, for the product's consent screen. It
  /// decides nothing. The request must have been started in the same browser.
  Future<yodauthv1auth.GetOAuthRequestResponse> getOAuthRequest(
    yodauthv1auth.GetOAuthRequestRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.getOAuthRequest,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// DecideOAuthRequest allows or denies an assistant's request, once, and returns the URL the
  /// browser must go to next. Allowing needs a recent sign-in.
  Future<yodauthv1auth.DecideOAuthRequestResponse> decideOAuthRequest(
    yodauthv1auth.DecideOAuthRequestRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.decideOAuthRequest,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// ListGrants returns the caller's connected assistants, oldest first.
  Future<yodauthv1auth.ListGrantsResponse> listGrants(
    yodauthv1auth.ListGrantsRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.listGrants,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// RevokeGrant disconnects one of the caller's assistants at once.
  Future<yodauthv1auth.RevokeGrantResponse> revokeGrant(
    yodauthv1auth.RevokeGrantRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.revokeGrant,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// GetIDTokenNonce returns a single-use nonce to put in a Google or Apple sign-in request. Apple
  /// takes its SHA-256, hex-encoded; Google takes it as is.
  Future<yodauthv1auth.GetIDTokenNonceResponse> getIDTokenNonce(
    yodauthv1auth.GetIDTokenNonceRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.getIDTokenNonce,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// SignInWithIDToken signs in with an ID token from Google or Apple. Called by a signed-in
  /// caller with a recent sign-in, it links the provider to the caller instead.
  Future<yodauthv1auth.SignInWithIDTokenResponse> signInWithIDToken(
    yodauthv1auth.SignInWithIDTokenRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.signInWithIDToken,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// StartPasswordReset e-mails a reset link and short code. It answers the same whether or not
  /// the address is known. Redeeming the link removes the password, ends every session and
  /// assistant, and signs the person in (purpose LINK_PURPOSE_RESET_PASSWORD), for the app to ask
  /// for a new password with SetPassword.
  Future<yodauthv1auth.StartPasswordResetResponse> startPasswordReset(
    yodauthv1auth.StartPasswordResetRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.startPasswordReset,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// SignInWithPassword signs in with an e-mail and password. A wrong password, an unknown
  /// address and an address without a password all fail with REASON_INVALID_CREDENTIALS.
  Future<yodauthv1auth.SignInWithPasswordResponse> signInWithPassword(
    yodauthv1auth.SignInWithPasswordRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.signInWithPassword,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }

  /// SetPassword sets the caller's password and ends the caller's other sessions. It needs a recent
  /// sign-in.
  Future<yodauthv1auth.SetPasswordResponse> setPassword(
    yodauthv1auth.SetPasswordRequest input, {
    connect.Headers? headers,
    connect.AbortSignal? signal,
    Function(connect.Headers)? onHeader,
    Function(connect.Headers)? onTrailer,
  }) {
    return connect.Client(_transport).unary(
      specs.AuthService.setPassword,
      input,
      signal: signal,
      headers: headers,
      onHeader: onHeader,
      onTrailer: onTrailer,
    );
  }
}

//
//  Generated code. Do not modify.
//  source: yodauth/v1/auth.proto
//

import "package:connectrpc/connect.dart" as connect;
import "auth.pb.dart" as yodauthv1auth;

/// AuthService is what first-party clients call to sign in and manage their sessions.
/// Browsers authenticate with an HttpOnly cookie the server sets; native clients send
/// "Authorization: Bearer <token>". A request carrying both is refused, and so is any call made
/// with an assistant's (OAuth) token.
/// Every failure carries a Failure detail; clients branch on Failure.reason, never on a message.
abstract final class AuthService {
  /// Fully-qualified name of the AuthService service.
  static const name = 'yodauth.v1.AuthService';

  /// StartEmailLink e-mails a sign-in link and a short code. It answers the same whether or not
  /// the address is known or admitted.
  static const startEmailLink = connect.Spec(
    '/$name/StartEmailLink',
    connect.StreamType.unary,
    yodauthv1auth.StartEmailLinkRequest.new,
    yodauthv1auth.StartEmailLinkResponse.new,
  );

  /// DescribeEmailLink tells a redemption page what a link is for without spending it, so the
  /// page can show a button. Mail scanners load pages; only people press buttons.
  static const describeEmailLink = connect.Spec(
    '/$name/DescribeEmailLink',
    connect.StreamType.unary,
    yodauthv1auth.DescribeEmailLinkRequest.new,
    yodauthv1auth.DescribeEmailLinkResponse.new,
  );

  /// RedeemEmailLink spends the code from a link's fragment.
  static const redeemEmailLink = connect.Spec(
    '/$name/RedeemEmailLink',
    connect.StreamType.unary,
    yodauthv1auth.RedeemEmailLinkRequest.new,
    yodauthv1auth.RedeemEmailLinkResponse.new,
  );

  /// RedeemShortCode spends the short code from the same e-mail, on the device that started it.
  static const redeemShortCode = connect.Spec(
    '/$name/RedeemShortCode',
    connect.StreamType.unary,
    yodauthv1auth.RedeemShortCodeRequest.new,
    yodauthv1auth.RedeemShortCodeResponse.new,
  );

  /// StartEmailChange e-mails a link to a new address and a notice to the current one. It needs
  /// a recent sign-in.
  static const startEmailChange = connect.Spec(
    '/$name/StartEmailChange',
    connect.StreamType.unary,
    yodauthv1auth.StartEmailChangeRequest.new,
    yodauthv1auth.StartEmailChangeResponse.new,
  );

  /// ExchangeLegacyToken trades a valid token of the identity provider the product is leaving for
  /// a session, once, so people already signed in stay signed in.
  static const exchangeLegacyToken = connect.Spec(
    '/$name/ExchangeLegacyToken',
    connect.StreamType.unary,
    yodauthv1auth.ExchangeLegacyTokenRequest.new,
    yodauthv1auth.ExchangeLegacyTokenResponse.new,
  );

  /// GetSession returns the caller's subject and session.
  static const getSession = connect.Spec(
    '/$name/GetSession',
    connect.StreamType.unary,
    yodauthv1auth.GetSessionRequest.new,
    yodauthv1auth.GetSessionResponse.new,
  );

  /// ListSessions returns the caller's live sessions, most recently used first.
  static const listSessions = connect.Spec(
    '/$name/ListSessions',
    connect.StreamType.unary,
    yodauthv1auth.ListSessionsRequest.new,
    yodauthv1auth.ListSessionsResponse.new,
  );

  /// RevokeSession ends one of the caller's sessions.
  static const revokeSession = connect.Spec(
    '/$name/RevokeSession',
    connect.StreamType.unary,
    yodauthv1auth.RevokeSessionRequest.new,
    yodauthv1auth.RevokeSessionResponse.new,
  );

  /// SignOut ends the caller's session.
  static const signOut = connect.Spec(
    '/$name/SignOut',
    connect.StreamType.unary,
    yodauthv1auth.SignOutRequest.new,
    yodauthv1auth.SignOutResponse.new,
  );

  /// SignOutEverywhere ends every session of the caller and revokes every assistant grant.
  static const signOutEverywhere = connect.Spec(
    '/$name/SignOutEverywhere',
    connect.StreamType.unary,
    yodauthv1auth.SignOutEverywhereRequest.new,
    yodauthv1auth.SignOutEverywhereResponse.new,
  );

  /// GetOAuthRequest returns what an assistant asks for, for the product's consent screen. It
  /// decides nothing. The request must have been started in the same browser.
  static const getOAuthRequest = connect.Spec(
    '/$name/GetOAuthRequest',
    connect.StreamType.unary,
    yodauthv1auth.GetOAuthRequestRequest.new,
    yodauthv1auth.GetOAuthRequestResponse.new,
  );

  /// DecideOAuthRequest allows or denies an assistant's request, once, and returns the URL the
  /// browser must go to next. Allowing needs a recent sign-in.
  static const decideOAuthRequest = connect.Spec(
    '/$name/DecideOAuthRequest',
    connect.StreamType.unary,
    yodauthv1auth.DecideOAuthRequestRequest.new,
    yodauthv1auth.DecideOAuthRequestResponse.new,
  );

  /// ListGrants returns the caller's connected assistants, oldest first.
  static const listGrants = connect.Spec(
    '/$name/ListGrants',
    connect.StreamType.unary,
    yodauthv1auth.ListGrantsRequest.new,
    yodauthv1auth.ListGrantsResponse.new,
  );

  /// RevokeGrant disconnects one of the caller's assistants at once.
  static const revokeGrant = connect.Spec(
    '/$name/RevokeGrant',
    connect.StreamType.unary,
    yodauthv1auth.RevokeGrantRequest.new,
    yodauthv1auth.RevokeGrantResponse.new,
  );

  /// GetIDTokenNonce returns a single-use nonce to put in a Google or Apple sign-in request. Apple
  /// takes its SHA-256, hex-encoded; Google takes it as is.
  static const getIDTokenNonce = connect.Spec(
    '/$name/GetIDTokenNonce',
    connect.StreamType.unary,
    yodauthv1auth.GetIDTokenNonceRequest.new,
    yodauthv1auth.GetIDTokenNonceResponse.new,
  );

  /// SignInWithIDToken signs in with an ID token from Google or Apple. Called by a signed-in
  /// caller with a recent sign-in, it links the provider to the caller instead.
  static const signInWithIDToken = connect.Spec(
    '/$name/SignInWithIDToken',
    connect.StreamType.unary,
    yodauthv1auth.SignInWithIDTokenRequest.new,
    yodauthv1auth.SignInWithIDTokenResponse.new,
  );

  /// StartPasswordReset e-mails a reset link and short code. It answers the same whether or not
  /// the address is known. Redeeming the link removes the password, ends every session and
  /// assistant, and signs the person in (purpose LINK_PURPOSE_RESET_PASSWORD), for the app to ask
  /// for a new password with SetPassword.
  static const startPasswordReset = connect.Spec(
    '/$name/StartPasswordReset',
    connect.StreamType.unary,
    yodauthv1auth.StartPasswordResetRequest.new,
    yodauthv1auth.StartPasswordResetResponse.new,
  );

  /// SignInWithPassword signs in with an e-mail and password. A wrong password, an unknown
  /// address and an address without a password all fail with REASON_INVALID_CREDENTIALS.
  static const signInWithPassword = connect.Spec(
    '/$name/SignInWithPassword',
    connect.StreamType.unary,
    yodauthv1auth.SignInWithPasswordRequest.new,
    yodauthv1auth.SignInWithPasswordResponse.new,
  );

  /// SetPassword sets the caller's password and ends the caller's other sessions. It needs a recent
  /// sign-in.
  static const setPassword = connect.Spec(
    '/$name/SetPassword',
    connect.StreamType.unary,
    yodauthv1auth.SetPasswordRequest.new,
    yodauthv1auth.SetPasswordResponse.new,
  );
}

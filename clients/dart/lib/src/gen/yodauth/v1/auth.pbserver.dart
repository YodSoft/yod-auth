// This is a generated file - do not edit.
//
// Generated from yodauth/v1/auth.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

import 'auth.pb.dart' as $2;
import 'auth.pbjson.dart';

export 'auth.pb.dart';

abstract class AuthServiceBase extends $pb.GeneratedService {
  $async.Future<$2.StartEmailLinkResponse> startEmailLink(
      $pb.ServerContext ctx, $2.StartEmailLinkRequest request);
  $async.Future<$2.DescribeEmailLinkResponse> describeEmailLink(
      $pb.ServerContext ctx, $2.DescribeEmailLinkRequest request);
  $async.Future<$2.RedeemEmailLinkResponse> redeemEmailLink(
      $pb.ServerContext ctx, $2.RedeemEmailLinkRequest request);
  $async.Future<$2.RedeemShortCodeResponse> redeemShortCode(
      $pb.ServerContext ctx, $2.RedeemShortCodeRequest request);
  $async.Future<$2.StartEmailChangeResponse> startEmailChange(
      $pb.ServerContext ctx, $2.StartEmailChangeRequest request);
  $async.Future<$2.ExchangeLegacyTokenResponse> exchangeLegacyToken(
      $pb.ServerContext ctx, $2.ExchangeLegacyTokenRequest request);
  $async.Future<$2.GetSessionResponse> getSession(
      $pb.ServerContext ctx, $2.GetSessionRequest request);
  $async.Future<$2.ListSessionsResponse> listSessions(
      $pb.ServerContext ctx, $2.ListSessionsRequest request);
  $async.Future<$2.RevokeSessionResponse> revokeSession(
      $pb.ServerContext ctx, $2.RevokeSessionRequest request);
  $async.Future<$2.SignOutResponse> signOut(
      $pb.ServerContext ctx, $2.SignOutRequest request);
  $async.Future<$2.SignOutEverywhereResponse> signOutEverywhere(
      $pb.ServerContext ctx, $2.SignOutEverywhereRequest request);
  $async.Future<$2.GetOAuthRequestResponse> getOAuthRequest(
      $pb.ServerContext ctx, $2.GetOAuthRequestRequest request);
  $async.Future<$2.DecideOAuthRequestResponse> decideOAuthRequest(
      $pb.ServerContext ctx, $2.DecideOAuthRequestRequest request);
  $async.Future<$2.ListGrantsResponse> listGrants(
      $pb.ServerContext ctx, $2.ListGrantsRequest request);
  $async.Future<$2.RevokeGrantResponse> revokeGrant(
      $pb.ServerContext ctx, $2.RevokeGrantRequest request);
  $async.Future<$2.GetIDTokenNonceResponse> getIDTokenNonce(
      $pb.ServerContext ctx, $2.GetIDTokenNonceRequest request);
  $async.Future<$2.SignInWithIDTokenResponse> signInWithIDToken(
      $pb.ServerContext ctx, $2.SignInWithIDTokenRequest request);
  $async.Future<$2.StartPasswordResetResponse> startPasswordReset(
      $pb.ServerContext ctx, $2.StartPasswordResetRequest request);
  $async.Future<$2.SignInWithPasswordResponse> signInWithPassword(
      $pb.ServerContext ctx, $2.SignInWithPasswordRequest request);
  $async.Future<$2.SetPasswordResponse> setPassword(
      $pb.ServerContext ctx, $2.SetPasswordRequest request);

  $pb.GeneratedMessage createRequest($core.String methodName) {
    switch (methodName) {
      case 'StartEmailLink':
        return $2.StartEmailLinkRequest();
      case 'DescribeEmailLink':
        return $2.DescribeEmailLinkRequest();
      case 'RedeemEmailLink':
        return $2.RedeemEmailLinkRequest();
      case 'RedeemShortCode':
        return $2.RedeemShortCodeRequest();
      case 'StartEmailChange':
        return $2.StartEmailChangeRequest();
      case 'ExchangeLegacyToken':
        return $2.ExchangeLegacyTokenRequest();
      case 'GetSession':
        return $2.GetSessionRequest();
      case 'ListSessions':
        return $2.ListSessionsRequest();
      case 'RevokeSession':
        return $2.RevokeSessionRequest();
      case 'SignOut':
        return $2.SignOutRequest();
      case 'SignOutEverywhere':
        return $2.SignOutEverywhereRequest();
      case 'GetOAuthRequest':
        return $2.GetOAuthRequestRequest();
      case 'DecideOAuthRequest':
        return $2.DecideOAuthRequestRequest();
      case 'ListGrants':
        return $2.ListGrantsRequest();
      case 'RevokeGrant':
        return $2.RevokeGrantRequest();
      case 'GetIDTokenNonce':
        return $2.GetIDTokenNonceRequest();
      case 'SignInWithIDToken':
        return $2.SignInWithIDTokenRequest();
      case 'StartPasswordReset':
        return $2.StartPasswordResetRequest();
      case 'SignInWithPassword':
        return $2.SignInWithPasswordRequest();
      case 'SetPassword':
        return $2.SetPasswordRequest();
      default:
        throw $core.ArgumentError('Unknown method: $methodName');
    }
  }

  $async.Future<$pb.GeneratedMessage> handleCall($pb.ServerContext ctx,
      $core.String methodName, $pb.GeneratedMessage request) {
    switch (methodName) {
      case 'StartEmailLink':
        return startEmailLink(ctx, request as $2.StartEmailLinkRequest);
      case 'DescribeEmailLink':
        return describeEmailLink(ctx, request as $2.DescribeEmailLinkRequest);
      case 'RedeemEmailLink':
        return redeemEmailLink(ctx, request as $2.RedeemEmailLinkRequest);
      case 'RedeemShortCode':
        return redeemShortCode(ctx, request as $2.RedeemShortCodeRequest);
      case 'StartEmailChange':
        return startEmailChange(ctx, request as $2.StartEmailChangeRequest);
      case 'ExchangeLegacyToken':
        return exchangeLegacyToken(
            ctx, request as $2.ExchangeLegacyTokenRequest);
      case 'GetSession':
        return getSession(ctx, request as $2.GetSessionRequest);
      case 'ListSessions':
        return listSessions(ctx, request as $2.ListSessionsRequest);
      case 'RevokeSession':
        return revokeSession(ctx, request as $2.RevokeSessionRequest);
      case 'SignOut':
        return signOut(ctx, request as $2.SignOutRequest);
      case 'SignOutEverywhere':
        return signOutEverywhere(ctx, request as $2.SignOutEverywhereRequest);
      case 'GetOAuthRequest':
        return getOAuthRequest(ctx, request as $2.GetOAuthRequestRequest);
      case 'DecideOAuthRequest':
        return decideOAuthRequest(ctx, request as $2.DecideOAuthRequestRequest);
      case 'ListGrants':
        return listGrants(ctx, request as $2.ListGrantsRequest);
      case 'RevokeGrant':
        return revokeGrant(ctx, request as $2.RevokeGrantRequest);
      case 'GetIDTokenNonce':
        return getIDTokenNonce(ctx, request as $2.GetIDTokenNonceRequest);
      case 'SignInWithIDToken':
        return signInWithIDToken(ctx, request as $2.SignInWithIDTokenRequest);
      case 'StartPasswordReset':
        return startPasswordReset(ctx, request as $2.StartPasswordResetRequest);
      case 'SignInWithPassword':
        return signInWithPassword(ctx, request as $2.SignInWithPasswordRequest);
      case 'SetPassword':
        return setPassword(ctx, request as $2.SetPasswordRequest);
      default:
        throw $core.ArgumentError('Unknown method: $methodName');
    }
  }

  $core.Map<$core.String, $core.dynamic> get $json => AuthServiceBase$json;
  $core.Map<$core.String, $core.Map<$core.String, $core.dynamic>>
      get $messageJson => AuthServiceBase$messageJson;
}

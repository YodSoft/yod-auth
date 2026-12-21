// This is a generated file - do not edit.
//
// Generated from yodauth/v1/auth.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

import 'package:protobuf/well_known_types/google/protobuf/timestamp.pbjson.dart'
    as $0;

@$core.Deprecated('Use iDTokenProviderDescriptor instead')
const IDTokenProvider$json = {
  '1': 'IDTokenProvider',
  '2': [
    {'1': 'ID_TOKEN_PROVIDER_UNSPECIFIED', '2': 0},
    {'1': 'ID_TOKEN_PROVIDER_GOOGLE', '2': 1},
    {'1': 'ID_TOKEN_PROVIDER_APPLE', '2': 2},
  ],
};

/// Descriptor for `IDTokenProvider`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List iDTokenProviderDescriptor = $convert.base64Decode(
    'Cg9JRFRva2VuUHJvdmlkZXISIQodSURfVE9LRU5fUFJPVklERVJfVU5TUEVDSUZJRUQQABIcCh'
    'hJRF9UT0tFTl9QUk9WSURFUl9HT09HTEUQARIbChdJRF9UT0tFTl9QUk9WSURFUl9BUFBMRRAC');

@$core.Deprecated('Use linkPurposeDescriptor instead')
const LinkPurpose$json = {
  '1': 'LinkPurpose',
  '2': [
    {'1': 'LINK_PURPOSE_UNSPECIFIED', '2': 0},
    {'1': 'LINK_PURPOSE_SIGN_IN', '2': 1},
    {'1': 'LINK_PURPOSE_CHANGE_EMAIL', '2': 2},
    {'1': 'LINK_PURPOSE_RESET_PASSWORD', '2': 3},
  ],
};

/// Descriptor for `LinkPurpose`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List linkPurposeDescriptor = $convert.base64Decode(
    'CgtMaW5rUHVycG9zZRIcChhMSU5LX1BVUlBPU0VfVU5TUEVDSUZJRUQQABIYChRMSU5LX1BVUl'
    'BPU0VfU0lHTl9JThABEh0KGUxJTktfUFVSUE9TRV9DSEFOR0VfRU1BSUwQAhIfChtMSU5LX1BV'
    'UlBPU0VfUkVTRVRfUEFTU1dPUkQQAw==');

@$core.Deprecated('Use subjectDescriptor instead')
const Subject$json = {
  '1': 'Subject',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'email', '3': 2, '4': 1, '5': 9, '10': 'email'},
    {'1': 'email_verified', '3': 3, '4': 1, '5': 8, '10': 'emailVerified'},
  ],
};

/// Descriptor for `Subject`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subjectDescriptor = $convert.base64Decode(
    'CgdTdWJqZWN0Eg4KAmlkGAEgASgJUgJpZBIUCgVlbWFpbBgCIAEoCVIFZW1haWwSJQoOZW1haW'
    'xfdmVyaWZpZWQYAyABKAhSDWVtYWlsVmVyaWZpZWQ=');

@$core.Deprecated('Use sessionDescriptor instead')
const Session$json = {
  '1': 'Session',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'method', '3': 2, '4': 1, '5': 9, '10': 'method'},
    {
      '1': 'created_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'authenticated_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'authenticatedAt'
    },
    {
      '1': 'last_seen_at',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastSeenAt'
    },
    {
      '1': 'expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {'1': 'user_agent', '3': 7, '4': 1, '5': 9, '10': 'userAgent'},
    {'1': 'current', '3': 8, '4': 1, '5': 8, '10': 'current'},
  ],
};

/// Descriptor for `Session`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDescriptor = $convert.base64Decode(
    'CgdTZXNzaW9uEg4KAmlkGAEgASgJUgJpZBIWCgZtZXRob2QYAiABKAlSBm1ldGhvZBI5Cgpjcm'
    'VhdGVkX2F0GAMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYXRlZEF0EkUK'
    'EGF1dGhlbnRpY2F0ZWRfYXQYBCABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUg9hdX'
    'RoZW50aWNhdGVkQXQSPAoMbGFzdF9zZWVuX2F0GAUgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRp'
    'bWVzdGFtcFIKbGFzdFNlZW5BdBI5CgpleHBpcmVzX2F0GAYgASgLMhouZ29vZ2xlLnByb3RvYn'
    'VmLlRpbWVzdGFtcFIJZXhwaXJlc0F0Eh0KCnVzZXJfYWdlbnQYByABKAlSCXVzZXJBZ2VudBIY'
    'CgdjdXJyZW50GAggASgIUgdjdXJyZW50');

@$core.Deprecated('Use redemptionDescriptor instead')
const Redemption$json = {
  '1': 'Redemption',
  '2': [
    {
      '1': 'purpose',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.yodauth.v1.LinkPurpose',
      '10': 'purpose'
    },
    {
      '1': 'subject',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Subject',
      '10': 'subject'
    },
    {'1': 'created', '3': 3, '4': 1, '5': 8, '10': 'created'},
    {'1': 'route', '3': 4, '4': 1, '5': 9, '10': 'route'},
    {
      '1': 'session',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Session',
      '10': 'session'
    },
    {'1': 'token', '3': 6, '4': 1, '5': 9, '10': 'token'},
  ],
};

/// Descriptor for `Redemption`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List redemptionDescriptor = $convert.base64Decode(
    'CgpSZWRlbXB0aW9uEjEKB3B1cnBvc2UYASABKA4yFy55b2RhdXRoLnYxLkxpbmtQdXJwb3NlUg'
    'dwdXJwb3NlEi0KB3N1YmplY3QYAiABKAsyEy55b2RhdXRoLnYxLlN1YmplY3RSB3N1YmplY3QS'
    'GAoHY3JlYXRlZBgDIAEoCFIHY3JlYXRlZBIUCgVyb3V0ZRgEIAEoCVIFcm91dGUSLQoHc2Vzc2'
    'lvbhgFIAEoCzITLnlvZGF1dGgudjEuU2Vzc2lvblIHc2Vzc2lvbhIUCgV0b2tlbhgGIAEoCVIF'
    'dG9rZW4=');

@$core.Deprecated('Use startEmailLinkRequestDescriptor instead')
const StartEmailLinkRequest$json = {
  '1': 'StartEmailLinkRequest',
  '2': [
    {'1': 'email', '3': 1, '4': 1, '5': 9, '10': 'email'},
    {'1': 'route', '3': 2, '4': 1, '5': 9, '10': 'route'},
  ],
};

/// Descriptor for `StartEmailLinkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEmailLinkRequestDescriptor = $convert.base64Decode(
    'ChVTdGFydEVtYWlsTGlua1JlcXVlc3QSFAoFZW1haWwYASABKAlSBWVtYWlsEhQKBXJvdXRlGA'
    'IgASgJUgVyb3V0ZQ==');

@$core.Deprecated('Use startEmailLinkResponseDescriptor instead')
const StartEmailLinkResponse$json = {
  '1': 'StartEmailLinkResponse',
  '2': [
    {'1': 'flow_id', '3': 1, '4': 1, '5': 9, '10': 'flowId'},
  ],
};

/// Descriptor for `StartEmailLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEmailLinkResponseDescriptor =
    $convert.base64Decode(
        'ChZTdGFydEVtYWlsTGlua1Jlc3BvbnNlEhcKB2Zsb3dfaWQYASABKAlSBmZsb3dJZA==');

@$core.Deprecated('Use describeEmailLinkRequestDescriptor instead')
const DescribeEmailLinkRequest$json = {
  '1': 'DescribeEmailLinkRequest',
  '2': [
    {'1': 'code', '3': 1, '4': 1, '5': 9, '10': 'code'},
  ],
};

/// Descriptor for `DescribeEmailLinkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List describeEmailLinkRequestDescriptor =
    $convert.base64Decode(
        'ChhEZXNjcmliZUVtYWlsTGlua1JlcXVlc3QSEgoEY29kZRgBIAEoCVIEY29kZQ==');

@$core.Deprecated('Use describeEmailLinkResponseDescriptor instead')
const DescribeEmailLinkResponse$json = {
  '1': 'DescribeEmailLinkResponse',
  '2': [
    {
      '1': 'purpose',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.yodauth.v1.LinkPurpose',
      '10': 'purpose'
    },
    {'1': 'email_masked', '3': 2, '4': 1, '5': 9, '10': 'emailMasked'},
    {'1': 'route', '3': 3, '4': 1, '5': 9, '10': 'route'},
  ],
};

/// Descriptor for `DescribeEmailLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List describeEmailLinkResponseDescriptor = $convert.base64Decode(
    'ChlEZXNjcmliZUVtYWlsTGlua1Jlc3BvbnNlEjEKB3B1cnBvc2UYASABKA4yFy55b2RhdXRoLn'
    'YxLkxpbmtQdXJwb3NlUgdwdXJwb3NlEiEKDGVtYWlsX21hc2tlZBgCIAEoCVILZW1haWxNYXNr'
    'ZWQSFAoFcm91dGUYAyABKAlSBXJvdXRl');

@$core.Deprecated('Use redeemEmailLinkRequestDescriptor instead')
const RedeemEmailLinkRequest$json = {
  '1': 'RedeemEmailLinkRequest',
  '2': [
    {'1': 'code', '3': 1, '4': 1, '5': 9, '10': 'code'},
  ],
};

/// Descriptor for `RedeemEmailLinkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List redeemEmailLinkRequestDescriptor =
    $convert.base64Decode(
        'ChZSZWRlZW1FbWFpbExpbmtSZXF1ZXN0EhIKBGNvZGUYASABKAlSBGNvZGU=');

@$core.Deprecated('Use redeemEmailLinkResponseDescriptor instead')
const RedeemEmailLinkResponse$json = {
  '1': 'RedeemEmailLinkResponse',
  '2': [
    {
      '1': 'redemption',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Redemption',
      '10': 'redemption'
    },
  ],
};

/// Descriptor for `RedeemEmailLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List redeemEmailLinkResponseDescriptor =
    $convert.base64Decode(
        'ChdSZWRlZW1FbWFpbExpbmtSZXNwb25zZRI2CgpyZWRlbXB0aW9uGAEgASgLMhYueW9kYXV0aC'
        '52MS5SZWRlbXB0aW9uUgpyZWRlbXB0aW9u');

@$core.Deprecated('Use redeemShortCodeRequestDescriptor instead')
const RedeemShortCodeRequest$json = {
  '1': 'RedeemShortCodeRequest',
  '2': [
    {'1': 'flow_id', '3': 1, '4': 1, '5': 9, '10': 'flowId'},
    {'1': 'short_code', '3': 2, '4': 1, '5': 9, '10': 'shortCode'},
  ],
};

/// Descriptor for `RedeemShortCodeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List redeemShortCodeRequestDescriptor =
    $convert.base64Decode(
        'ChZSZWRlZW1TaG9ydENvZGVSZXF1ZXN0EhcKB2Zsb3dfaWQYASABKAlSBmZsb3dJZBIdCgpzaG'
        '9ydF9jb2RlGAIgASgJUglzaG9ydENvZGU=');

@$core.Deprecated('Use redeemShortCodeResponseDescriptor instead')
const RedeemShortCodeResponse$json = {
  '1': 'RedeemShortCodeResponse',
  '2': [
    {
      '1': 'redemption',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Redemption',
      '10': 'redemption'
    },
  ],
};

/// Descriptor for `RedeemShortCodeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List redeemShortCodeResponseDescriptor =
    $convert.base64Decode(
        'ChdSZWRlZW1TaG9ydENvZGVSZXNwb25zZRI2CgpyZWRlbXB0aW9uGAEgASgLMhYueW9kYXV0aC'
        '52MS5SZWRlbXB0aW9uUgpyZWRlbXB0aW9u');

@$core.Deprecated('Use startEmailChangeRequestDescriptor instead')
const StartEmailChangeRequest$json = {
  '1': 'StartEmailChangeRequest',
  '2': [
    {'1': 'new_email', '3': 1, '4': 1, '5': 9, '10': 'newEmail'},
    {'1': 'route', '3': 2, '4': 1, '5': 9, '10': 'route'},
  ],
};

/// Descriptor for `StartEmailChangeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEmailChangeRequestDescriptor =
    $convert.base64Decode(
        'ChdTdGFydEVtYWlsQ2hhbmdlUmVxdWVzdBIbCgluZXdfZW1haWwYASABKAlSCG5ld0VtYWlsEh'
        'QKBXJvdXRlGAIgASgJUgVyb3V0ZQ==');

@$core.Deprecated('Use startEmailChangeResponseDescriptor instead')
const StartEmailChangeResponse$json = {
  '1': 'StartEmailChangeResponse',
  '2': [
    {'1': 'flow_id', '3': 1, '4': 1, '5': 9, '10': 'flowId'},
  ],
};

/// Descriptor for `StartEmailChangeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEmailChangeResponseDescriptor =
    $convert.base64Decode(
        'ChhTdGFydEVtYWlsQ2hhbmdlUmVzcG9uc2USFwoHZmxvd19pZBgBIAEoCVIGZmxvd0lk');

@$core.Deprecated('Use exchangeLegacyTokenRequestDescriptor instead')
const ExchangeLegacyTokenRequest$json = {
  '1': 'ExchangeLegacyTokenRequest',
  '2': [
    {'1': 'legacy_token', '3': 1, '4': 1, '5': 9, '10': 'legacyToken'},
  ],
};

/// Descriptor for `ExchangeLegacyTokenRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List exchangeLegacyTokenRequestDescriptor =
    $convert.base64Decode(
        'ChpFeGNoYW5nZUxlZ2FjeVRva2VuUmVxdWVzdBIhCgxsZWdhY3lfdG9rZW4YASABKAlSC2xlZ2'
        'FjeVRva2Vu');

@$core.Deprecated('Use exchangeLegacyTokenResponseDescriptor instead')
const ExchangeLegacyTokenResponse$json = {
  '1': 'ExchangeLegacyTokenResponse',
  '2': [
    {
      '1': 'subject',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Subject',
      '10': 'subject'
    },
    {
      '1': 'session',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Session',
      '10': 'session'
    },
    {'1': 'token', '3': 3, '4': 1, '5': 9, '10': 'token'},
  ],
};

/// Descriptor for `ExchangeLegacyTokenResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List exchangeLegacyTokenResponseDescriptor =
    $convert.base64Decode(
        'ChtFeGNoYW5nZUxlZ2FjeVRva2VuUmVzcG9uc2USLQoHc3ViamVjdBgBIAEoCzITLnlvZGF1dG'
        'gudjEuU3ViamVjdFIHc3ViamVjdBItCgdzZXNzaW9uGAIgASgLMhMueW9kYXV0aC52MS5TZXNz'
        'aW9uUgdzZXNzaW9uEhQKBXRva2VuGAMgASgJUgV0b2tlbg==');

@$core.Deprecated('Use getSessionRequestDescriptor instead')
const GetSessionRequest$json = {
  '1': 'GetSessionRequest',
};

/// Descriptor for `GetSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSessionRequestDescriptor =
    $convert.base64Decode('ChFHZXRTZXNzaW9uUmVxdWVzdA==');

@$core.Deprecated('Use getSessionResponseDescriptor instead')
const GetSessionResponse$json = {
  '1': 'GetSessionResponse',
  '2': [
    {
      '1': 'subject',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Subject',
      '10': 'subject'
    },
    {
      '1': 'session',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `GetSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSessionResponseDescriptor = $convert.base64Decode(
    'ChJHZXRTZXNzaW9uUmVzcG9uc2USLQoHc3ViamVjdBgBIAEoCzITLnlvZGF1dGgudjEuU3Viam'
    'VjdFIHc3ViamVjdBItCgdzZXNzaW9uGAIgASgLMhMueW9kYXV0aC52MS5TZXNzaW9uUgdzZXNz'
    'aW9u');

@$core.Deprecated('Use listSessionsRequestDescriptor instead')
const ListSessionsRequest$json = {
  '1': 'ListSessionsRequest',
};

/// Descriptor for `ListSessionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsRequestDescriptor =
    $convert.base64Decode('ChNMaXN0U2Vzc2lvbnNSZXF1ZXN0');

@$core.Deprecated('Use listSessionsResponseDescriptor instead')
const ListSessionsResponse$json = {
  '1': 'ListSessionsResponse',
  '2': [
    {
      '1': 'sessions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.yodauth.v1.Session',
      '10': 'sessions'
    },
  ],
};

/// Descriptor for `ListSessionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0U2Vzc2lvbnNSZXNwb25zZRIvCghzZXNzaW9ucxgBIAMoCzITLnlvZGF1dGgudjEuU2'
    'Vzc2lvblIIc2Vzc2lvbnM=');

@$core.Deprecated('Use revokeSessionRequestDescriptor instead')
const RevokeSessionRequest$json = {
  '1': 'RevokeSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `RevokeSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeSessionRequestDescriptor = $convert.base64Decode(
    'ChRSZXZva2VTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQ=');

@$core.Deprecated('Use revokeSessionResponseDescriptor instead')
const RevokeSessionResponse$json = {
  '1': 'RevokeSessionResponse',
};

/// Descriptor for `RevokeSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeSessionResponseDescriptor =
    $convert.base64Decode('ChVSZXZva2VTZXNzaW9uUmVzcG9uc2U=');

@$core.Deprecated('Use signOutRequestDescriptor instead')
const SignOutRequest$json = {
  '1': 'SignOutRequest',
};

/// Descriptor for `SignOutRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signOutRequestDescriptor =
    $convert.base64Decode('Cg5TaWduT3V0UmVxdWVzdA==');

@$core.Deprecated('Use signOutResponseDescriptor instead')
const SignOutResponse$json = {
  '1': 'SignOutResponse',
};

/// Descriptor for `SignOutResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signOutResponseDescriptor =
    $convert.base64Decode('Cg9TaWduT3V0UmVzcG9uc2U=');

@$core.Deprecated('Use signOutEverywhereRequestDescriptor instead')
const SignOutEverywhereRequest$json = {
  '1': 'SignOutEverywhereRequest',
};

/// Descriptor for `SignOutEverywhereRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signOutEverywhereRequestDescriptor =
    $convert.base64Decode('ChhTaWduT3V0RXZlcnl3aGVyZVJlcXVlc3Q=');

@$core.Deprecated('Use signOutEverywhereResponseDescriptor instead')
const SignOutEverywhereResponse$json = {
  '1': 'SignOutEverywhereResponse',
};

/// Descriptor for `SignOutEverywhereResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signOutEverywhereResponseDescriptor =
    $convert.base64Decode('ChlTaWduT3V0RXZlcnl3aGVyZVJlc3BvbnNl');

@$core.Deprecated('Use getOAuthRequestRequestDescriptor instead')
const GetOAuthRequestRequest$json = {
  '1': 'GetOAuthRequestRequest',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
  ],
};

/// Descriptor for `GetOAuthRequestRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getOAuthRequestRequestDescriptor =
    $convert.base64Decode(
        'ChZHZXRPQXV0aFJlcXVlc3RSZXF1ZXN0Eh0KCnJlcXVlc3RfaWQYASABKAlSCXJlcXVlc3RJZA'
        '==');

@$core.Deprecated('Use getOAuthRequestResponseDescriptor instead')
const GetOAuthRequestResponse$json = {
  '1': 'GetOAuthRequestResponse',
  '2': [
    {'1': 'client_name', '3': 1, '4': 1, '5': 9, '10': 'clientName'},
    {'1': 'client_id', '3': 2, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'redirect_uri', '3': 3, '4': 1, '5': 9, '10': 'redirectUri'},
    {'1': 'loopback', '3': 4, '4': 1, '5': 8, '10': 'loopback'},
    {'1': 'scopes', '3': 5, '4': 3, '5': 9, '10': 'scopes'},
    {'1': 'resource', '3': 6, '4': 1, '5': 9, '10': 'resource'},
  ],
};

/// Descriptor for `GetOAuthRequestResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getOAuthRequestResponseDescriptor = $convert.base64Decode(
    'ChdHZXRPQXV0aFJlcXVlc3RSZXNwb25zZRIfCgtjbGllbnRfbmFtZRgBIAEoCVIKY2xpZW50Tm'
    'FtZRIbCgljbGllbnRfaWQYAiABKAlSCGNsaWVudElkEiEKDHJlZGlyZWN0X3VyaRgDIAEoCVIL'
    'cmVkaXJlY3RVcmkSGgoIbG9vcGJhY2sYBCABKAhSCGxvb3BiYWNrEhYKBnNjb3BlcxgFIAMoCV'
    'IGc2NvcGVzEhoKCHJlc291cmNlGAYgASgJUghyZXNvdXJjZQ==');

@$core.Deprecated('Use decideOAuthRequestRequestDescriptor instead')
const DecideOAuthRequestRequest$json = {
  '1': 'DecideOAuthRequestRequest',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'allow', '3': 2, '4': 1, '5': 8, '10': 'allow'},
    {'1': 'scopes', '3': 3, '4': 3, '5': 9, '10': 'scopes'},
  ],
};

/// Descriptor for `DecideOAuthRequestRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideOAuthRequestRequestDescriptor =
    $convert.base64Decode(
        'ChlEZWNpZGVPQXV0aFJlcXVlc3RSZXF1ZXN0Eh0KCnJlcXVlc3RfaWQYASABKAlSCXJlcXVlc3'
        'RJZBIUCgVhbGxvdxgCIAEoCFIFYWxsb3cSFgoGc2NvcGVzGAMgAygJUgZzY29wZXM=');

@$core.Deprecated('Use decideOAuthRequestResponseDescriptor instead')
const DecideOAuthRequestResponse$json = {
  '1': 'DecideOAuthRequestResponse',
  '2': [
    {'1': 'redirect_url', '3': 1, '4': 1, '5': 9, '10': 'redirectUrl'},
  ],
};

/// Descriptor for `DecideOAuthRequestResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideOAuthRequestResponseDescriptor =
    $convert.base64Decode(
        'ChpEZWNpZGVPQXV0aFJlcXVlc3RSZXNwb25zZRIhCgxyZWRpcmVjdF91cmwYASABKAlSC3JlZG'
        'lyZWN0VXJs');

@$core.Deprecated('Use grantDescriptor instead')
const Grant$json = {
  '1': 'Grant',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'client_id', '3': 2, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'client_name', '3': 3, '4': 1, '5': 9, '10': 'clientName'},
    {'1': 'resource', '3': 4, '4': 1, '5': 9, '10': 'resource'},
    {'1': 'scopes', '3': 5, '4': 3, '5': 9, '10': 'scopes'},
    {
      '1': 'created_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'last_used_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastUsedAt'
    },
  ],
};

/// Descriptor for `Grant`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List grantDescriptor = $convert.base64Decode(
    'CgVHcmFudBIOCgJpZBgBIAEoCVICaWQSGwoJY2xpZW50X2lkGAIgASgJUghjbGllbnRJZBIfCg'
    'tjbGllbnRfbmFtZRgDIAEoCVIKY2xpZW50TmFtZRIaCghyZXNvdXJjZRgEIAEoCVIIcmVzb3Vy'
    'Y2USFgoGc2NvcGVzGAUgAygJUgZzY29wZXMSOQoKY3JlYXRlZF9hdBgGIAEoCzIaLmdvb2dsZS'
    '5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI8CgxsYXN0X3VzZWRfYXQYByABKAsyGi5n'
    'b29nbGUucHJvdG9idWYuVGltZXN0YW1wUgpsYXN0VXNlZEF0');

@$core.Deprecated('Use listGrantsRequestDescriptor instead')
const ListGrantsRequest$json = {
  '1': 'ListGrantsRequest',
};

/// Descriptor for `ListGrantsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listGrantsRequestDescriptor =
    $convert.base64Decode('ChFMaXN0R3JhbnRzUmVxdWVzdA==');

@$core.Deprecated('Use listGrantsResponseDescriptor instead')
const ListGrantsResponse$json = {
  '1': 'ListGrantsResponse',
  '2': [
    {
      '1': 'grants',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.yodauth.v1.Grant',
      '10': 'grants'
    },
  ],
};

/// Descriptor for `ListGrantsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listGrantsResponseDescriptor = $convert.base64Decode(
    'ChJMaXN0R3JhbnRzUmVzcG9uc2USKQoGZ3JhbnRzGAEgAygLMhEueW9kYXV0aC52MS5HcmFudF'
    'IGZ3JhbnRz');

@$core.Deprecated('Use revokeGrantRequestDescriptor instead')
const RevokeGrantRequest$json = {
  '1': 'RevokeGrantRequest',
  '2': [
    {'1': 'grant_id', '3': 1, '4': 1, '5': 9, '10': 'grantId'},
  ],
};

/// Descriptor for `RevokeGrantRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeGrantRequestDescriptor =
    $convert.base64Decode(
        'ChJSZXZva2VHcmFudFJlcXVlc3QSGQoIZ3JhbnRfaWQYASABKAlSB2dyYW50SWQ=');

@$core.Deprecated('Use revokeGrantResponseDescriptor instead')
const RevokeGrantResponse$json = {
  '1': 'RevokeGrantResponse',
};

/// Descriptor for `RevokeGrantResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeGrantResponseDescriptor =
    $convert.base64Decode('ChNSZXZva2VHcmFudFJlc3BvbnNl');

@$core.Deprecated('Use getIDTokenNonceRequestDescriptor instead')
const GetIDTokenNonceRequest$json = {
  '1': 'GetIDTokenNonceRequest',
};

/// Descriptor for `GetIDTokenNonceRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getIDTokenNonceRequestDescriptor =
    $convert.base64Decode('ChZHZXRJRFRva2VuTm9uY2VSZXF1ZXN0');

@$core.Deprecated('Use getIDTokenNonceResponseDescriptor instead')
const GetIDTokenNonceResponse$json = {
  '1': 'GetIDTokenNonceResponse',
  '2': [
    {'1': 'nonce', '3': 1, '4': 1, '5': 9, '10': 'nonce'},
    {
      '1': 'expires_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `GetIDTokenNonceResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getIDTokenNonceResponseDescriptor = $convert.base64Decode(
    'ChdHZXRJRFRva2VuTm9uY2VSZXNwb25zZRIUCgVub25jZRgBIAEoCVIFbm9uY2USOQoKZXhwaX'
    'Jlc19hdBgCIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWV4cGlyZXNBdA==');

@$core.Deprecated('Use signInWithIDTokenRequestDescriptor instead')
const SignInWithIDTokenRequest$json = {
  '1': 'SignInWithIDTokenRequest',
  '2': [
    {
      '1': 'provider',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.yodauth.v1.IDTokenProvider',
      '10': 'provider'
    },
    {'1': 'id_token', '3': 2, '4': 1, '5': 9, '10': 'idToken'},
    {'1': 'nonce', '3': 3, '4': 1, '5': 9, '10': 'nonce'},
    {
      '1': 'authorization_code',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'authorizationCode'
    },
    {'1': 'apple_state', '3': 5, '4': 1, '5': 9, '10': 'appleState'},
  ],
};

/// Descriptor for `SignInWithIDTokenRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signInWithIDTokenRequestDescriptor = $convert.base64Decode(
    'ChhTaWduSW5XaXRoSURUb2tlblJlcXVlc3QSNwoIcHJvdmlkZXIYASABKA4yGy55b2RhdXRoLn'
    'YxLklEVG9rZW5Qcm92aWRlclIIcHJvdmlkZXISGQoIaWRfdG9rZW4YAiABKAlSB2lkVG9rZW4S'
    'FAoFbm9uY2UYAyABKAlSBW5vbmNlEi0KEmF1dGhvcml6YXRpb25fY29kZRgEIAEoCVIRYXV0aG'
    '9yaXphdGlvbkNvZGUSHwoLYXBwbGVfc3RhdGUYBSABKAlSCmFwcGxlU3RhdGU=');

@$core.Deprecated('Use signInWithIDTokenResponseDescriptor instead')
const SignInWithIDTokenResponse$json = {
  '1': 'SignInWithIDTokenResponse',
  '2': [
    {
      '1': 'subject',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Subject',
      '10': 'subject'
    },
    {'1': 'created', '3': 2, '4': 1, '5': 8, '10': 'created'},
    {'1': 'linked', '3': 3, '4': 1, '5': 8, '10': 'linked'},
    {
      '1': 'session',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Session',
      '10': 'session'
    },
    {'1': 'token', '3': 5, '4': 1, '5': 9, '10': 'token'},
  ],
};

/// Descriptor for `SignInWithIDTokenResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signInWithIDTokenResponseDescriptor = $convert.base64Decode(
    'ChlTaWduSW5XaXRoSURUb2tlblJlc3BvbnNlEi0KB3N1YmplY3QYASABKAsyEy55b2RhdXRoLn'
    'YxLlN1YmplY3RSB3N1YmplY3QSGAoHY3JlYXRlZBgCIAEoCFIHY3JlYXRlZBIWCgZsaW5rZWQY'
    'AyABKAhSBmxpbmtlZBItCgdzZXNzaW9uGAQgASgLMhMueW9kYXV0aC52MS5TZXNzaW9uUgdzZX'
    'NzaW9uEhQKBXRva2VuGAUgASgJUgV0b2tlbg==');

@$core.Deprecated('Use startPasswordResetRequestDescriptor instead')
const StartPasswordResetRequest$json = {
  '1': 'StartPasswordResetRequest',
  '2': [
    {'1': 'email', '3': 1, '4': 1, '5': 9, '10': 'email'},
    {'1': 'route', '3': 2, '4': 1, '5': 9, '10': 'route'},
  ],
};

/// Descriptor for `StartPasswordResetRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startPasswordResetRequestDescriptor =
    $convert.base64Decode(
        'ChlTdGFydFBhc3N3b3JkUmVzZXRSZXF1ZXN0EhQKBWVtYWlsGAEgASgJUgVlbWFpbBIUCgVyb3'
        'V0ZRgCIAEoCVIFcm91dGU=');

@$core.Deprecated('Use startPasswordResetResponseDescriptor instead')
const StartPasswordResetResponse$json = {
  '1': 'StartPasswordResetResponse',
  '2': [
    {'1': 'flow_id', '3': 1, '4': 1, '5': 9, '10': 'flowId'},
  ],
};

/// Descriptor for `StartPasswordResetResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startPasswordResetResponseDescriptor =
    $convert.base64Decode(
        'ChpTdGFydFBhc3N3b3JkUmVzZXRSZXNwb25zZRIXCgdmbG93X2lkGAEgASgJUgZmbG93SWQ=');

@$core.Deprecated('Use signInWithPasswordRequestDescriptor instead')
const SignInWithPasswordRequest$json = {
  '1': 'SignInWithPasswordRequest',
  '2': [
    {'1': 'email', '3': 1, '4': 1, '5': 9, '10': 'email'},
    {'1': 'password', '3': 2, '4': 1, '5': 9, '10': 'password'},
  ],
};

/// Descriptor for `SignInWithPasswordRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signInWithPasswordRequestDescriptor =
    $convert.base64Decode(
        'ChlTaWduSW5XaXRoUGFzc3dvcmRSZXF1ZXN0EhQKBWVtYWlsGAEgASgJUgVlbWFpbBIaCghwYX'
        'Nzd29yZBgCIAEoCVIIcGFzc3dvcmQ=');

@$core.Deprecated('Use signInWithPasswordResponseDescriptor instead')
const SignInWithPasswordResponse$json = {
  '1': 'SignInWithPasswordResponse',
  '2': [
    {
      '1': 'subject',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Subject',
      '10': 'subject'
    },
    {
      '1': 'session',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.yodauth.v1.Session',
      '10': 'session'
    },
    {'1': 'token', '3': 3, '4': 1, '5': 9, '10': 'token'},
  ],
};

/// Descriptor for `SignInWithPasswordResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signInWithPasswordResponseDescriptor =
    $convert.base64Decode(
        'ChpTaWduSW5XaXRoUGFzc3dvcmRSZXNwb25zZRItCgdzdWJqZWN0GAEgASgLMhMueW9kYXV0aC'
        '52MS5TdWJqZWN0UgdzdWJqZWN0Ei0KB3Nlc3Npb24YAiABKAsyEy55b2RhdXRoLnYxLlNlc3Np'
        'b25SB3Nlc3Npb24SFAoFdG9rZW4YAyABKAlSBXRva2Vu');

@$core.Deprecated('Use setPasswordRequestDescriptor instead')
const SetPasswordRequest$json = {
  '1': 'SetPasswordRequest',
  '2': [
    {'1': 'password', '3': 1, '4': 1, '5': 9, '10': 'password'},
  ],
};

/// Descriptor for `SetPasswordRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setPasswordRequestDescriptor =
    $convert.base64Decode(
        'ChJTZXRQYXNzd29yZFJlcXVlc3QSGgoIcGFzc3dvcmQYASABKAlSCHBhc3N3b3Jk');

@$core.Deprecated('Use setPasswordResponseDescriptor instead')
const SetPasswordResponse$json = {
  '1': 'SetPasswordResponse',
};

/// Descriptor for `SetPasswordResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setPasswordResponseDescriptor =
    $convert.base64Decode('ChNTZXRQYXNzd29yZFJlc3BvbnNl');

@$core.Deprecated('Use failureDescriptor instead')
const Failure$json = {
  '1': 'Failure',
  '2': [
    {
      '1': 'reason',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.yodauth.v1.Failure.Reason',
      '10': 'reason'
    },
    {
      '1': 'retry_after',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Duration',
      '10': 'retryAfter'
    },
  ],
  '4': [Failure_Reason$json],
};

@$core.Deprecated('Use failureDescriptor instead')
const Failure_Reason$json = {
  '1': 'Reason',
  '2': [
    {'1': 'REASON_UNSPECIFIED', '2': 0},
    {'1': 'REASON_UNAUTHENTICATED', '2': 1},
    {'1': 'REASON_AMBIGUOUS_CREDENTIALS', '2': 2},
    {'1': 'REASON_LINK_GONE', '2': 3},
    {'1': 'REASON_NOT_ADMITTED', '2': 4},
    {'1': 'REASON_DISABLED', '2': 5},
    {'1': 'REASON_RATE_LIMITED', '2': 6},
    {'1': 'REASON_INVALID_EMAIL', '2': 7},
    {'1': 'REASON_INVALID_ARGUMENT', '2': 8},
    {'1': 'REASON_EXISTS', '2': 9},
    {'1': 'REASON_NOT_FOUND', '2': 10},
    {'1': 'REASON_STALE_SIGN_IN', '2': 11},
    {'1': 'REASON_ASSISTANT_REFUSED', '2': 12},
    {'1': 'REASON_UNAVAILABLE', '2': 13},
    {'1': 'REASON_REQUEST_GONE', '2': 14},
    {'1': 'REASON_EMAIL_PROOF_REQUIRED', '2': 15},
    {'1': 'REASON_INVALID_CREDENTIALS', '2': 16},
    {'1': 'REASON_PASSWORD_TOO_SHORT', '2': 17},
    {'1': 'REASON_PASSWORD_TOO_LONG', '2': 18},
    {'1': 'REASON_PASSWORD_BLOCKED', '2': 19},
  ],
};

/// Descriptor for `Failure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List failureDescriptor = $convert.base64Decode(
    'CgdGYWlsdXJlEjIKBnJlYXNvbhgBIAEoDjIaLnlvZGF1dGgudjEuRmFpbHVyZS5SZWFzb25SBn'
    'JlYXNvbhI6CgtyZXRyeV9hZnRlchgCIAEoCzIZLmdvb2dsZS5wcm90b2J1Zi5EdXJhdGlvblIK'
    'cmV0cnlBZnRlciKfBAoGUmVhc29uEhYKElJFQVNPTl9VTlNQRUNJRklFRBAAEhoKFlJFQVNPTl'
    '9VTkFVVEhFTlRJQ0FURUQQARIgChxSRUFTT05fQU1CSUdVT1VTX0NSRURFTlRJQUxTEAISFAoQ'
    'UkVBU09OX0xJTktfR09ORRADEhcKE1JFQVNPTl9OT1RfQURNSVRURUQQBBITCg9SRUFTT05fRE'
    'lTQUJMRUQQBRIXChNSRUFTT05fUkFURV9MSU1JVEVEEAYSGAoUUkVBU09OX0lOVkFMSURfRU1B'
    'SUwQBxIbChdSRUFTT05fSU5WQUxJRF9BUkdVTUVOVBAIEhEKDVJFQVNPTl9FWElTVFMQCRIUCh'
    'BSRUFTT05fTk9UX0ZPVU5EEAoSGAoUUkVBU09OX1NUQUxFX1NJR05fSU4QCxIcChhSRUFTT05f'
    'QVNTSVNUQU5UX1JFRlVTRUQQDBIWChJSRUFTT05fVU5BVkFJTEFCTEUQDRIXChNSRUFTT05fUk'
    'VRVUVTVF9HT05FEA4SHwobUkVBU09OX0VNQUlMX1BST09GX1JFUVVJUkVEEA8SHgoaUkVBU09O'
    'X0lOVkFMSURfQ1JFREVOVElBTFMQEBIdChlSRUFTT05fUEFTU1dPUkRfVE9PX1NIT1JUEBESHA'
    'oYUkVBU09OX1BBU1NXT1JEX1RPT19MT05HEBISGwoXUkVBU09OX1BBU1NXT1JEX0JMT0NLRUQQ'
    'Ew==');

const $core.Map<$core.String, $core.dynamic> AuthServiceBase$json = {
  '1': 'AuthService',
  '2': [
    {
      '1': 'StartEmailLink',
      '2': '.yodauth.v1.StartEmailLinkRequest',
      '3': '.yodauth.v1.StartEmailLinkResponse'
    },
    {
      '1': 'DescribeEmailLink',
      '2': '.yodauth.v1.DescribeEmailLinkRequest',
      '3': '.yodauth.v1.DescribeEmailLinkResponse'
    },
    {
      '1': 'RedeemEmailLink',
      '2': '.yodauth.v1.RedeemEmailLinkRequest',
      '3': '.yodauth.v1.RedeemEmailLinkResponse'
    },
    {
      '1': 'RedeemShortCode',
      '2': '.yodauth.v1.RedeemShortCodeRequest',
      '3': '.yodauth.v1.RedeemShortCodeResponse'
    },
    {
      '1': 'StartEmailChange',
      '2': '.yodauth.v1.StartEmailChangeRequest',
      '3': '.yodauth.v1.StartEmailChangeResponse'
    },
    {
      '1': 'ExchangeLegacyToken',
      '2': '.yodauth.v1.ExchangeLegacyTokenRequest',
      '3': '.yodauth.v1.ExchangeLegacyTokenResponse'
    },
    {
      '1': 'GetSession',
      '2': '.yodauth.v1.GetSessionRequest',
      '3': '.yodauth.v1.GetSessionResponse'
    },
    {
      '1': 'ListSessions',
      '2': '.yodauth.v1.ListSessionsRequest',
      '3': '.yodauth.v1.ListSessionsResponse'
    },
    {
      '1': 'RevokeSession',
      '2': '.yodauth.v1.RevokeSessionRequest',
      '3': '.yodauth.v1.RevokeSessionResponse'
    },
    {
      '1': 'SignOut',
      '2': '.yodauth.v1.SignOutRequest',
      '3': '.yodauth.v1.SignOutResponse'
    },
    {
      '1': 'SignOutEverywhere',
      '2': '.yodauth.v1.SignOutEverywhereRequest',
      '3': '.yodauth.v1.SignOutEverywhereResponse'
    },
    {
      '1': 'GetOAuthRequest',
      '2': '.yodauth.v1.GetOAuthRequestRequest',
      '3': '.yodauth.v1.GetOAuthRequestResponse'
    },
    {
      '1': 'DecideOAuthRequest',
      '2': '.yodauth.v1.DecideOAuthRequestRequest',
      '3': '.yodauth.v1.DecideOAuthRequestResponse'
    },
    {
      '1': 'ListGrants',
      '2': '.yodauth.v1.ListGrantsRequest',
      '3': '.yodauth.v1.ListGrantsResponse'
    },
    {
      '1': 'RevokeGrant',
      '2': '.yodauth.v1.RevokeGrantRequest',
      '3': '.yodauth.v1.RevokeGrantResponse'
    },
    {
      '1': 'GetIDTokenNonce',
      '2': '.yodauth.v1.GetIDTokenNonceRequest',
      '3': '.yodauth.v1.GetIDTokenNonceResponse'
    },
    {
      '1': 'SignInWithIDToken',
      '2': '.yodauth.v1.SignInWithIDTokenRequest',
      '3': '.yodauth.v1.SignInWithIDTokenResponse'
    },
    {
      '1': 'StartPasswordReset',
      '2': '.yodauth.v1.StartPasswordResetRequest',
      '3': '.yodauth.v1.StartPasswordResetResponse'
    },
    {
      '1': 'SignInWithPassword',
      '2': '.yodauth.v1.SignInWithPasswordRequest',
      '3': '.yodauth.v1.SignInWithPasswordResponse'
    },
    {
      '1': 'SetPassword',
      '2': '.yodauth.v1.SetPasswordRequest',
      '3': '.yodauth.v1.SetPasswordResponse'
    },
  ],
};

@$core.Deprecated('Use authServiceDescriptor instead')
const $core.Map<$core.String, $core.Map<$core.String, $core.dynamic>>
    AuthServiceBase$messageJson = {
  '.yodauth.v1.StartEmailLinkRequest': StartEmailLinkRequest$json,
  '.yodauth.v1.StartEmailLinkResponse': StartEmailLinkResponse$json,
  '.yodauth.v1.DescribeEmailLinkRequest': DescribeEmailLinkRequest$json,
  '.yodauth.v1.DescribeEmailLinkResponse': DescribeEmailLinkResponse$json,
  '.yodauth.v1.RedeemEmailLinkRequest': RedeemEmailLinkRequest$json,
  '.yodauth.v1.RedeemEmailLinkResponse': RedeemEmailLinkResponse$json,
  '.yodauth.v1.Redemption': Redemption$json,
  '.yodauth.v1.Subject': Subject$json,
  '.yodauth.v1.Session': Session$json,
  '.google.protobuf.Timestamp': $0.Timestamp$json,
  '.yodauth.v1.RedeemShortCodeRequest': RedeemShortCodeRequest$json,
  '.yodauth.v1.RedeemShortCodeResponse': RedeemShortCodeResponse$json,
  '.yodauth.v1.StartEmailChangeRequest': StartEmailChangeRequest$json,
  '.yodauth.v1.StartEmailChangeResponse': StartEmailChangeResponse$json,
  '.yodauth.v1.ExchangeLegacyTokenRequest': ExchangeLegacyTokenRequest$json,
  '.yodauth.v1.ExchangeLegacyTokenResponse': ExchangeLegacyTokenResponse$json,
  '.yodauth.v1.GetSessionRequest': GetSessionRequest$json,
  '.yodauth.v1.GetSessionResponse': GetSessionResponse$json,
  '.yodauth.v1.ListSessionsRequest': ListSessionsRequest$json,
  '.yodauth.v1.ListSessionsResponse': ListSessionsResponse$json,
  '.yodauth.v1.RevokeSessionRequest': RevokeSessionRequest$json,
  '.yodauth.v1.RevokeSessionResponse': RevokeSessionResponse$json,
  '.yodauth.v1.SignOutRequest': SignOutRequest$json,
  '.yodauth.v1.SignOutResponse': SignOutResponse$json,
  '.yodauth.v1.SignOutEverywhereRequest': SignOutEverywhereRequest$json,
  '.yodauth.v1.SignOutEverywhereResponse': SignOutEverywhereResponse$json,
  '.yodauth.v1.GetOAuthRequestRequest': GetOAuthRequestRequest$json,
  '.yodauth.v1.GetOAuthRequestResponse': GetOAuthRequestResponse$json,
  '.yodauth.v1.DecideOAuthRequestRequest': DecideOAuthRequestRequest$json,
  '.yodauth.v1.DecideOAuthRequestResponse': DecideOAuthRequestResponse$json,
  '.yodauth.v1.ListGrantsRequest': ListGrantsRequest$json,
  '.yodauth.v1.ListGrantsResponse': ListGrantsResponse$json,
  '.yodauth.v1.Grant': Grant$json,
  '.yodauth.v1.RevokeGrantRequest': RevokeGrantRequest$json,
  '.yodauth.v1.RevokeGrantResponse': RevokeGrantResponse$json,
  '.yodauth.v1.GetIDTokenNonceRequest': GetIDTokenNonceRequest$json,
  '.yodauth.v1.GetIDTokenNonceResponse': GetIDTokenNonceResponse$json,
  '.yodauth.v1.SignInWithIDTokenRequest': SignInWithIDTokenRequest$json,
  '.yodauth.v1.SignInWithIDTokenResponse': SignInWithIDTokenResponse$json,
  '.yodauth.v1.StartPasswordResetRequest': StartPasswordResetRequest$json,
  '.yodauth.v1.StartPasswordResetResponse': StartPasswordResetResponse$json,
  '.yodauth.v1.SignInWithPasswordRequest': SignInWithPasswordRequest$json,
  '.yodauth.v1.SignInWithPasswordResponse': SignInWithPasswordResponse$json,
  '.yodauth.v1.SetPasswordRequest': SetPasswordRequest$json,
  '.yodauth.v1.SetPasswordResponse': SetPasswordResponse$json,
};

/// Descriptor for `AuthService`. Decode as a `google.protobuf.ServiceDescriptorProto`.
final $typed_data.Uint8List authServiceDescriptor = $convert.base64Decode(
    'CgtBdXRoU2VydmljZRJXCg5TdGFydEVtYWlsTGluaxIhLnlvZGF1dGgudjEuU3RhcnRFbWFpbE'
    'xpbmtSZXF1ZXN0GiIueW9kYXV0aC52MS5TdGFydEVtYWlsTGlua1Jlc3BvbnNlEmAKEURlc2Ny'
    'aWJlRW1haWxMaW5rEiQueW9kYXV0aC52MS5EZXNjcmliZUVtYWlsTGlua1JlcXVlc3QaJS55b2'
    'RhdXRoLnYxLkRlc2NyaWJlRW1haWxMaW5rUmVzcG9uc2USWgoPUmVkZWVtRW1haWxMaW5rEiIu'
    'eW9kYXV0aC52MS5SZWRlZW1FbWFpbExpbmtSZXF1ZXN0GiMueW9kYXV0aC52MS5SZWRlZW1FbW'
    'FpbExpbmtSZXNwb25zZRJaCg9SZWRlZW1TaG9ydENvZGUSIi55b2RhdXRoLnYxLlJlZGVlbVNo'
    'b3J0Q29kZVJlcXVlc3QaIy55b2RhdXRoLnYxLlJlZGVlbVNob3J0Q29kZVJlc3BvbnNlEl0KEF'
    'N0YXJ0RW1haWxDaGFuZ2USIy55b2RhdXRoLnYxLlN0YXJ0RW1haWxDaGFuZ2VSZXF1ZXN0GiQu'
    'eW9kYXV0aC52MS5TdGFydEVtYWlsQ2hhbmdlUmVzcG9uc2USZgoTRXhjaGFuZ2VMZWdhY3lUb2'
    'tlbhImLnlvZGF1dGgudjEuRXhjaGFuZ2VMZWdhY3lUb2tlblJlcXVlc3QaJy55b2RhdXRoLnYx'
    'LkV4Y2hhbmdlTGVnYWN5VG9rZW5SZXNwb25zZRJLCgpHZXRTZXNzaW9uEh0ueW9kYXV0aC52MS'
    '5HZXRTZXNzaW9uUmVxdWVzdBoeLnlvZGF1dGgudjEuR2V0U2Vzc2lvblJlc3BvbnNlElEKDExp'
    'c3RTZXNzaW9ucxIfLnlvZGF1dGgudjEuTGlzdFNlc3Npb25zUmVxdWVzdBogLnlvZGF1dGgudj'
    'EuTGlzdFNlc3Npb25zUmVzcG9uc2USVAoNUmV2b2tlU2Vzc2lvbhIgLnlvZGF1dGgudjEuUmV2'
    'b2tlU2Vzc2lvblJlcXVlc3QaIS55b2RhdXRoLnYxLlJldm9rZVNlc3Npb25SZXNwb25zZRJCCg'
    'dTaWduT3V0EhoueW9kYXV0aC52MS5TaWduT3V0UmVxdWVzdBobLnlvZGF1dGgudjEuU2lnbk91'
    'dFJlc3BvbnNlEmAKEVNpZ25PdXRFdmVyeXdoZXJlEiQueW9kYXV0aC52MS5TaWduT3V0RXZlcn'
    'l3aGVyZVJlcXVlc3QaJS55b2RhdXRoLnYxLlNpZ25PdXRFdmVyeXdoZXJlUmVzcG9uc2USWgoP'
    'R2V0T0F1dGhSZXF1ZXN0EiIueW9kYXV0aC52MS5HZXRPQXV0aFJlcXVlc3RSZXF1ZXN0GiMueW'
    '9kYXV0aC52MS5HZXRPQXV0aFJlcXVlc3RSZXNwb25zZRJjChJEZWNpZGVPQXV0aFJlcXVlc3QS'
    'JS55b2RhdXRoLnYxLkRlY2lkZU9BdXRoUmVxdWVzdFJlcXVlc3QaJi55b2RhdXRoLnYxLkRlY2'
    'lkZU9BdXRoUmVxdWVzdFJlc3BvbnNlEksKCkxpc3RHcmFudHMSHS55b2RhdXRoLnYxLkxpc3RH'
    'cmFudHNSZXF1ZXN0Gh4ueW9kYXV0aC52MS5MaXN0R3JhbnRzUmVzcG9uc2USTgoLUmV2b2tlR3'
    'JhbnQSHi55b2RhdXRoLnYxLlJldm9rZUdyYW50UmVxdWVzdBofLnlvZGF1dGgudjEuUmV2b2tl'
    'R3JhbnRSZXNwb25zZRJaCg9HZXRJRFRva2VuTm9uY2USIi55b2RhdXRoLnYxLkdldElEVG9rZW'
    '5Ob25jZVJlcXVlc3QaIy55b2RhdXRoLnYxLkdldElEVG9rZW5Ob25jZVJlc3BvbnNlEmAKEVNp'
    'Z25JbldpdGhJRFRva2VuEiQueW9kYXV0aC52MS5TaWduSW5XaXRoSURUb2tlblJlcXVlc3QaJS'
    '55b2RhdXRoLnYxLlNpZ25JbldpdGhJRFRva2VuUmVzcG9uc2USYwoSU3RhcnRQYXNzd29yZFJl'
    'c2V0EiUueW9kYXV0aC52MS5TdGFydFBhc3N3b3JkUmVzZXRSZXF1ZXN0GiYueW9kYXV0aC52MS'
    '5TdGFydFBhc3N3b3JkUmVzZXRSZXNwb25zZRJjChJTaWduSW5XaXRoUGFzc3dvcmQSJS55b2Rh'
    'dXRoLnYxLlNpZ25JbldpdGhQYXNzd29yZFJlcXVlc3QaJi55b2RhdXRoLnYxLlNpZ25JbldpdG'
    'hQYXNzd29yZFJlc3BvbnNlEk4KC1NldFBhc3N3b3JkEh4ueW9kYXV0aC52MS5TZXRQYXNzd29y'
    'ZFJlcXVlc3QaHy55b2RhdXRoLnYxLlNldFBhc3N3b3JkUmVzcG9uc2U=');

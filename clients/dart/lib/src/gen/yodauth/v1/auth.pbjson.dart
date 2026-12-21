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

@$core.Deprecated('Use linkPurposeDescriptor instead')
const LinkPurpose$json = {
  '1': 'LinkPurpose',
  '2': [
    {'1': 'LINK_PURPOSE_UNSPECIFIED', '2': 0},
    {'1': 'LINK_PURPOSE_SIGN_IN', '2': 1},
    {'1': 'LINK_PURPOSE_VERIFY_EMAIL', '2': 2},
    {'1': 'LINK_PURPOSE_CHANGE_EMAIL', '2': 3},
    {'1': 'LINK_PURPOSE_INVITE', '2': 4},
  ],
};

/// Descriptor for `LinkPurpose`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List linkPurposeDescriptor = $convert.base64Decode(
    'CgtMaW5rUHVycG9zZRIcChhMSU5LX1BVUlBPU0VfVU5TUEVDSUZJRUQQABIYChRMSU5LX1BVUl'
    'BPU0VfU0lHTl9JThABEh0KGUxJTktfUFVSUE9TRV9WRVJJRllfRU1BSUwQAhIdChlMSU5LX1BV'
    'UlBPU0VfQ0hBTkdFX0VNQUlMEAMSFwoTTElOS19QVVJQT1NFX0lOVklURRAE');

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
    {'1': 'user_agent', '3': 6, '4': 1, '5': 9, '10': 'userAgent'},
    {'1': 'current', '3': 7, '4': 1, '5': 8, '10': 'current'},
  ],
};

/// Descriptor for `Session`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDescriptor = $convert.base64Decode(
    'CgdTZXNzaW9uEg4KAmlkGAEgASgJUgJpZBIWCgZtZXRob2QYAiABKAlSBm1ldGhvZBI5Cgpjcm'
    'VhdGVkX2F0GAMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYXRlZEF0EkUK'
    'EGF1dGhlbnRpY2F0ZWRfYXQYBCABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUg9hdX'
    'RoZW50aWNhdGVkQXQSPAoMbGFzdF9zZWVuX2F0GAUgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRp'
    'bWVzdGFtcFIKbGFzdFNlZW5BdBIdCgp1c2VyX2FnZW50GAYgASgJUgl1c2VyQWdlbnQSGAoHY3'
    'VycmVudBgHIAEoCFIHY3VycmVudA==');

@$core.Deprecated('Use startEmailLinkRequestDescriptor instead')
const StartEmailLinkRequest$json = {
  '1': 'StartEmailLinkRequest',
  '2': [
    {'1': 'email', '3': 1, '4': 1, '5': 9, '10': 'email'},
    {
      '1': 'purpose',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.yodauth.v1.LinkPurpose',
      '10': 'purpose'
    },
    {'1': 'continue_path', '3': 3, '4': 1, '5': 9, '10': 'continuePath'},
  ],
};

/// Descriptor for `StartEmailLinkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEmailLinkRequestDescriptor = $convert.base64Decode(
    'ChVTdGFydEVtYWlsTGlua1JlcXVlc3QSFAoFZW1haWwYASABKAlSBWVtYWlsEjEKB3B1cnBvc2'
    'UYAiABKA4yFy55b2RhdXRoLnYxLkxpbmtQdXJwb3NlUgdwdXJwb3NlEiMKDWNvbnRpbnVlX3Bh'
    'dGgYAyABKAlSDGNvbnRpbnVlUGF0aA==');

@$core.Deprecated('Use startEmailLinkResponseDescriptor instead')
const StartEmailLinkResponse$json = {
  '1': 'StartEmailLinkResponse',
};

/// Descriptor for `StartEmailLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEmailLinkResponseDescriptor =
    $convert.base64Decode('ChZTdGFydEVtYWlsTGlua1Jlc3BvbnNl');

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
    {'1': 'continue_path', '3': 4, '4': 1, '5': 9, '10': 'continuePath'},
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

/// Descriptor for `RedeemEmailLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List redeemEmailLinkResponseDescriptor = $convert.base64Decode(
    'ChdSZWRlZW1FbWFpbExpbmtSZXNwb25zZRIxCgdwdXJwb3NlGAEgASgOMhcueW9kYXV0aC52MS'
    '5MaW5rUHVycG9zZVIHcHVycG9zZRItCgdzdWJqZWN0GAIgASgLMhMueW9kYXV0aC52MS5TdWJq'
    'ZWN0UgdzdWJqZWN0EhgKB2NyZWF0ZWQYAyABKAhSB2NyZWF0ZWQSIwoNY29udGludWVfcGF0aB'
    'gEIAEoCVIMY29udGludWVQYXRoEi0KB3Nlc3Npb24YBSABKAsyEy55b2RhdXRoLnYxLlNlc3Np'
    'b25SB3Nlc3Npb24SFAoFdG9rZW4YBiABKAlSBXRva2Vu');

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
  '2': [
    {'1': 'everywhere', '3': 1, '4': 1, '5': 8, '10': 'everywhere'},
  ],
};

/// Descriptor for `SignOutRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signOutRequestDescriptor = $convert.base64Decode(
    'Cg5TaWduT3V0UmVxdWVzdBIeCgpldmVyeXdoZXJlGAEgASgIUgpldmVyeXdoZXJl');

@$core.Deprecated('Use signOutResponseDescriptor instead')
const SignOutResponse$json = {
  '1': 'SignOutResponse',
};

/// Descriptor for `SignOutResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List signOutResponseDescriptor =
    $convert.base64Decode('Cg9TaWduT3V0UmVzcG9uc2U=');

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
  ],
};

/// Descriptor for `Failure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List failureDescriptor = $convert.base64Decode(
    'CgdGYWlsdXJlEjIKBnJlYXNvbhgBIAEoDjIaLnlvZGF1dGgudjEuRmFpbHVyZS5SZWFzb25SBn'
    'JlYXNvbhI6CgtyZXRyeV9hZnRlchgCIAEoCzIZLmdvb2dsZS5wcm90b2J1Zi5EdXJhdGlvblIK'
    'cmV0cnlBZnRlciKbAgoGUmVhc29uEhYKElJFQVNPTl9VTlNQRUNJRklFRBAAEhoKFlJFQVNPTl'
    '9VTkFVVEhFTlRJQ0FURUQQARIgChxSRUFTT05fQU1CSUdVT1VTX0NSRURFTlRJQUxTEAISFAoQ'
    'UkVBU09OX0xJTktfR09ORRADEhcKE1JFQVNPTl9OT1RfQURNSVRURUQQBBITCg9SRUFTT05fRE'
    'lTQUJMRUQQBRIXChNSRUFTT05fUkFURV9MSU1JVEVEEAYSGAoUUkVBU09OX0lOVkFMSURfRU1B'
    'SUwQBxIbChdSRUFTT05fSU5WQUxJRF9BUkdVTUVOVBAIEhEKDVJFQVNPTl9FWElTVFMQCRIUCh'
    'BSRUFTT05fTk9UX0ZPVU5EEAo=');

const $core.Map<$core.String, $core.dynamic> AuthServiceBase$json = {
  '1': 'AuthService',
  '2': [
    {
      '1': 'StartEmailLink',
      '2': '.yodauth.v1.StartEmailLinkRequest',
      '3': '.yodauth.v1.StartEmailLinkResponse'
    },
    {
      '1': 'RedeemEmailLink',
      '2': '.yodauth.v1.RedeemEmailLinkRequest',
      '3': '.yodauth.v1.RedeemEmailLinkResponse'
    },
    {
      '1': 'GetSession',
      '2': '.yodauth.v1.GetSessionRequest',
      '3': '.yodauth.v1.GetSessionResponse',
      '4': {'34': 1},
    },
    {
      '1': 'ListSessions',
      '2': '.yodauth.v1.ListSessionsRequest',
      '3': '.yodauth.v1.ListSessionsResponse',
      '4': {'34': 1},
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
  ],
};

@$core.Deprecated('Use authServiceDescriptor instead')
const $core.Map<$core.String, $core.Map<$core.String, $core.dynamic>>
    AuthServiceBase$messageJson = {
  '.yodauth.v1.StartEmailLinkRequest': StartEmailLinkRequest$json,
  '.yodauth.v1.StartEmailLinkResponse': StartEmailLinkResponse$json,
  '.yodauth.v1.RedeemEmailLinkRequest': RedeemEmailLinkRequest$json,
  '.yodauth.v1.RedeemEmailLinkResponse': RedeemEmailLinkResponse$json,
  '.yodauth.v1.Subject': Subject$json,
  '.yodauth.v1.Session': Session$json,
  '.google.protobuf.Timestamp': $0.Timestamp$json,
  '.yodauth.v1.GetSessionRequest': GetSessionRequest$json,
  '.yodauth.v1.GetSessionResponse': GetSessionResponse$json,
  '.yodauth.v1.ListSessionsRequest': ListSessionsRequest$json,
  '.yodauth.v1.ListSessionsResponse': ListSessionsResponse$json,
  '.yodauth.v1.RevokeSessionRequest': RevokeSessionRequest$json,
  '.yodauth.v1.RevokeSessionResponse': RevokeSessionResponse$json,
  '.yodauth.v1.SignOutRequest': SignOutRequest$json,
  '.yodauth.v1.SignOutResponse': SignOutResponse$json,
};

/// Descriptor for `AuthService`. Decode as a `google.protobuf.ServiceDescriptorProto`.
final $typed_data.Uint8List authServiceDescriptor = $convert.base64Decode(
    'CgtBdXRoU2VydmljZRJXCg5TdGFydEVtYWlsTGluaxIhLnlvZGF1dGgudjEuU3RhcnRFbWFpbE'
    'xpbmtSZXF1ZXN0GiIueW9kYXV0aC52MS5TdGFydEVtYWlsTGlua1Jlc3BvbnNlEloKD1JlZGVl'
    'bUVtYWlsTGluaxIiLnlvZGF1dGgudjEuUmVkZWVtRW1haWxMaW5rUmVxdWVzdBojLnlvZGF1dG'
    'gudjEuUmVkZWVtRW1haWxMaW5rUmVzcG9uc2USUAoKR2V0U2Vzc2lvbhIdLnlvZGF1dGgudjEu'
    'R2V0U2Vzc2lvblJlcXVlc3QaHi55b2RhdXRoLnYxLkdldFNlc3Npb25SZXNwb25zZSIDkAIBEl'
    'YKDExpc3RTZXNzaW9ucxIfLnlvZGF1dGgudjEuTGlzdFNlc3Npb25zUmVxdWVzdBogLnlvZGF1'
    'dGgudjEuTGlzdFNlc3Npb25zUmVzcG9uc2UiA5ACARJUCg1SZXZva2VTZXNzaW9uEiAueW9kYX'
    'V0aC52MS5SZXZva2VTZXNzaW9uUmVxdWVzdBohLnlvZGF1dGgudjEuUmV2b2tlU2Vzc2lvblJl'
    'c3BvbnNlEkIKB1NpZ25PdXQSGi55b2RhdXRoLnYxLlNpZ25PdXRSZXF1ZXN0GhsueW9kYXV0aC'
    '52MS5TaWduT3V0UmVzcG9uc2U=');

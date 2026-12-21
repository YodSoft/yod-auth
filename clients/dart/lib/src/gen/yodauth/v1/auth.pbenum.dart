// This is a generated file - do not edit.
//
// Generated from yodauth/v1/auth.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class IDTokenProvider extends $pb.ProtobufEnum {
  static const IDTokenProvider ID_TOKEN_PROVIDER_UNSPECIFIED =
      IDTokenProvider._(
          0, _omitEnumNames ? '' : 'ID_TOKEN_PROVIDER_UNSPECIFIED');
  static const IDTokenProvider ID_TOKEN_PROVIDER_GOOGLE =
      IDTokenProvider._(1, _omitEnumNames ? '' : 'ID_TOKEN_PROVIDER_GOOGLE');
  static const IDTokenProvider ID_TOKEN_PROVIDER_APPLE =
      IDTokenProvider._(2, _omitEnumNames ? '' : 'ID_TOKEN_PROVIDER_APPLE');

  static const $core.List<IDTokenProvider> values = <IDTokenProvider>[
    ID_TOKEN_PROVIDER_UNSPECIFIED,
    ID_TOKEN_PROVIDER_GOOGLE,
    ID_TOKEN_PROVIDER_APPLE,
  ];

  static final $core.List<IDTokenProvider?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static IDTokenProvider? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const IDTokenProvider._(super.value, super.name);
}

class LinkPurpose extends $pb.ProtobufEnum {
  static const LinkPurpose LINK_PURPOSE_UNSPECIFIED =
      LinkPurpose._(0, _omitEnumNames ? '' : 'LINK_PURPOSE_UNSPECIFIED');
  static const LinkPurpose LINK_PURPOSE_SIGN_IN =
      LinkPurpose._(1, _omitEnumNames ? '' : 'LINK_PURPOSE_SIGN_IN');
  static const LinkPurpose LINK_PURPOSE_CHANGE_EMAIL =
      LinkPurpose._(2, _omitEnumNames ? '' : 'LINK_PURPOSE_CHANGE_EMAIL');
  static const LinkPurpose LINK_PURPOSE_RESET_PASSWORD =
      LinkPurpose._(3, _omitEnumNames ? '' : 'LINK_PURPOSE_RESET_PASSWORD');

  static const $core.List<LinkPurpose> values = <LinkPurpose>[
    LINK_PURPOSE_UNSPECIFIED,
    LINK_PURPOSE_SIGN_IN,
    LINK_PURPOSE_CHANGE_EMAIL,
    LINK_PURPOSE_RESET_PASSWORD,
  ];

  static final $core.List<LinkPurpose?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static LinkPurpose? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LinkPurpose._(super.value, super.name);
}

class Failure_Reason extends $pb.ProtobufEnum {
  static const Failure_Reason REASON_UNSPECIFIED =
      Failure_Reason._(0, _omitEnumNames ? '' : 'REASON_UNSPECIFIED');
  static const Failure_Reason REASON_UNAUTHENTICATED =
      Failure_Reason._(1, _omitEnumNames ? '' : 'REASON_UNAUTHENTICATED');
  static const Failure_Reason REASON_AMBIGUOUS_CREDENTIALS =
      Failure_Reason._(2, _omitEnumNames ? '' : 'REASON_AMBIGUOUS_CREDENTIALS');

  /// The link or short code is unknown, used or expired. Ask for a new one.
  static const Failure_Reason REASON_LINK_GONE =
      Failure_Reason._(3, _omitEnumNames ? '' : 'REASON_LINK_GONE');
  static const Failure_Reason REASON_NOT_ADMITTED =
      Failure_Reason._(4, _omitEnumNames ? '' : 'REASON_NOT_ADMITTED');
  static const Failure_Reason REASON_DISABLED =
      Failure_Reason._(5, _omitEnumNames ? '' : 'REASON_DISABLED');
  static const Failure_Reason REASON_RATE_LIMITED =
      Failure_Reason._(6, _omitEnumNames ? '' : 'REASON_RATE_LIMITED');
  static const Failure_Reason REASON_INVALID_EMAIL =
      Failure_Reason._(7, _omitEnumNames ? '' : 'REASON_INVALID_EMAIL');
  static const Failure_Reason REASON_INVALID_ARGUMENT =
      Failure_Reason._(8, _omitEnumNames ? '' : 'REASON_INVALID_ARGUMENT');
  static const Failure_Reason REASON_EXISTS =
      Failure_Reason._(9, _omitEnumNames ? '' : 'REASON_EXISTS');
  static const Failure_Reason REASON_NOT_FOUND =
      Failure_Reason._(10, _omitEnumNames ? '' : 'REASON_NOT_FOUND');

  /// The action needs a recent sign-in. Sign in again, then retry.
  static const Failure_Reason REASON_STALE_SIGN_IN =
      Failure_Reason._(11, _omitEnumNames ? '' : 'REASON_STALE_SIGN_IN');

  /// An assistant's token may not call this.
  static const Failure_Reason REASON_ASSISTANT_REFUSED =
      Failure_Reason._(12, _omitEnumNames ? '' : 'REASON_ASSISTANT_REFUSED');
  static const Failure_Reason REASON_UNAVAILABLE =
      Failure_Reason._(13, _omitEnumNames ? '' : 'REASON_UNAVAILABLE');

  /// The assistant's request is unknown, decided, expired, or from another browser. The
  /// assistant must start over.
  static const Failure_Reason REASON_REQUEST_GONE =
      Failure_Reason._(14, _omitEnumNames ? '' : 'REASON_REQUEST_GONE');

  /// The provider does not vouch for the address of an existing account. Sign in by e-mail link,
  /// then call SignInWithIDToken again while signed in to link the provider.
  static const Failure_Reason REASON_EMAIL_PROOF_REQUIRED =
      Failure_Reason._(15, _omitEnumNames ? '' : 'REASON_EMAIL_PROOF_REQUIRED');

  /// The e-mail and password do not match. It does not say which is wrong.
  static const Failure_Reason REASON_INVALID_CREDENTIALS =
      Failure_Reason._(16, _omitEnumNames ? '' : 'REASON_INVALID_CREDENTIALS');

  /// A new password breaks the policy: fewer characters than the minimum, more than 256 bytes,
  /// or on the product's blocklist.
  static const Failure_Reason REASON_PASSWORD_TOO_SHORT =
      Failure_Reason._(17, _omitEnumNames ? '' : 'REASON_PASSWORD_TOO_SHORT');
  static const Failure_Reason REASON_PASSWORD_TOO_LONG =
      Failure_Reason._(18, _omitEnumNames ? '' : 'REASON_PASSWORD_TOO_LONG');
  static const Failure_Reason REASON_PASSWORD_BLOCKED =
      Failure_Reason._(19, _omitEnumNames ? '' : 'REASON_PASSWORD_BLOCKED');

  static const $core.List<Failure_Reason> values = <Failure_Reason>[
    REASON_UNSPECIFIED,
    REASON_UNAUTHENTICATED,
    REASON_AMBIGUOUS_CREDENTIALS,
    REASON_LINK_GONE,
    REASON_NOT_ADMITTED,
    REASON_DISABLED,
    REASON_RATE_LIMITED,
    REASON_INVALID_EMAIL,
    REASON_INVALID_ARGUMENT,
    REASON_EXISTS,
    REASON_NOT_FOUND,
    REASON_STALE_SIGN_IN,
    REASON_ASSISTANT_REFUSED,
    REASON_UNAVAILABLE,
    REASON_REQUEST_GONE,
    REASON_EMAIL_PROOF_REQUIRED,
    REASON_INVALID_CREDENTIALS,
    REASON_PASSWORD_TOO_SHORT,
    REASON_PASSWORD_TOO_LONG,
    REASON_PASSWORD_BLOCKED,
  ];

  static final $core.List<Failure_Reason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 19);
  static Failure_Reason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const Failure_Reason._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');

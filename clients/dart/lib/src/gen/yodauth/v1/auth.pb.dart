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
import 'package:protobuf/well_known_types/google/protobuf/duration.pb.dart'
    as $1;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $0;

import 'auth.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'auth.pbenum.dart';

class Subject extends $pb.GeneratedMessage {
  factory Subject({
    $core.String? id,
    $core.String? email,
    $core.bool? emailVerified,
  }) {
    final result = Subject._();
    if (id != null) result.id = id;
    if (email != null) result.email = email;
    if (emailVerified != null) result.emailVerified = emailVerified;
    return result;
  }

  Subject._();

  factory Subject.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Subject()..mergeFromBuffer(data, registry);
  factory Subject.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Subject()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Subject',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: Subject.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'email')
    ..aOB(3, _omitFieldNames ? '' : 'emailVerified')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Subject clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Subject copyWith(void Function(Subject) updates) =>
      super.copyWith((message) => updates(message as Subject)) as Subject;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Subject() / Subject.new instead')
  static Subject create() => Subject._();
  static $pb.GeneratedMessage $_createMessage() => Subject._();
  @$core.override
  Subject createEmptyInstance() => Subject._();
  @$core.pragma('dart2js:noInline')
  static Subject getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Subject>(Subject.$_createMessage);
  static Subject? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get email => $_getSZ(1);
  @$pb.TagNumber(2)
  set email($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEmail() => $_has(1);
  @$pb.TagNumber(2)
  void clearEmail() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get emailVerified => $_getBF(2);
  @$pb.TagNumber(3)
  set emailVerified($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEmailVerified() => $_has(2);
  @$pb.TagNumber(3)
  void clearEmailVerified() => $_clearField(3);
}

class Session extends $pb.GeneratedMessage {
  factory Session({
    $core.String? id,
    $core.String? method,
    $0.Timestamp? createdAt,
    $0.Timestamp? authenticatedAt,
    $0.Timestamp? lastSeenAt,
    $core.String? userAgent,
    $core.bool? current,
  }) {
    final result = Session._();
    if (id != null) result.id = id;
    if (method != null) result.method = method;
    if (createdAt != null) result.createdAt = createdAt;
    if (authenticatedAt != null) result.authenticatedAt = authenticatedAt;
    if (lastSeenAt != null) result.lastSeenAt = lastSeenAt;
    if (userAgent != null) result.userAgent = userAgent;
    if (current != null) result.current = current;
    return result;
  }

  Session._();

  factory Session.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Session()..mergeFromBuffer(data, registry);
  factory Session.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Session()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Session',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: Session.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'method')
    ..aOM<$0.Timestamp>(3, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOM<$0.Timestamp>(4, _omitFieldNames ? '' : 'authenticatedAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOM<$0.Timestamp>(5, _omitFieldNames ? '' : 'lastSeenAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'userAgent')
    ..aOB(7, _omitFieldNames ? '' : 'current')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Session clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Session copyWith(void Function(Session) updates) =>
      super.copyWith((message) => updates(message as Session)) as Session;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Session() / Session.new instead')
  static Session create() => Session._();
  static $pb.GeneratedMessage $_createMessage() => Session._();
  @$core.override
  Session createEmptyInstance() => Session._();
  @$core.pragma('dart2js:noInline')
  static Session getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Session>(Session.$_createMessage);
  static Session? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get method => $_getSZ(1);
  @$pb.TagNumber(2)
  set method($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMethod() => $_has(1);
  @$pb.TagNumber(2)
  void clearMethod() => $_clearField(2);

  @$pb.TagNumber(3)
  $0.Timestamp get createdAt => $_getN(2);
  @$pb.TagNumber(3)
  set createdAt($0.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasCreatedAt() => $_has(2);
  @$pb.TagNumber(3)
  void clearCreatedAt() => $_clearField(3);
  @$pb.TagNumber(3)
  $0.Timestamp ensureCreatedAt() => $_ensure(2);

  @$pb.TagNumber(4)
  $0.Timestamp get authenticatedAt => $_getN(3);
  @$pb.TagNumber(4)
  set authenticatedAt($0.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasAuthenticatedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearAuthenticatedAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $0.Timestamp ensureAuthenticatedAt() => $_ensure(3);

  @$pb.TagNumber(5)
  $0.Timestamp get lastSeenAt => $_getN(4);
  @$pb.TagNumber(5)
  set lastSeenAt($0.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasLastSeenAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearLastSeenAt() => $_clearField(5);
  @$pb.TagNumber(5)
  $0.Timestamp ensureLastSeenAt() => $_ensure(4);

  @$pb.TagNumber(6)
  $core.String get userAgent => $_getSZ(5);
  @$pb.TagNumber(6)
  set userAgent($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasUserAgent() => $_has(5);
  @$pb.TagNumber(6)
  void clearUserAgent() => $_clearField(6);

  /// True for the session that made the call.
  @$pb.TagNumber(7)
  $core.bool get current => $_getBF(6);
  @$pb.TagNumber(7)
  set current($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCurrent() => $_has(6);
  @$pb.TagNumber(7)
  void clearCurrent() => $_clearField(7);
}

class StartEmailLinkRequest extends $pb.GeneratedMessage {
  factory StartEmailLinkRequest({
    $core.String? email,
    LinkPurpose? purpose,
    $core.String? continuePath,
  }) {
    final result = StartEmailLinkRequest._();
    if (email != null) result.email = email;
    if (purpose != null) result.purpose = purpose;
    if (continuePath != null) result.continuePath = continuePath;
    return result;
  }

  StartEmailLinkRequest._();

  factory StartEmailLinkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailLinkRequest()..mergeFromBuffer(data, registry);
  factory StartEmailLinkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailLinkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartEmailLinkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: StartEmailLinkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'email')
    ..aE<LinkPurpose>(2, _omitFieldNames ? '' : 'purpose',
        enumValues: LinkPurpose.values)
    ..aOS(3, _omitFieldNames ? '' : 'continuePath')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailLinkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailLinkRequest copyWith(
          void Function(StartEmailLinkRequest) updates) =>
      super.copyWith((message) => updates(message as StartEmailLinkRequest))
          as StartEmailLinkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartEmailLinkRequest() / StartEmailLinkRequest.new instead')
  static StartEmailLinkRequest create() => StartEmailLinkRequest._();
  static $pb.GeneratedMessage $_createMessage() => StartEmailLinkRequest._();
  @$core.override
  StartEmailLinkRequest createEmptyInstance() => StartEmailLinkRequest._();
  @$core.pragma('dart2js:noInline')
  static StartEmailLinkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartEmailLinkRequest>(
          StartEmailLinkRequest.$_createMessage);
  static StartEmailLinkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get email => $_getSZ(0);
  @$pb.TagNumber(1)
  set email($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEmail() => $_has(0);
  @$pb.TagNumber(1)
  void clearEmail() => $_clearField(1);

  @$pb.TagNumber(2)
  LinkPurpose get purpose => $_getN(1);
  @$pb.TagNumber(2)
  set purpose(LinkPurpose value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPurpose() => $_has(1);
  @$pb.TagNumber(2)
  void clearPurpose() => $_clearField(2);

  /// A path on the app to continue to after redemption, e.g. "/settings". Optional.
  @$pb.TagNumber(3)
  $core.String get continuePath => $_getSZ(2);
  @$pb.TagNumber(3)
  set continuePath($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContinuePath() => $_has(2);
  @$pb.TagNumber(3)
  void clearContinuePath() => $_clearField(3);
}

class StartEmailLinkResponse extends $pb.GeneratedMessage {
  factory StartEmailLinkResponse() => StartEmailLinkResponse._();

  StartEmailLinkResponse._();

  factory StartEmailLinkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailLinkResponse()..mergeFromBuffer(data, registry);
  factory StartEmailLinkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailLinkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartEmailLinkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: StartEmailLinkResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailLinkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailLinkResponse copyWith(
          void Function(StartEmailLinkResponse) updates) =>
      super.copyWith((message) => updates(message as StartEmailLinkResponse))
          as StartEmailLinkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartEmailLinkResponse() / StartEmailLinkResponse.new instead')
  static StartEmailLinkResponse create() => StartEmailLinkResponse._();
  static $pb.GeneratedMessage $_createMessage() => StartEmailLinkResponse._();
  @$core.override
  StartEmailLinkResponse createEmptyInstance() => StartEmailLinkResponse._();
  @$core.pragma('dart2js:noInline')
  static StartEmailLinkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartEmailLinkResponse>(
          StartEmailLinkResponse.$_createMessage);
  static StartEmailLinkResponse? _defaultInstance;
}

class RedeemEmailLinkRequest extends $pb.GeneratedMessage {
  factory RedeemEmailLinkRequest({
    $core.String? code,
  }) {
    final result = RedeemEmailLinkRequest._();
    if (code != null) result.code = code;
    return result;
  }

  RedeemEmailLinkRequest._();

  factory RedeemEmailLinkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemEmailLinkRequest()..mergeFromBuffer(data, registry);
  factory RedeemEmailLinkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemEmailLinkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RedeemEmailLinkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RedeemEmailLinkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'code')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemEmailLinkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemEmailLinkRequest copyWith(
          void Function(RedeemEmailLinkRequest) updates) =>
      super.copyWith((message) => updates(message as RedeemEmailLinkRequest))
          as RedeemEmailLinkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RedeemEmailLinkRequest() / RedeemEmailLinkRequest.new instead')
  static RedeemEmailLinkRequest create() => RedeemEmailLinkRequest._();
  static $pb.GeneratedMessage $_createMessage() => RedeemEmailLinkRequest._();
  @$core.override
  RedeemEmailLinkRequest createEmptyInstance() => RedeemEmailLinkRequest._();
  @$core.pragma('dart2js:noInline')
  static RedeemEmailLinkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RedeemEmailLinkRequest>(
          RedeemEmailLinkRequest.$_createMessage);
  static RedeemEmailLinkRequest? _defaultInstance;

  /// The code from the link's fragment.
  @$pb.TagNumber(1)
  $core.String get code => $_getSZ(0);
  @$pb.TagNumber(1)
  set code($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCode() => $_has(0);
  @$pb.TagNumber(1)
  void clearCode() => $_clearField(1);
}

class RedeemEmailLinkResponse extends $pb.GeneratedMessage {
  factory RedeemEmailLinkResponse({
    LinkPurpose? purpose,
    Subject? subject,
    $core.bool? created,
    $core.String? continuePath,
    Session? session,
    $core.String? token,
  }) {
    final result = RedeemEmailLinkResponse._();
    if (purpose != null) result.purpose = purpose;
    if (subject != null) result.subject = subject;
    if (created != null) result.created = created;
    if (continuePath != null) result.continuePath = continuePath;
    if (session != null) result.session = session;
    if (token != null) result.token = token;
    return result;
  }

  RedeemEmailLinkResponse._();

  factory RedeemEmailLinkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemEmailLinkResponse()..mergeFromBuffer(data, registry);
  factory RedeemEmailLinkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemEmailLinkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RedeemEmailLinkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RedeemEmailLinkResponse.$_createMessage)
    ..aE<LinkPurpose>(1, _omitFieldNames ? '' : 'purpose',
        enumValues: LinkPurpose.values)
    ..aOM<Subject>(2, _omitFieldNames ? '' : 'subject',
        subBuilder: Subject.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'created')
    ..aOS(4, _omitFieldNames ? '' : 'continuePath')
    ..aOM<Session>(5, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'token')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemEmailLinkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemEmailLinkResponse copyWith(
          void Function(RedeemEmailLinkResponse) updates) =>
      super.copyWith((message) => updates(message as RedeemEmailLinkResponse))
          as RedeemEmailLinkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RedeemEmailLinkResponse() / RedeemEmailLinkResponse.new instead')
  static RedeemEmailLinkResponse create() => RedeemEmailLinkResponse._();
  static $pb.GeneratedMessage $_createMessage() => RedeemEmailLinkResponse._();
  @$core.override
  RedeemEmailLinkResponse createEmptyInstance() => RedeemEmailLinkResponse._();
  @$core.pragma('dart2js:noInline')
  static RedeemEmailLinkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RedeemEmailLinkResponse>(
          RedeemEmailLinkResponse.$_createMessage);
  static RedeemEmailLinkResponse? _defaultInstance;

  @$pb.TagNumber(1)
  LinkPurpose get purpose => $_getN(0);
  @$pb.TagNumber(1)
  set purpose(LinkPurpose value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPurpose() => $_has(0);
  @$pb.TagNumber(1)
  void clearPurpose() => $_clearField(1);

  @$pb.TagNumber(2)
  Subject get subject => $_getN(1);
  @$pb.TagNumber(2)
  set subject(Subject value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSubject() => $_has(1);
  @$pb.TagNumber(2)
  void clearSubject() => $_clearField(2);
  @$pb.TagNumber(2)
  Subject ensureSubject() => $_ensure(1);

  /// The subject was created by this redemption.
  @$pb.TagNumber(3)
  $core.bool get created => $_getBF(2);
  @$pb.TagNumber(3)
  set created($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCreated() => $_has(2);
  @$pb.TagNumber(3)
  void clearCreated() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get continuePath => $_getSZ(3);
  @$pb.TagNumber(4)
  set continuePath($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasContinuePath() => $_has(3);
  @$pb.TagNumber(4)
  void clearContinuePath() => $_clearField(4);

  /// Set when a session was started.
  @$pb.TagNumber(5)
  Session get session => $_getN(4);
  @$pb.TagNumber(5)
  set session(Session value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasSession() => $_has(4);
  @$pb.TagNumber(5)
  void clearSession() => $_clearField(5);
  @$pb.TagNumber(5)
  Session ensureSession() => $_ensure(4);

  /// The session token, for non-browser callers only. Browsers get a cookie instead and this is
  /// empty, so the token never reaches JavaScript.
  @$pb.TagNumber(6)
  $core.String get token => $_getSZ(5);
  @$pb.TagNumber(6)
  set token($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasToken() => $_has(5);
  @$pb.TagNumber(6)
  void clearToken() => $_clearField(6);
}

class GetSessionRequest extends $pb.GeneratedMessage {
  factory GetSessionRequest() => GetSessionRequest._();

  GetSessionRequest._();

  factory GetSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionRequest()..mergeFromBuffer(data, registry);
  factory GetSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: GetSessionRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionRequest copyWith(void Function(GetSessionRequest) updates) =>
      super.copyWith((message) => updates(message as GetSessionRequest))
          as GetSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetSessionRequest() / GetSessionRequest.new instead')
  static GetSessionRequest create() => GetSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetSessionRequest._();
  @$core.override
  GetSessionRequest createEmptyInstance() => GetSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSessionRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetSessionRequest>(
          GetSessionRequest.$_createMessage);
  static GetSessionRequest? _defaultInstance;
}

class GetSessionResponse extends $pb.GeneratedMessage {
  factory GetSessionResponse({
    Subject? subject,
    Session? session,
  }) {
    final result = GetSessionResponse._();
    if (subject != null) result.subject = subject;
    if (session != null) result.session = session;
    return result;
  }

  GetSessionResponse._();

  factory GetSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionResponse()..mergeFromBuffer(data, registry);
  factory GetSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: GetSessionResponse.$_createMessage)
    ..aOM<Subject>(1, _omitFieldNames ? '' : 'subject',
        subBuilder: Subject.$_createMessage)
    ..aOM<Session>(2, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionResponse copyWith(void Function(GetSessionResponse) updates) =>
      super.copyWith((message) => updates(message as GetSessionResponse))
          as GetSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetSessionResponse() / GetSessionResponse.new instead')
  static GetSessionResponse create() => GetSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetSessionResponse._();
  @$core.override
  GetSessionResponse createEmptyInstance() => GetSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static GetSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionResponse>(
          GetSessionResponse.$_createMessage);
  static GetSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Subject get subject => $_getN(0);
  @$pb.TagNumber(1)
  set subject(Subject value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSubject() => $_has(0);
  @$pb.TagNumber(1)
  void clearSubject() => $_clearField(1);
  @$pb.TagNumber(1)
  Subject ensureSubject() => $_ensure(0);

  @$pb.TagNumber(2)
  Session get session => $_getN(1);
  @$pb.TagNumber(2)
  set session(Session value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSession() => $_has(1);
  @$pb.TagNumber(2)
  void clearSession() => $_clearField(2);
  @$pb.TagNumber(2)
  Session ensureSession() => $_ensure(1);
}

class ListSessionsRequest extends $pb.GeneratedMessage {
  factory ListSessionsRequest() => ListSessionsRequest._();

  ListSessionsRequest._();

  factory ListSessionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsRequest()..mergeFromBuffer(data, registry);
  factory ListSessionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: ListSessionsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsRequest copyWith(void Function(ListSessionsRequest) updates) =>
      super.copyWith((message) => updates(message as ListSessionsRequest))
          as ListSessionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListSessionsRequest() / ListSessionsRequest.new instead')
  static ListSessionsRequest create() => ListSessionsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListSessionsRequest._();
  @$core.override
  ListSessionsRequest createEmptyInstance() => ListSessionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSessionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionsRequest>(
          ListSessionsRequest.$_createMessage);
  static ListSessionsRequest? _defaultInstance;
}

class ListSessionsResponse extends $pb.GeneratedMessage {
  factory ListSessionsResponse({
    $core.Iterable<Session>? sessions,
  }) {
    final result = ListSessionsResponse._();
    if (sessions != null) result.sessions.addAll(sessions);
    return result;
  }

  ListSessionsResponse._();

  factory ListSessionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsResponse()..mergeFromBuffer(data, registry);
  factory ListSessionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: ListSessionsResponse.$_createMessage)
    ..pPM<Session>(1, _omitFieldNames ? '' : 'sessions',
        subBuilder: Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsResponse copyWith(void Function(ListSessionsResponse) updates) =>
      super.copyWith((message) => updates(message as ListSessionsResponse))
          as ListSessionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionsResponse() / ListSessionsResponse.new instead')
  static ListSessionsResponse create() => ListSessionsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListSessionsResponse._();
  @$core.override
  ListSessionsResponse createEmptyInstance() => ListSessionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSessionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionsResponse>(
          ListSessionsResponse.$_createMessage);
  static ListSessionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Session> get sessions => $_getList(0);
}

class RevokeSessionRequest extends $pb.GeneratedMessage {
  factory RevokeSessionRequest({
    $core.String? sessionId,
  }) {
    final result = RevokeSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  RevokeSessionRequest._();

  factory RevokeSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeSessionRequest()..mergeFromBuffer(data, registry);
  factory RevokeSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RevokeSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSessionRequest copyWith(void Function(RevokeSessionRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeSessionRequest))
          as RevokeSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeSessionRequest() / RevokeSessionRequest.new instead')
  static RevokeSessionRequest create() => RevokeSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => RevokeSessionRequest._();
  @$core.override
  RevokeSessionRequest createEmptyInstance() => RevokeSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeSessionRequest>(
          RevokeSessionRequest.$_createMessage);
  static RevokeSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class RevokeSessionResponse extends $pb.GeneratedMessage {
  factory RevokeSessionResponse() => RevokeSessionResponse._();

  RevokeSessionResponse._();

  factory RevokeSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeSessionResponse()..mergeFromBuffer(data, registry);
  factory RevokeSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RevokeSessionResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSessionResponse copyWith(
          void Function(RevokeSessionResponse) updates) =>
      super.copyWith((message) => updates(message as RevokeSessionResponse))
          as RevokeSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeSessionResponse() / RevokeSessionResponse.new instead')
  static RevokeSessionResponse create() => RevokeSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => RevokeSessionResponse._();
  @$core.override
  RevokeSessionResponse createEmptyInstance() => RevokeSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static RevokeSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeSessionResponse>(
          RevokeSessionResponse.$_createMessage);
  static RevokeSessionResponse? _defaultInstance;
}

class SignOutRequest extends $pb.GeneratedMessage {
  factory SignOutRequest({
    $core.bool? everywhere,
  }) {
    final result = SignOutRequest._();
    if (everywhere != null) result.everywhere = everywhere;
    return result;
  }

  SignOutRequest._();

  factory SignOutRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutRequest()..mergeFromBuffer(data, registry);
  factory SignOutRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignOutRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignOutRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'everywhere')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutRequest copyWith(void Function(SignOutRequest) updates) =>
      super.copyWith((message) => updates(message as SignOutRequest))
          as SignOutRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SignOutRequest() / SignOutRequest.new instead')
  static SignOutRequest create() => SignOutRequest._();
  static $pb.GeneratedMessage $_createMessage() => SignOutRequest._();
  @$core.override
  SignOutRequest createEmptyInstance() => SignOutRequest._();
  @$core.pragma('dart2js:noInline')
  static SignOutRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SignOutRequest>(
          SignOutRequest.$_createMessage);
  static SignOutRequest? _defaultInstance;

  /// End every session of the subject, this one included.
  @$pb.TagNumber(1)
  $core.bool get everywhere => $_getBF(0);
  @$pb.TagNumber(1)
  set everywhere($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEverywhere() => $_has(0);
  @$pb.TagNumber(1)
  void clearEverywhere() => $_clearField(1);
}

class SignOutResponse extends $pb.GeneratedMessage {
  factory SignOutResponse() => SignOutResponse._();

  SignOutResponse._();

  factory SignOutResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutResponse()..mergeFromBuffer(data, registry);
  factory SignOutResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignOutResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignOutResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutResponse copyWith(void Function(SignOutResponse) updates) =>
      super.copyWith((message) => updates(message as SignOutResponse))
          as SignOutResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SignOutResponse() / SignOutResponse.new instead')
  static SignOutResponse create() => SignOutResponse._();
  static $pb.GeneratedMessage $_createMessage() => SignOutResponse._();
  @$core.override
  SignOutResponse createEmptyInstance() => SignOutResponse._();
  @$core.pragma('dart2js:noInline')
  static SignOutResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SignOutResponse>(
          SignOutResponse.$_createMessage);
  static SignOutResponse? _defaultInstance;
}

/// Failure is the error detail of every failed call.
class Failure extends $pb.GeneratedMessage {
  factory Failure({
    Failure_Reason? reason,
    $1.Duration? retryAfter,
  }) {
    final result = Failure._();
    if (reason != null) result.reason = reason;
    if (retryAfter != null) result.retryAfter = retryAfter;
    return result;
  }

  Failure._();

  factory Failure.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Failure()..mergeFromBuffer(data, registry);
  factory Failure.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Failure()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Failure',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: Failure.$_createMessage)
    ..aE<Failure_Reason>(1, _omitFieldNames ? '' : 'reason',
        enumValues: Failure_Reason.values)
    ..aOM<$1.Duration>(2, _omitFieldNames ? '' : 'retryAfter',
        subBuilder: $1.Duration.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Failure clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Failure copyWith(void Function(Failure) updates) =>
      super.copyWith((message) => updates(message as Failure)) as Failure;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Failure() / Failure.new instead')
  static Failure create() => Failure._();
  static $pb.GeneratedMessage $_createMessage() => Failure._();
  @$core.override
  Failure createEmptyInstance() => Failure._();
  @$core.pragma('dart2js:noInline')
  static Failure getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Failure>(Failure.$_createMessage);
  static Failure? _defaultInstance;

  @$pb.TagNumber(1)
  Failure_Reason get reason => $_getN(0);
  @$pb.TagNumber(1)
  set reason(Failure_Reason value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReason() => $_has(0);
  @$pb.TagNumber(1)
  void clearReason() => $_clearField(1);

  /// Set with REASON_RATE_LIMITED.
  @$pb.TagNumber(2)
  $1.Duration get retryAfter => $_getN(1);
  @$pb.TagNumber(2)
  set retryAfter($1.Duration value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasRetryAfter() => $_has(1);
  @$pb.TagNumber(2)
  void clearRetryAfter() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.Duration ensureRetryAfter() => $_ensure(1);
}

/// AuthService is what first-party clients call to sign in and manage their sessions.
///
/// Browsers authenticate with an HttpOnly cookie the server sets; native clients send
/// "Authorization: Bearer <token>". A request carrying both is refused.
///
/// Every failure carries a Failure detail; clients branch on Failure.reason, never on a message.
class AuthServiceApi {
  final $pb.RpcClient _client;

  AuthServiceApi(this._client);

  /// StartEmailLink e-mails a one-time link. For SIGN_IN it answers the same whether or not the
  /// address is known or admitted. VERIFY_EMAIL and CHANGE_EMAIL need a signed-in caller.
  $async.Future<StartEmailLinkResponse> startEmailLink(
          $pb.ClientContext? ctx, StartEmailLinkRequest request) =>
      _client.invoke<StartEmailLinkResponse>(ctx, 'AuthService',
          'StartEmailLink', request, StartEmailLinkResponse());

  /// RedeemEmailLink consumes the code from a link. For SIGN_IN it starts a session: a browser
  /// caller gets a cookie, any other caller gets the token in the response.
  $async.Future<RedeemEmailLinkResponse> redeemEmailLink(
          $pb.ClientContext? ctx, RedeemEmailLinkRequest request) =>
      _client.invoke<RedeemEmailLinkResponse>(ctx, 'AuthService',
          'RedeemEmailLink', request, RedeemEmailLinkResponse());

  /// GetSession returns the caller's subject and session.
  $async.Future<GetSessionResponse> getSession(
          $pb.ClientContext? ctx, GetSessionRequest request) =>
      _client.invoke<GetSessionResponse>(
          ctx, 'AuthService', 'GetSession', request, GetSessionResponse());

  /// ListSessions returns the caller's live sessions, most recently used first.
  $async.Future<ListSessionsResponse> listSessions(
          $pb.ClientContext? ctx, ListSessionsRequest request) =>
      _client.invoke<ListSessionsResponse>(
          ctx, 'AuthService', 'ListSessions', request, ListSessionsResponse());

  /// RevokeSession ends one of the caller's sessions.
  $async.Future<RevokeSessionResponse> revokeSession(
          $pb.ClientContext? ctx, RevokeSessionRequest request) =>
      _client.invoke<RevokeSessionResponse>(ctx, 'AuthService', 'RevokeSession',
          request, RevokeSessionResponse());

  /// SignOut ends the caller's session, or all of them.
  $async.Future<SignOutResponse> signOut(
          $pb.ClientContext? ctx, SignOutRequest request) =>
      _client.invoke<SignOutResponse>(
          ctx, 'AuthService', 'SignOut', request, SignOutResponse());
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

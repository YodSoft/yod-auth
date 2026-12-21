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
    $0.Timestamp? expiresAt,
    $core.String? userAgent,
    $core.bool? current,
  }) {
    final result = Session._();
    if (id != null) result.id = id;
    if (method != null) result.method = method;
    if (createdAt != null) result.createdAt = createdAt;
    if (authenticatedAt != null) result.authenticatedAt = authenticatedAt;
    if (lastSeenAt != null) result.lastSeenAt = lastSeenAt;
    if (expiresAt != null) result.expiresAt = expiresAt;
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
    ..aOM<$0.Timestamp>(6, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOS(7, _omitFieldNames ? '' : 'userAgent')
    ..aOB(8, _omitFieldNames ? '' : 'current')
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
  $0.Timestamp get expiresAt => $_getN(5);
  @$pb.TagNumber(6)
  set expiresAt($0.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasExpiresAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpiresAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $0.Timestamp ensureExpiresAt() => $_ensure(5);

  @$pb.TagNumber(7)
  $core.String get userAgent => $_getSZ(6);
  @$pb.TagNumber(7)
  set userAgent($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasUserAgent() => $_has(6);
  @$pb.TagNumber(7)
  void clearUserAgent() => $_clearField(7);

  /// True for the session that made the call.
  @$pb.TagNumber(8)
  $core.bool get current => $_getBF(7);
  @$pb.TagNumber(8)
  set current($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCurrent() => $_has(7);
  @$pb.TagNumber(8)
  void clearCurrent() => $_clearField(8);
}

/// Redemption is the outcome of spending a link or a short code.
class Redemption extends $pb.GeneratedMessage {
  factory Redemption({
    LinkPurpose? purpose,
    Subject? subject,
    $core.bool? created,
    $core.String? route,
    Session? session,
    $core.String? token,
  }) {
    final result = Redemption._();
    if (purpose != null) result.purpose = purpose;
    if (subject != null) result.subject = subject;
    if (created != null) result.created = created;
    if (route != null) result.route = route;
    if (session != null) result.session = session;
    if (token != null) result.token = token;
    return result;
  }

  Redemption._();

  factory Redemption.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Redemption()..mergeFromBuffer(data, registry);
  factory Redemption.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Redemption()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Redemption',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: Redemption.$_createMessage)
    ..aE<LinkPurpose>(1, _omitFieldNames ? '' : 'purpose',
        enumValues: LinkPurpose.values)
    ..aOM<Subject>(2, _omitFieldNames ? '' : 'subject',
        subBuilder: Subject.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'created')
    ..aOS(4, _omitFieldNames ? '' : 'route')
    ..aOM<Session>(5, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'token')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Redemption clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Redemption copyWith(void Function(Redemption) updates) =>
      super.copyWith((message) => updates(message as Redemption)) as Redemption;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Redemption() / Redemption.new instead')
  static Redemption create() => Redemption._();
  static $pb.GeneratedMessage $_createMessage() => Redemption._();
  @$core.override
  Redemption createEmptyInstance() => Redemption._();
  @$core.pragma('dart2js:noInline')
  static Redemption getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Redemption>(Redemption.$_createMessage);
  static Redemption? _defaultInstance;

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

  /// The route name the app should show next, from the product's allow-list.
  @$pb.TagNumber(4)
  $core.String get route => $_getSZ(3);
  @$pb.TagNumber(4)
  set route($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRoute() => $_has(3);
  @$pb.TagNumber(4)
  void clearRoute() => $_clearField(4);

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

class StartEmailLinkRequest extends $pb.GeneratedMessage {
  factory StartEmailLinkRequest({
    $core.String? email,
    $core.String? route,
  }) {
    final result = StartEmailLinkRequest._();
    if (email != null) result.email = email;
    if (route != null) result.route = route;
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
    ..aOS(2, _omitFieldNames ? '' : 'route')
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

  /// A route name from the product's allow-list; empty for the default.
  @$pb.TagNumber(2)
  $core.String get route => $_getSZ(1);
  @$pb.TagNumber(2)
  set route($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRoute() => $_has(1);
  @$pb.TagNumber(2)
  void clearRoute() => $_clearField(2);
}

class StartEmailLinkResponse extends $pb.GeneratedMessage {
  factory StartEmailLinkResponse({
    $core.String? flowId,
  }) {
    final result = StartEmailLinkResponse._();
    if (flowId != null) result.flowId = flowId;
    return result;
  }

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
    ..aOS(1, _omitFieldNames ? '' : 'flowId')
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

  /// Identifies this request; RedeemShortCode needs it.
  @$pb.TagNumber(1)
  $core.String get flowId => $_getSZ(0);
  @$pb.TagNumber(1)
  set flowId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFlowId() => $_has(0);
  @$pb.TagNumber(1)
  void clearFlowId() => $_clearField(1);
}

class DescribeEmailLinkRequest extends $pb.GeneratedMessage {
  factory DescribeEmailLinkRequest({
    $core.String? code,
  }) {
    final result = DescribeEmailLinkRequest._();
    if (code != null) result.code = code;
    return result;
  }

  DescribeEmailLinkRequest._();

  factory DescribeEmailLinkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DescribeEmailLinkRequest()..mergeFromBuffer(data, registry);
  factory DescribeEmailLinkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DescribeEmailLinkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DescribeEmailLinkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: DescribeEmailLinkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'code')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DescribeEmailLinkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DescribeEmailLinkRequest copyWith(
          void Function(DescribeEmailLinkRequest) updates) =>
      super.copyWith((message) => updates(message as DescribeEmailLinkRequest))
          as DescribeEmailLinkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DescribeEmailLinkRequest() / DescribeEmailLinkRequest.new instead')
  static DescribeEmailLinkRequest create() => DescribeEmailLinkRequest._();
  static $pb.GeneratedMessage $_createMessage() => DescribeEmailLinkRequest._();
  @$core.override
  DescribeEmailLinkRequest createEmptyInstance() =>
      DescribeEmailLinkRequest._();
  @$core.pragma('dart2js:noInline')
  static DescribeEmailLinkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DescribeEmailLinkRequest>(
          DescribeEmailLinkRequest.$_createMessage);
  static DescribeEmailLinkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get code => $_getSZ(0);
  @$pb.TagNumber(1)
  set code($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCode() => $_has(0);
  @$pb.TagNumber(1)
  void clearCode() => $_clearField(1);
}

class DescribeEmailLinkResponse extends $pb.GeneratedMessage {
  factory DescribeEmailLinkResponse({
    LinkPurpose? purpose,
    $core.String? emailMasked,
    $core.String? route,
  }) {
    final result = DescribeEmailLinkResponse._();
    if (purpose != null) result.purpose = purpose;
    if (emailMasked != null) result.emailMasked = emailMasked;
    if (route != null) result.route = route;
    return result;
  }

  DescribeEmailLinkResponse._();

  factory DescribeEmailLinkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DescribeEmailLinkResponse()..mergeFromBuffer(data, registry);
  factory DescribeEmailLinkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DescribeEmailLinkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DescribeEmailLinkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: DescribeEmailLinkResponse.$_createMessage)
    ..aE<LinkPurpose>(1, _omitFieldNames ? '' : 'purpose',
        enumValues: LinkPurpose.values)
    ..aOS(2, _omitFieldNames ? '' : 'emailMasked')
    ..aOS(3, _omitFieldNames ? '' : 'route')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DescribeEmailLinkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DescribeEmailLinkResponse copyWith(
          void Function(DescribeEmailLinkResponse) updates) =>
      super.copyWith((message) => updates(message as DescribeEmailLinkResponse))
          as DescribeEmailLinkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DescribeEmailLinkResponse() / DescribeEmailLinkResponse.new instead')
  static DescribeEmailLinkResponse create() => DescribeEmailLinkResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DescribeEmailLinkResponse._();
  @$core.override
  DescribeEmailLinkResponse createEmptyInstance() =>
      DescribeEmailLinkResponse._();
  @$core.pragma('dart2js:noInline')
  static DescribeEmailLinkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DescribeEmailLinkResponse>(
          DescribeEmailLinkResponse.$_createMessage);
  static DescribeEmailLinkResponse? _defaultInstance;

  @$pb.TagNumber(1)
  LinkPurpose get purpose => $_getN(0);
  @$pb.TagNumber(1)
  set purpose(LinkPurpose value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPurpose() => $_has(0);
  @$pb.TagNumber(1)
  void clearPurpose() => $_clearField(1);

  /// e.g. "a**@example.com".
  @$pb.TagNumber(2)
  $core.String get emailMasked => $_getSZ(1);
  @$pb.TagNumber(2)
  set emailMasked($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEmailMasked() => $_has(1);
  @$pb.TagNumber(2)
  void clearEmailMasked() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get route => $_getSZ(2);
  @$pb.TagNumber(3)
  set route($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRoute() => $_has(2);
  @$pb.TagNumber(3)
  void clearRoute() => $_clearField(3);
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
    Redemption? redemption,
  }) {
    final result = RedeemEmailLinkResponse._();
    if (redemption != null) result.redemption = redemption;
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
    ..aOM<Redemption>(1, _omitFieldNames ? '' : 'redemption',
        subBuilder: Redemption.$_createMessage)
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
  Redemption get redemption => $_getN(0);
  @$pb.TagNumber(1)
  set redemption(Redemption value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRedemption() => $_has(0);
  @$pb.TagNumber(1)
  void clearRedemption() => $_clearField(1);
  @$pb.TagNumber(1)
  Redemption ensureRedemption() => $_ensure(0);
}

class RedeemShortCodeRequest extends $pb.GeneratedMessage {
  factory RedeemShortCodeRequest({
    $core.String? flowId,
    $core.String? shortCode,
  }) {
    final result = RedeemShortCodeRequest._();
    if (flowId != null) result.flowId = flowId;
    if (shortCode != null) result.shortCode = shortCode;
    return result;
  }

  RedeemShortCodeRequest._();

  factory RedeemShortCodeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemShortCodeRequest()..mergeFromBuffer(data, registry);
  factory RedeemShortCodeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemShortCodeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RedeemShortCodeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RedeemShortCodeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'flowId')
    ..aOS(2, _omitFieldNames ? '' : 'shortCode')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemShortCodeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemShortCodeRequest copyWith(
          void Function(RedeemShortCodeRequest) updates) =>
      super.copyWith((message) => updates(message as RedeemShortCodeRequest))
          as RedeemShortCodeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RedeemShortCodeRequest() / RedeemShortCodeRequest.new instead')
  static RedeemShortCodeRequest create() => RedeemShortCodeRequest._();
  static $pb.GeneratedMessage $_createMessage() => RedeemShortCodeRequest._();
  @$core.override
  RedeemShortCodeRequest createEmptyInstance() => RedeemShortCodeRequest._();
  @$core.pragma('dart2js:noInline')
  static RedeemShortCodeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RedeemShortCodeRequest>(
          RedeemShortCodeRequest.$_createMessage);
  static RedeemShortCodeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get flowId => $_getSZ(0);
  @$pb.TagNumber(1)
  set flowId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFlowId() => $_has(0);
  @$pb.TagNumber(1)
  void clearFlowId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get shortCode => $_getSZ(1);
  @$pb.TagNumber(2)
  set shortCode($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasShortCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearShortCode() => $_clearField(2);
}

class RedeemShortCodeResponse extends $pb.GeneratedMessage {
  factory RedeemShortCodeResponse({
    Redemption? redemption,
  }) {
    final result = RedeemShortCodeResponse._();
    if (redemption != null) result.redemption = redemption;
    return result;
  }

  RedeemShortCodeResponse._();

  factory RedeemShortCodeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemShortCodeResponse()..mergeFromBuffer(data, registry);
  factory RedeemShortCodeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RedeemShortCodeResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RedeemShortCodeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RedeemShortCodeResponse.$_createMessage)
    ..aOM<Redemption>(1, _omitFieldNames ? '' : 'redemption',
        subBuilder: Redemption.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemShortCodeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RedeemShortCodeResponse copyWith(
          void Function(RedeemShortCodeResponse) updates) =>
      super.copyWith((message) => updates(message as RedeemShortCodeResponse))
          as RedeemShortCodeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RedeemShortCodeResponse() / RedeemShortCodeResponse.new instead')
  static RedeemShortCodeResponse create() => RedeemShortCodeResponse._();
  static $pb.GeneratedMessage $_createMessage() => RedeemShortCodeResponse._();
  @$core.override
  RedeemShortCodeResponse createEmptyInstance() => RedeemShortCodeResponse._();
  @$core.pragma('dart2js:noInline')
  static RedeemShortCodeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RedeemShortCodeResponse>(
          RedeemShortCodeResponse.$_createMessage);
  static RedeemShortCodeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Redemption get redemption => $_getN(0);
  @$pb.TagNumber(1)
  set redemption(Redemption value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRedemption() => $_has(0);
  @$pb.TagNumber(1)
  void clearRedemption() => $_clearField(1);
  @$pb.TagNumber(1)
  Redemption ensureRedemption() => $_ensure(0);
}

class StartEmailChangeRequest extends $pb.GeneratedMessage {
  factory StartEmailChangeRequest({
    $core.String? newEmail,
    $core.String? route,
  }) {
    final result = StartEmailChangeRequest._();
    if (newEmail != null) result.newEmail = newEmail;
    if (route != null) result.route = route;
    return result;
  }

  StartEmailChangeRequest._();

  factory StartEmailChangeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailChangeRequest()..mergeFromBuffer(data, registry);
  factory StartEmailChangeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailChangeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartEmailChangeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: StartEmailChangeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'newEmail')
    ..aOS(2, _omitFieldNames ? '' : 'route')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailChangeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailChangeRequest copyWith(
          void Function(StartEmailChangeRequest) updates) =>
      super.copyWith((message) => updates(message as StartEmailChangeRequest))
          as StartEmailChangeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartEmailChangeRequest() / StartEmailChangeRequest.new instead')
  static StartEmailChangeRequest create() => StartEmailChangeRequest._();
  static $pb.GeneratedMessage $_createMessage() => StartEmailChangeRequest._();
  @$core.override
  StartEmailChangeRequest createEmptyInstance() => StartEmailChangeRequest._();
  @$core.pragma('dart2js:noInline')
  static StartEmailChangeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartEmailChangeRequest>(
          StartEmailChangeRequest.$_createMessage);
  static StartEmailChangeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get newEmail => $_getSZ(0);
  @$pb.TagNumber(1)
  set newEmail($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNewEmail() => $_has(0);
  @$pb.TagNumber(1)
  void clearNewEmail() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get route => $_getSZ(1);
  @$pb.TagNumber(2)
  set route($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRoute() => $_has(1);
  @$pb.TagNumber(2)
  void clearRoute() => $_clearField(2);
}

class StartEmailChangeResponse extends $pb.GeneratedMessage {
  factory StartEmailChangeResponse({
    $core.String? flowId,
  }) {
    final result = StartEmailChangeResponse._();
    if (flowId != null) result.flowId = flowId;
    return result;
  }

  StartEmailChangeResponse._();

  factory StartEmailChangeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailChangeResponse()..mergeFromBuffer(data, registry);
  factory StartEmailChangeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEmailChangeResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartEmailChangeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: StartEmailChangeResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'flowId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailChangeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEmailChangeResponse copyWith(
          void Function(StartEmailChangeResponse) updates) =>
      super.copyWith((message) => updates(message as StartEmailChangeResponse))
          as StartEmailChangeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartEmailChangeResponse() / StartEmailChangeResponse.new instead')
  static StartEmailChangeResponse create() => StartEmailChangeResponse._();
  static $pb.GeneratedMessage $_createMessage() => StartEmailChangeResponse._();
  @$core.override
  StartEmailChangeResponse createEmptyInstance() =>
      StartEmailChangeResponse._();
  @$core.pragma('dart2js:noInline')
  static StartEmailChangeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartEmailChangeResponse>(
          StartEmailChangeResponse.$_createMessage);
  static StartEmailChangeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get flowId => $_getSZ(0);
  @$pb.TagNumber(1)
  set flowId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFlowId() => $_has(0);
  @$pb.TagNumber(1)
  void clearFlowId() => $_clearField(1);
}

class ExchangeLegacyTokenRequest extends $pb.GeneratedMessage {
  factory ExchangeLegacyTokenRequest({
    $core.String? legacyToken,
  }) {
    final result = ExchangeLegacyTokenRequest._();
    if (legacyToken != null) result.legacyToken = legacyToken;
    return result;
  }

  ExchangeLegacyTokenRequest._();

  factory ExchangeLegacyTokenRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExchangeLegacyTokenRequest()..mergeFromBuffer(data, registry);
  factory ExchangeLegacyTokenRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExchangeLegacyTokenRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExchangeLegacyTokenRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: ExchangeLegacyTokenRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'legacyToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeLegacyTokenRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeLegacyTokenRequest copyWith(
          void Function(ExchangeLegacyTokenRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ExchangeLegacyTokenRequest))
          as ExchangeLegacyTokenRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ExchangeLegacyTokenRequest() / ExchangeLegacyTokenRequest.new instead')
  static ExchangeLegacyTokenRequest create() => ExchangeLegacyTokenRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ExchangeLegacyTokenRequest._();
  @$core.override
  ExchangeLegacyTokenRequest createEmptyInstance() =>
      ExchangeLegacyTokenRequest._();
  @$core.pragma('dart2js:noInline')
  static ExchangeLegacyTokenRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ExchangeLegacyTokenRequest>(
          ExchangeLegacyTokenRequest.$_createMessage);
  static ExchangeLegacyTokenRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get legacyToken => $_getSZ(0);
  @$pb.TagNumber(1)
  set legacyToken($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLegacyToken() => $_has(0);
  @$pb.TagNumber(1)
  void clearLegacyToken() => $_clearField(1);
}

class ExchangeLegacyTokenResponse extends $pb.GeneratedMessage {
  factory ExchangeLegacyTokenResponse({
    Subject? subject,
    Session? session,
    $core.String? token,
  }) {
    final result = ExchangeLegacyTokenResponse._();
    if (subject != null) result.subject = subject;
    if (session != null) result.session = session;
    if (token != null) result.token = token;
    return result;
  }

  ExchangeLegacyTokenResponse._();

  factory ExchangeLegacyTokenResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExchangeLegacyTokenResponse()..mergeFromBuffer(data, registry);
  factory ExchangeLegacyTokenResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExchangeLegacyTokenResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExchangeLegacyTokenResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: ExchangeLegacyTokenResponse.$_createMessage)
    ..aOM<Subject>(1, _omitFieldNames ? '' : 'subject',
        subBuilder: Subject.$_createMessage)
    ..aOM<Session>(2, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'token')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeLegacyTokenResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeLegacyTokenResponse copyWith(
          void Function(ExchangeLegacyTokenResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ExchangeLegacyTokenResponse))
          as ExchangeLegacyTokenResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ExchangeLegacyTokenResponse() / ExchangeLegacyTokenResponse.new instead')
  static ExchangeLegacyTokenResponse create() =>
      ExchangeLegacyTokenResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ExchangeLegacyTokenResponse._();
  @$core.override
  ExchangeLegacyTokenResponse createEmptyInstance() =>
      ExchangeLegacyTokenResponse._();
  @$core.pragma('dart2js:noInline')
  static ExchangeLegacyTokenResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ExchangeLegacyTokenResponse>(
          ExchangeLegacyTokenResponse.$_createMessage);
  static ExchangeLegacyTokenResponse? _defaultInstance;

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

  /// As in Redemption: empty for browsers, which get a cookie.
  @$pb.TagNumber(3)
  $core.String get token => $_getSZ(2);
  @$pb.TagNumber(3)
  set token($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearToken() => $_clearField(3);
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
  factory SignOutRequest() => SignOutRequest._();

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

class SignOutEverywhereRequest extends $pb.GeneratedMessage {
  factory SignOutEverywhereRequest() => SignOutEverywhereRequest._();

  SignOutEverywhereRequest._();

  factory SignOutEverywhereRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutEverywhereRequest()..mergeFromBuffer(data, registry);
  factory SignOutEverywhereRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutEverywhereRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignOutEverywhereRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignOutEverywhereRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutEverywhereRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutEverywhereRequest copyWith(
          void Function(SignOutEverywhereRequest) updates) =>
      super.copyWith((message) => updates(message as SignOutEverywhereRequest))
          as SignOutEverywhereRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SignOutEverywhereRequest() / SignOutEverywhereRequest.new instead')
  static SignOutEverywhereRequest create() => SignOutEverywhereRequest._();
  static $pb.GeneratedMessage $_createMessage() => SignOutEverywhereRequest._();
  @$core.override
  SignOutEverywhereRequest createEmptyInstance() =>
      SignOutEverywhereRequest._();
  @$core.pragma('dart2js:noInline')
  static SignOutEverywhereRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SignOutEverywhereRequest>(
          SignOutEverywhereRequest.$_createMessage);
  static SignOutEverywhereRequest? _defaultInstance;
}

class SignOutEverywhereResponse extends $pb.GeneratedMessage {
  factory SignOutEverywhereResponse() => SignOutEverywhereResponse._();

  SignOutEverywhereResponse._();

  factory SignOutEverywhereResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutEverywhereResponse()..mergeFromBuffer(data, registry);
  factory SignOutEverywhereResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignOutEverywhereResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignOutEverywhereResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignOutEverywhereResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutEverywhereResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignOutEverywhereResponse copyWith(
          void Function(SignOutEverywhereResponse) updates) =>
      super.copyWith((message) => updates(message as SignOutEverywhereResponse))
          as SignOutEverywhereResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SignOutEverywhereResponse() / SignOutEverywhereResponse.new instead')
  static SignOutEverywhereResponse create() => SignOutEverywhereResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SignOutEverywhereResponse._();
  @$core.override
  SignOutEverywhereResponse createEmptyInstance() =>
      SignOutEverywhereResponse._();
  @$core.pragma('dart2js:noInline')
  static SignOutEverywhereResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SignOutEverywhereResponse>(
          SignOutEverywhereResponse.$_createMessage);
  static SignOutEverywhereResponse? _defaultInstance;
}

class GetOAuthRequestRequest extends $pb.GeneratedMessage {
  factory GetOAuthRequestRequest({
    $core.String? requestId,
  }) {
    final result = GetOAuthRequestRequest._();
    if (requestId != null) result.requestId = requestId;
    return result;
  }

  GetOAuthRequestRequest._();

  factory GetOAuthRequestRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetOAuthRequestRequest()..mergeFromBuffer(data, registry);
  factory GetOAuthRequestRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetOAuthRequestRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetOAuthRequestRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: GetOAuthRequestRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetOAuthRequestRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetOAuthRequestRequest copyWith(
          void Function(GetOAuthRequestRequest) updates) =>
      super.copyWith((message) => updates(message as GetOAuthRequestRequest))
          as GetOAuthRequestRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetOAuthRequestRequest() / GetOAuthRequestRequest.new instead')
  static GetOAuthRequestRequest create() => GetOAuthRequestRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetOAuthRequestRequest._();
  @$core.override
  GetOAuthRequestRequest createEmptyInstance() => GetOAuthRequestRequest._();
  @$core.pragma('dart2js:noInline')
  static GetOAuthRequestRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetOAuthRequestRequest>(
          GetOAuthRequestRequest.$_createMessage);
  static GetOAuthRequestRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);
}

class GetOAuthRequestResponse extends $pb.GeneratedMessage {
  factory GetOAuthRequestResponse({
    $core.String? clientName,
    $core.String? clientId,
    $core.String? redirectUri,
    $core.bool? loopback,
    $core.Iterable<$core.String>? scopes,
    $core.String? resource,
  }) {
    final result = GetOAuthRequestResponse._();
    if (clientName != null) result.clientName = clientName;
    if (clientId != null) result.clientId = clientId;
    if (redirectUri != null) result.redirectUri = redirectUri;
    if (loopback != null) result.loopback = loopback;
    if (scopes != null) result.scopes.addAll(scopes);
    if (resource != null) result.resource = resource;
    return result;
  }

  GetOAuthRequestResponse._();

  factory GetOAuthRequestResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetOAuthRequestResponse()..mergeFromBuffer(data, registry);
  factory GetOAuthRequestResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetOAuthRequestResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetOAuthRequestResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: GetOAuthRequestResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientName')
    ..aOS(2, _omitFieldNames ? '' : 'clientId')
    ..aOS(3, _omitFieldNames ? '' : 'redirectUri')
    ..aOB(4, _omitFieldNames ? '' : 'loopback')
    ..pPS(5, _omitFieldNames ? '' : 'scopes')
    ..aOS(6, _omitFieldNames ? '' : 'resource')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetOAuthRequestResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetOAuthRequestResponse copyWith(
          void Function(GetOAuthRequestResponse) updates) =>
      super.copyWith((message) => updates(message as GetOAuthRequestResponse))
          as GetOAuthRequestResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetOAuthRequestResponse() / GetOAuthRequestResponse.new instead')
  static GetOAuthRequestResponse create() => GetOAuthRequestResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetOAuthRequestResponse._();
  @$core.override
  GetOAuthRequestResponse createEmptyInstance() => GetOAuthRequestResponse._();
  @$core.pragma('dart2js:noInline')
  static GetOAuthRequestResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetOAuthRequestResponse>(
          GetOAuthRequestResponse.$_createMessage);
  static GetOAuthRequestResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientName => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientName() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get clientId => $_getSZ(1);
  @$pb.TagNumber(2)
  set clientId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasClientId() => $_has(1);
  @$pb.TagNumber(2)
  void clearClientId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get redirectUri => $_getSZ(2);
  @$pb.TagNumber(3)
  set redirectUri($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRedirectUri() => $_has(2);
  @$pb.TagNumber(3)
  void clearRedirectUri() => $_clearField(3);

  /// The code goes to a program on this computer (a loopback redirect).
  @$pb.TagNumber(4)
  $core.bool get loopback => $_getBF(3);
  @$pb.TagNumber(4)
  set loopback($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasLoopback() => $_has(3);
  @$pb.TagNumber(4)
  void clearLoopback() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get scopes => $_getList(4);

  @$pb.TagNumber(6)
  $core.String get resource => $_getSZ(5);
  @$pb.TagNumber(6)
  set resource($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasResource() => $_has(5);
  @$pb.TagNumber(6)
  void clearResource() => $_clearField(6);
}

class DecideOAuthRequestRequest extends $pb.GeneratedMessage {
  factory DecideOAuthRequestRequest({
    $core.String? requestId,
    $core.bool? allow,
    $core.Iterable<$core.String>? scopes,
  }) {
    final result = DecideOAuthRequestRequest._();
    if (requestId != null) result.requestId = requestId;
    if (allow != null) result.allow = allow;
    if (scopes != null) result.scopes.addAll(scopes);
    return result;
  }

  DecideOAuthRequestRequest._();

  factory DecideOAuthRequestRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideOAuthRequestRequest()..mergeFromBuffer(data, registry);
  factory DecideOAuthRequestRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideOAuthRequestRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DecideOAuthRequestRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: DecideOAuthRequestRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..aOB(2, _omitFieldNames ? '' : 'allow')
    ..pPS(3, _omitFieldNames ? '' : 'scopes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideOAuthRequestRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideOAuthRequestRequest copyWith(
          void Function(DecideOAuthRequestRequest) updates) =>
      super.copyWith((message) => updates(message as DecideOAuthRequestRequest))
          as DecideOAuthRequestRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DecideOAuthRequestRequest() / DecideOAuthRequestRequest.new instead')
  static DecideOAuthRequestRequest create() => DecideOAuthRequestRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DecideOAuthRequestRequest._();
  @$core.override
  DecideOAuthRequestRequest createEmptyInstance() =>
      DecideOAuthRequestRequest._();
  @$core.pragma('dart2js:noInline')
  static DecideOAuthRequestRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DecideOAuthRequestRequest>(
          DecideOAuthRequestRequest.$_createMessage);
  static DecideOAuthRequestRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get allow => $_getBF(1);
  @$pb.TagNumber(2)
  set allow($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAllow() => $_has(1);
  @$pb.TagNumber(2)
  void clearAllow() => $_clearField(2);

  /// A subset of the requested scopes; empty grants all of them.
  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get scopes => $_getList(2);
}

class DecideOAuthRequestResponse extends $pb.GeneratedMessage {
  factory DecideOAuthRequestResponse({
    $core.String? redirectUrl,
  }) {
    final result = DecideOAuthRequestResponse._();
    if (redirectUrl != null) result.redirectUrl = redirectUrl;
    return result;
  }

  DecideOAuthRequestResponse._();

  factory DecideOAuthRequestResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideOAuthRequestResponse()..mergeFromBuffer(data, registry);
  factory DecideOAuthRequestResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideOAuthRequestResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DecideOAuthRequestResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: DecideOAuthRequestResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'redirectUrl')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideOAuthRequestResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideOAuthRequestResponse copyWith(
          void Function(DecideOAuthRequestResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DecideOAuthRequestResponse))
          as DecideOAuthRequestResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DecideOAuthRequestResponse() / DecideOAuthRequestResponse.new instead')
  static DecideOAuthRequestResponse create() => DecideOAuthRequestResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DecideOAuthRequestResponse._();
  @$core.override
  DecideOAuthRequestResponse createEmptyInstance() =>
      DecideOAuthRequestResponse._();
  @$core.pragma('dart2js:noInline')
  static DecideOAuthRequestResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DecideOAuthRequestResponse>(
          DecideOAuthRequestResponse.$_createMessage);
  static DecideOAuthRequestResponse? _defaultInstance;

  /// Send the browser here (a top-level navigation): it completes the flow.
  @$pb.TagNumber(1)
  $core.String get redirectUrl => $_getSZ(0);
  @$pb.TagNumber(1)
  set redirectUrl($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRedirectUrl() => $_has(0);
  @$pb.TagNumber(1)
  void clearRedirectUrl() => $_clearField(1);
}

class Grant extends $pb.GeneratedMessage {
  factory Grant({
    $core.String? id,
    $core.String? clientId,
    $core.String? clientName,
    $core.String? resource,
    $core.Iterable<$core.String>? scopes,
    $0.Timestamp? createdAt,
    $0.Timestamp? lastUsedAt,
  }) {
    final result = Grant._();
    if (id != null) result.id = id;
    if (clientId != null) result.clientId = clientId;
    if (clientName != null) result.clientName = clientName;
    if (resource != null) result.resource = resource;
    if (scopes != null) result.scopes.addAll(scopes);
    if (createdAt != null) result.createdAt = createdAt;
    if (lastUsedAt != null) result.lastUsedAt = lastUsedAt;
    return result;
  }

  Grant._();

  factory Grant.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Grant()..mergeFromBuffer(data, registry);
  factory Grant.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Grant()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Grant',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: Grant.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'clientId')
    ..aOS(3, _omitFieldNames ? '' : 'clientName')
    ..aOS(4, _omitFieldNames ? '' : 'resource')
    ..pPS(5, _omitFieldNames ? '' : 'scopes')
    ..aOM<$0.Timestamp>(6, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOM<$0.Timestamp>(7, _omitFieldNames ? '' : 'lastUsedAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Grant clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Grant copyWith(void Function(Grant) updates) =>
      super.copyWith((message) => updates(message as Grant)) as Grant;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Grant() / Grant.new instead')
  static Grant create() => Grant._();
  static $pb.GeneratedMessage $_createMessage() => Grant._();
  @$core.override
  Grant createEmptyInstance() => Grant._();
  @$core.pragma('dart2js:noInline')
  static Grant getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Grant>(Grant.$_createMessage);
  static Grant? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get clientId => $_getSZ(1);
  @$pb.TagNumber(2)
  set clientId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasClientId() => $_has(1);
  @$pb.TagNumber(2)
  void clearClientId() => $_clearField(2);

  /// Empty when the client is no longer on the product's allowlist.
  @$pb.TagNumber(3)
  $core.String get clientName => $_getSZ(2);
  @$pb.TagNumber(3)
  set clientName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClientName() => $_has(2);
  @$pb.TagNumber(3)
  void clearClientName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get resource => $_getSZ(3);
  @$pb.TagNumber(4)
  set resource($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasResource() => $_has(3);
  @$pb.TagNumber(4)
  void clearResource() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get scopes => $_getList(4);

  @$pb.TagNumber(6)
  $0.Timestamp get createdAt => $_getN(5);
  @$pb.TagNumber(6)
  set createdAt($0.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasCreatedAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearCreatedAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $0.Timestamp ensureCreatedAt() => $_ensure(5);

  @$pb.TagNumber(7)
  $0.Timestamp get lastUsedAt => $_getN(6);
  @$pb.TagNumber(7)
  set lastUsedAt($0.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasLastUsedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearLastUsedAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $0.Timestamp ensureLastUsedAt() => $_ensure(6);
}

class ListGrantsRequest extends $pb.GeneratedMessage {
  factory ListGrantsRequest() => ListGrantsRequest._();

  ListGrantsRequest._();

  factory ListGrantsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListGrantsRequest()..mergeFromBuffer(data, registry);
  factory ListGrantsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListGrantsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListGrantsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: ListGrantsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListGrantsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListGrantsRequest copyWith(void Function(ListGrantsRequest) updates) =>
      super.copyWith((message) => updates(message as ListGrantsRequest))
          as ListGrantsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListGrantsRequest() / ListGrantsRequest.new instead')
  static ListGrantsRequest create() => ListGrantsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListGrantsRequest._();
  @$core.override
  ListGrantsRequest createEmptyInstance() => ListGrantsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListGrantsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ListGrantsRequest>(
          ListGrantsRequest.$_createMessage);
  static ListGrantsRequest? _defaultInstance;
}

class ListGrantsResponse extends $pb.GeneratedMessage {
  factory ListGrantsResponse({
    $core.Iterable<Grant>? grants,
  }) {
    final result = ListGrantsResponse._();
    if (grants != null) result.grants.addAll(grants);
    return result;
  }

  ListGrantsResponse._();

  factory ListGrantsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListGrantsResponse()..mergeFromBuffer(data, registry);
  factory ListGrantsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListGrantsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListGrantsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: ListGrantsResponse.$_createMessage)
    ..pPM<Grant>(1, _omitFieldNames ? '' : 'grants',
        subBuilder: Grant.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListGrantsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListGrantsResponse copyWith(void Function(ListGrantsResponse) updates) =>
      super.copyWith((message) => updates(message as ListGrantsResponse))
          as ListGrantsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListGrantsResponse() / ListGrantsResponse.new instead')
  static ListGrantsResponse create() => ListGrantsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListGrantsResponse._();
  @$core.override
  ListGrantsResponse createEmptyInstance() => ListGrantsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListGrantsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListGrantsResponse>(
          ListGrantsResponse.$_createMessage);
  static ListGrantsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Grant> get grants => $_getList(0);
}

class RevokeGrantRequest extends $pb.GeneratedMessage {
  factory RevokeGrantRequest({
    $core.String? grantId,
  }) {
    final result = RevokeGrantRequest._();
    if (grantId != null) result.grantId = grantId;
    return result;
  }

  RevokeGrantRequest._();

  factory RevokeGrantRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeGrantRequest()..mergeFromBuffer(data, registry);
  factory RevokeGrantRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeGrantRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeGrantRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RevokeGrantRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'grantId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeGrantRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeGrantRequest copyWith(void Function(RevokeGrantRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeGrantRequest))
          as RevokeGrantRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RevokeGrantRequest() / RevokeGrantRequest.new instead')
  static RevokeGrantRequest create() => RevokeGrantRequest._();
  static $pb.GeneratedMessage $_createMessage() => RevokeGrantRequest._();
  @$core.override
  RevokeGrantRequest createEmptyInstance() => RevokeGrantRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeGrantRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeGrantRequest>(
          RevokeGrantRequest.$_createMessage);
  static RevokeGrantRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get grantId => $_getSZ(0);
  @$pb.TagNumber(1)
  set grantId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasGrantId() => $_has(0);
  @$pb.TagNumber(1)
  void clearGrantId() => $_clearField(1);
}

class RevokeGrantResponse extends $pb.GeneratedMessage {
  factory RevokeGrantResponse() => RevokeGrantResponse._();

  RevokeGrantResponse._();

  factory RevokeGrantResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeGrantResponse()..mergeFromBuffer(data, registry);
  factory RevokeGrantResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeGrantResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeGrantResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: RevokeGrantResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeGrantResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeGrantResponse copyWith(void Function(RevokeGrantResponse) updates) =>
      super.copyWith((message) => updates(message as RevokeGrantResponse))
          as RevokeGrantResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use RevokeGrantResponse() / RevokeGrantResponse.new instead')
  static RevokeGrantResponse create() => RevokeGrantResponse._();
  static $pb.GeneratedMessage $_createMessage() => RevokeGrantResponse._();
  @$core.override
  RevokeGrantResponse createEmptyInstance() => RevokeGrantResponse._();
  @$core.pragma('dart2js:noInline')
  static RevokeGrantResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeGrantResponse>(
          RevokeGrantResponse.$_createMessage);
  static RevokeGrantResponse? _defaultInstance;
}

class GetIDTokenNonceRequest extends $pb.GeneratedMessage {
  factory GetIDTokenNonceRequest() => GetIDTokenNonceRequest._();

  GetIDTokenNonceRequest._();

  factory GetIDTokenNonceRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetIDTokenNonceRequest()..mergeFromBuffer(data, registry);
  factory GetIDTokenNonceRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetIDTokenNonceRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetIDTokenNonceRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: GetIDTokenNonceRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetIDTokenNonceRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetIDTokenNonceRequest copyWith(
          void Function(GetIDTokenNonceRequest) updates) =>
      super.copyWith((message) => updates(message as GetIDTokenNonceRequest))
          as GetIDTokenNonceRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetIDTokenNonceRequest() / GetIDTokenNonceRequest.new instead')
  static GetIDTokenNonceRequest create() => GetIDTokenNonceRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetIDTokenNonceRequest._();
  @$core.override
  GetIDTokenNonceRequest createEmptyInstance() => GetIDTokenNonceRequest._();
  @$core.pragma('dart2js:noInline')
  static GetIDTokenNonceRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetIDTokenNonceRequest>(
          GetIDTokenNonceRequest.$_createMessage);
  static GetIDTokenNonceRequest? _defaultInstance;
}

class GetIDTokenNonceResponse extends $pb.GeneratedMessage {
  factory GetIDTokenNonceResponse({
    $core.String? nonce,
    $0.Timestamp? expiresAt,
  }) {
    final result = GetIDTokenNonceResponse._();
    if (nonce != null) result.nonce = nonce;
    if (expiresAt != null) result.expiresAt = expiresAt;
    return result;
  }

  GetIDTokenNonceResponse._();

  factory GetIDTokenNonceResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetIDTokenNonceResponse()..mergeFromBuffer(data, registry);
  factory GetIDTokenNonceResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetIDTokenNonceResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetIDTokenNonceResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: GetIDTokenNonceResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'nonce')
    ..aOM<$0.Timestamp>(2, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetIDTokenNonceResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetIDTokenNonceResponse copyWith(
          void Function(GetIDTokenNonceResponse) updates) =>
      super.copyWith((message) => updates(message as GetIDTokenNonceResponse))
          as GetIDTokenNonceResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetIDTokenNonceResponse() / GetIDTokenNonceResponse.new instead')
  static GetIDTokenNonceResponse create() => GetIDTokenNonceResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetIDTokenNonceResponse._();
  @$core.override
  GetIDTokenNonceResponse createEmptyInstance() => GetIDTokenNonceResponse._();
  @$core.pragma('dart2js:noInline')
  static GetIDTokenNonceResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetIDTokenNonceResponse>(
          GetIDTokenNonceResponse.$_createMessage);
  static GetIDTokenNonceResponse? _defaultInstance;

  /// The raw nonce. Send it back unchanged in SignInWithIDTokenRequest.
  @$pb.TagNumber(1)
  $core.String get nonce => $_getSZ(0);
  @$pb.TagNumber(1)
  set nonce($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNonce() => $_has(0);
  @$pb.TagNumber(1)
  void clearNonce() => $_clearField(1);

  @$pb.TagNumber(2)
  $0.Timestamp get expiresAt => $_getN(1);
  @$pb.TagNumber(2)
  set expiresAt($0.Timestamp value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasExpiresAt() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpiresAt() => $_clearField(2);
  @$pb.TagNumber(2)
  $0.Timestamp ensureExpiresAt() => $_ensure(1);
}

class SignInWithIDTokenRequest extends $pb.GeneratedMessage {
  factory SignInWithIDTokenRequest({
    IDTokenProvider? provider,
    $core.String? idToken,
    $core.String? nonce,
    $core.String? authorizationCode,
    $core.String? appleState,
  }) {
    final result = SignInWithIDTokenRequest._();
    if (provider != null) result.provider = provider;
    if (idToken != null) result.idToken = idToken;
    if (nonce != null) result.nonce = nonce;
    if (authorizationCode != null) result.authorizationCode = authorizationCode;
    if (appleState != null) result.appleState = appleState;
    return result;
  }

  SignInWithIDTokenRequest._();

  factory SignInWithIDTokenRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithIDTokenRequest()..mergeFromBuffer(data, registry);
  factory SignInWithIDTokenRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithIDTokenRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignInWithIDTokenRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignInWithIDTokenRequest.$_createMessage)
    ..aE<IDTokenProvider>(1, _omitFieldNames ? '' : 'provider',
        enumValues: IDTokenProvider.values)
    ..aOS(2, _omitFieldNames ? '' : 'idToken')
    ..aOS(3, _omitFieldNames ? '' : 'nonce')
    ..aOS(4, _omitFieldNames ? '' : 'authorizationCode')
    ..aOS(5, _omitFieldNames ? '' : 'appleState')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithIDTokenRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithIDTokenRequest copyWith(
          void Function(SignInWithIDTokenRequest) updates) =>
      super.copyWith((message) => updates(message as SignInWithIDTokenRequest))
          as SignInWithIDTokenRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SignInWithIDTokenRequest() / SignInWithIDTokenRequest.new instead')
  static SignInWithIDTokenRequest create() => SignInWithIDTokenRequest._();
  static $pb.GeneratedMessage $_createMessage() => SignInWithIDTokenRequest._();
  @$core.override
  SignInWithIDTokenRequest createEmptyInstance() =>
      SignInWithIDTokenRequest._();
  @$core.pragma('dart2js:noInline')
  static SignInWithIDTokenRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SignInWithIDTokenRequest>(
          SignInWithIDTokenRequest.$_createMessage);
  static SignInWithIDTokenRequest? _defaultInstance;

  @$pb.TagNumber(1)
  IDTokenProvider get provider => $_getN(0);
  @$pb.TagNumber(1)
  set provider(IDTokenProvider value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProvider() => $_has(0);
  @$pb.TagNumber(1)
  void clearProvider() => $_clearField(1);

  /// The ID token from the provider's SDK. Empty with apple_state.
  @$pb.TagNumber(2)
  $core.String get idToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set idToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasIdToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearIdToken() => $_clearField(2);

  /// The raw nonce from GetIDTokenNonce.
  @$pb.TagNumber(3)
  $core.String get nonce => $_getSZ(2);
  @$pb.TagNumber(3)
  set nonce($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNonce() => $_has(2);
  @$pb.TagNumber(3)
  void clearNonce() => $_clearField(3);

  /// Apple's authorization code, so the server can revoke the app's access when the subject is
  /// deleted.
  @$pb.TagNumber(4)
  $core.String get authorizationCode => $_getSZ(3);
  @$pb.TagNumber(4)
  set authorizationCode($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAuthorizationCode() => $_has(3);
  @$pb.TagNumber(4)
  void clearAuthorizationCode() => $_clearField(4);

  /// The state Apple's web flow returned to the product's page; the token waits on the server.
  @$pb.TagNumber(5)
  $core.String get appleState => $_getSZ(4);
  @$pb.TagNumber(5)
  set appleState($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAppleState() => $_has(4);
  @$pb.TagNumber(5)
  void clearAppleState() => $_clearField(5);
}

class SignInWithIDTokenResponse extends $pb.GeneratedMessage {
  factory SignInWithIDTokenResponse({
    Subject? subject,
    $core.bool? created,
    $core.bool? linked,
    Session? session,
    $core.String? token,
  }) {
    final result = SignInWithIDTokenResponse._();
    if (subject != null) result.subject = subject;
    if (created != null) result.created = created;
    if (linked != null) result.linked = linked;
    if (session != null) result.session = session;
    if (token != null) result.token = token;
    return result;
  }

  SignInWithIDTokenResponse._();

  factory SignInWithIDTokenResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithIDTokenResponse()..mergeFromBuffer(data, registry);
  factory SignInWithIDTokenResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithIDTokenResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignInWithIDTokenResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignInWithIDTokenResponse.$_createMessage)
    ..aOM<Subject>(1, _omitFieldNames ? '' : 'subject',
        subBuilder: Subject.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'created')
    ..aOB(3, _omitFieldNames ? '' : 'linked')
    ..aOM<Session>(4, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'token')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithIDTokenResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithIDTokenResponse copyWith(
          void Function(SignInWithIDTokenResponse) updates) =>
      super.copyWith((message) => updates(message as SignInWithIDTokenResponse))
          as SignInWithIDTokenResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SignInWithIDTokenResponse() / SignInWithIDTokenResponse.new instead')
  static SignInWithIDTokenResponse create() => SignInWithIDTokenResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SignInWithIDTokenResponse._();
  @$core.override
  SignInWithIDTokenResponse createEmptyInstance() =>
      SignInWithIDTokenResponse._();
  @$core.pragma('dart2js:noInline')
  static SignInWithIDTokenResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SignInWithIDTokenResponse>(
          SignInWithIDTokenResponse.$_createMessage);
  static SignInWithIDTokenResponse? _defaultInstance;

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

  /// The subject was created by this sign-in.
  @$pb.TagNumber(2)
  $core.bool get created => $_getBF(1);
  @$pb.TagNumber(2)
  set created($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCreated() => $_has(1);
  @$pb.TagNumber(2)
  void clearCreated() => $_clearField(2);

  /// This sign-in linked the provider to the subject.
  @$pb.TagNumber(3)
  $core.bool get linked => $_getBF(2);
  @$pb.TagNumber(3)
  set linked($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLinked() => $_has(2);
  @$pb.TagNumber(3)
  void clearLinked() => $_clearField(3);

  @$pb.TagNumber(4)
  Session get session => $_getN(3);
  @$pb.TagNumber(4)
  set session(Session value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasSession() => $_has(3);
  @$pb.TagNumber(4)
  void clearSession() => $_clearField(4);
  @$pb.TagNumber(4)
  Session ensureSession() => $_ensure(3);

  /// As in Redemption: empty for browsers, which get a cookie.
  @$pb.TagNumber(5)
  $core.String get token => $_getSZ(4);
  @$pb.TagNumber(5)
  set token($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasToken() => $_has(4);
  @$pb.TagNumber(5)
  void clearToken() => $_clearField(5);
}

class StartPasswordResetRequest extends $pb.GeneratedMessage {
  factory StartPasswordResetRequest({
    $core.String? email,
    $core.String? route,
  }) {
    final result = StartPasswordResetRequest._();
    if (email != null) result.email = email;
    if (route != null) result.route = route;
    return result;
  }

  StartPasswordResetRequest._();

  factory StartPasswordResetRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartPasswordResetRequest()..mergeFromBuffer(data, registry);
  factory StartPasswordResetRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartPasswordResetRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartPasswordResetRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: StartPasswordResetRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'email')
    ..aOS(2, _omitFieldNames ? '' : 'route')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartPasswordResetRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartPasswordResetRequest copyWith(
          void Function(StartPasswordResetRequest) updates) =>
      super.copyWith((message) => updates(message as StartPasswordResetRequest))
          as StartPasswordResetRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartPasswordResetRequest() / StartPasswordResetRequest.new instead')
  static StartPasswordResetRequest create() => StartPasswordResetRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      StartPasswordResetRequest._();
  @$core.override
  StartPasswordResetRequest createEmptyInstance() =>
      StartPasswordResetRequest._();
  @$core.pragma('dart2js:noInline')
  static StartPasswordResetRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartPasswordResetRequest>(
          StartPasswordResetRequest.$_createMessage);
  static StartPasswordResetRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get email => $_getSZ(0);
  @$pb.TagNumber(1)
  set email($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEmail() => $_has(0);
  @$pb.TagNumber(1)
  void clearEmail() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get route => $_getSZ(1);
  @$pb.TagNumber(2)
  set route($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRoute() => $_has(1);
  @$pb.TagNumber(2)
  void clearRoute() => $_clearField(2);
}

class StartPasswordResetResponse extends $pb.GeneratedMessage {
  factory StartPasswordResetResponse({
    $core.String? flowId,
  }) {
    final result = StartPasswordResetResponse._();
    if (flowId != null) result.flowId = flowId;
    return result;
  }

  StartPasswordResetResponse._();

  factory StartPasswordResetResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartPasswordResetResponse()..mergeFromBuffer(data, registry);
  factory StartPasswordResetResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartPasswordResetResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartPasswordResetResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: StartPasswordResetResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'flowId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartPasswordResetResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartPasswordResetResponse copyWith(
          void Function(StartPasswordResetResponse) updates) =>
      super.copyWith(
              (message) => updates(message as StartPasswordResetResponse))
          as StartPasswordResetResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartPasswordResetResponse() / StartPasswordResetResponse.new instead')
  static StartPasswordResetResponse create() => StartPasswordResetResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      StartPasswordResetResponse._();
  @$core.override
  StartPasswordResetResponse createEmptyInstance() =>
      StartPasswordResetResponse._();
  @$core.pragma('dart2js:noInline')
  static StartPasswordResetResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartPasswordResetResponse>(
          StartPasswordResetResponse.$_createMessage);
  static StartPasswordResetResponse? _defaultInstance;

  /// As in StartEmailLinkResponse: RedeemShortCode needs it.
  @$pb.TagNumber(1)
  $core.String get flowId => $_getSZ(0);
  @$pb.TagNumber(1)
  set flowId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFlowId() => $_has(0);
  @$pb.TagNumber(1)
  void clearFlowId() => $_clearField(1);
}

class SignInWithPasswordRequest extends $pb.GeneratedMessage {
  factory SignInWithPasswordRequest({
    $core.String? email,
    $core.String? password,
  }) {
    final result = SignInWithPasswordRequest._();
    if (email != null) result.email = email;
    if (password != null) result.password = password;
    return result;
  }

  SignInWithPasswordRequest._();

  factory SignInWithPasswordRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithPasswordRequest()..mergeFromBuffer(data, registry);
  factory SignInWithPasswordRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithPasswordRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignInWithPasswordRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignInWithPasswordRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'email')
    ..aOS(2, _omitFieldNames ? '' : 'password')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithPasswordRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithPasswordRequest copyWith(
          void Function(SignInWithPasswordRequest) updates) =>
      super.copyWith((message) => updates(message as SignInWithPasswordRequest))
          as SignInWithPasswordRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SignInWithPasswordRequest() / SignInWithPasswordRequest.new instead')
  static SignInWithPasswordRequest create() => SignInWithPasswordRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SignInWithPasswordRequest._();
  @$core.override
  SignInWithPasswordRequest createEmptyInstance() =>
      SignInWithPasswordRequest._();
  @$core.pragma('dart2js:noInline')
  static SignInWithPasswordRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SignInWithPasswordRequest>(
          SignInWithPasswordRequest.$_createMessage);
  static SignInWithPasswordRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get email => $_getSZ(0);
  @$pb.TagNumber(1)
  set email($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEmail() => $_has(0);
  @$pb.TagNumber(1)
  void clearEmail() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get password => $_getSZ(1);
  @$pb.TagNumber(2)
  set password($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPassword() => $_has(1);
  @$pb.TagNumber(2)
  void clearPassword() => $_clearField(2);
}

class SignInWithPasswordResponse extends $pb.GeneratedMessage {
  factory SignInWithPasswordResponse({
    Subject? subject,
    Session? session,
    $core.String? token,
  }) {
    final result = SignInWithPasswordResponse._();
    if (subject != null) result.subject = subject;
    if (session != null) result.session = session;
    if (token != null) result.token = token;
    return result;
  }

  SignInWithPasswordResponse._();

  factory SignInWithPasswordResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithPasswordResponse()..mergeFromBuffer(data, registry);
  factory SignInWithPasswordResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SignInWithPasswordResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SignInWithPasswordResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SignInWithPasswordResponse.$_createMessage)
    ..aOM<Subject>(1, _omitFieldNames ? '' : 'subject',
        subBuilder: Subject.$_createMessage)
    ..aOM<Session>(2, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'token')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithPasswordResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SignInWithPasswordResponse copyWith(
          void Function(SignInWithPasswordResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SignInWithPasswordResponse))
          as SignInWithPasswordResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SignInWithPasswordResponse() / SignInWithPasswordResponse.new instead')
  static SignInWithPasswordResponse create() => SignInWithPasswordResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SignInWithPasswordResponse._();
  @$core.override
  SignInWithPasswordResponse createEmptyInstance() =>
      SignInWithPasswordResponse._();
  @$core.pragma('dart2js:noInline')
  static SignInWithPasswordResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SignInWithPasswordResponse>(
          SignInWithPasswordResponse.$_createMessage);
  static SignInWithPasswordResponse? _defaultInstance;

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

  /// As in Redemption: empty for browsers, which get a cookie.
  @$pb.TagNumber(3)
  $core.String get token => $_getSZ(2);
  @$pb.TagNumber(3)
  set token($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearToken() => $_clearField(3);
}

class SetPasswordRequest extends $pb.GeneratedMessage {
  factory SetPasswordRequest({
    $core.String? password,
  }) {
    final result = SetPasswordRequest._();
    if (password != null) result.password = password;
    return result;
  }

  SetPasswordRequest._();

  factory SetPasswordRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetPasswordRequest()..mergeFromBuffer(data, registry);
  factory SetPasswordRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetPasswordRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetPasswordRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SetPasswordRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'password')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPasswordRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPasswordRequest copyWith(void Function(SetPasswordRequest) updates) =>
      super.copyWith((message) => updates(message as SetPasswordRequest))
          as SetPasswordRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SetPasswordRequest() / SetPasswordRequest.new instead')
  static SetPasswordRequest create() => SetPasswordRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetPasswordRequest._();
  @$core.override
  SetPasswordRequest createEmptyInstance() => SetPasswordRequest._();
  @$core.pragma('dart2js:noInline')
  static SetPasswordRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetPasswordRequest>(
          SetPasswordRequest.$_createMessage);
  static SetPasswordRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get password => $_getSZ(0);
  @$pb.TagNumber(1)
  set password($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPassword() => $_has(0);
  @$pb.TagNumber(1)
  void clearPassword() => $_clearField(1);
}

class SetPasswordResponse extends $pb.GeneratedMessage {
  factory SetPasswordResponse() => SetPasswordResponse._();

  SetPasswordResponse._();

  factory SetPasswordResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetPasswordResponse()..mergeFromBuffer(data, registry);
  factory SetPasswordResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetPasswordResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetPasswordResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'yodauth.v1'),
      createEmptyInstance: SetPasswordResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPasswordResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPasswordResponse copyWith(void Function(SetPasswordResponse) updates) =>
      super.copyWith((message) => updates(message as SetPasswordResponse))
          as SetPasswordResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use SetPasswordResponse() / SetPasswordResponse.new instead')
  static SetPasswordResponse create() => SetPasswordResponse._();
  static $pb.GeneratedMessage $_createMessage() => SetPasswordResponse._();
  @$core.override
  SetPasswordResponse createEmptyInstance() => SetPasswordResponse._();
  @$core.pragma('dart2js:noInline')
  static SetPasswordResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetPasswordResponse>(
          SetPasswordResponse.$_createMessage);
  static SetPasswordResponse? _defaultInstance;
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
/// "Authorization: Bearer <token>". A request carrying both is refused, and so is any call made
/// with an assistant's (OAuth) token.
///
/// Every failure carries a Failure detail; clients branch on Failure.reason, never on a message.
class AuthServiceApi {
  final $pb.RpcClient _client;

  AuthServiceApi(this._client);

  /// StartEmailLink e-mails a sign-in link and a short code. It answers the same whether or not
  /// the address is known or admitted.
  $async.Future<StartEmailLinkResponse> startEmailLink(
          $pb.ClientContext? ctx, StartEmailLinkRequest request) =>
      _client.invoke<StartEmailLinkResponse>(ctx, 'AuthService',
          'StartEmailLink', request, StartEmailLinkResponse());

  /// DescribeEmailLink tells a redemption page what a link is for without spending it, so the
  /// page can show a button. Mail scanners load pages; only people press buttons.
  $async.Future<DescribeEmailLinkResponse> describeEmailLink(
          $pb.ClientContext? ctx, DescribeEmailLinkRequest request) =>
      _client.invoke<DescribeEmailLinkResponse>(ctx, 'AuthService',
          'DescribeEmailLink', request, DescribeEmailLinkResponse());

  /// RedeemEmailLink spends the code from a link's fragment.
  $async.Future<RedeemEmailLinkResponse> redeemEmailLink(
          $pb.ClientContext? ctx, RedeemEmailLinkRequest request) =>
      _client.invoke<RedeemEmailLinkResponse>(ctx, 'AuthService',
          'RedeemEmailLink', request, RedeemEmailLinkResponse());

  /// RedeemShortCode spends the short code from the same e-mail, on the device that started it.
  $async.Future<RedeemShortCodeResponse> redeemShortCode(
          $pb.ClientContext? ctx, RedeemShortCodeRequest request) =>
      _client.invoke<RedeemShortCodeResponse>(ctx, 'AuthService',
          'RedeemShortCode', request, RedeemShortCodeResponse());

  /// StartEmailChange e-mails a link to a new address and a notice to the current one. It needs
  /// a recent sign-in.
  $async.Future<StartEmailChangeResponse> startEmailChange(
          $pb.ClientContext? ctx, StartEmailChangeRequest request) =>
      _client.invoke<StartEmailChangeResponse>(ctx, 'AuthService',
          'StartEmailChange', request, StartEmailChangeResponse());

  /// ExchangeLegacyToken trades a valid token of the identity provider the product is leaving for
  /// a session, once, so people already signed in stay signed in.
  $async.Future<ExchangeLegacyTokenResponse> exchangeLegacyToken(
          $pb.ClientContext? ctx, ExchangeLegacyTokenRequest request) =>
      _client.invoke<ExchangeLegacyTokenResponse>(ctx, 'AuthService',
          'ExchangeLegacyToken', request, ExchangeLegacyTokenResponse());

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

  /// SignOut ends the caller's session.
  $async.Future<SignOutResponse> signOut(
          $pb.ClientContext? ctx, SignOutRequest request) =>
      _client.invoke<SignOutResponse>(
          ctx, 'AuthService', 'SignOut', request, SignOutResponse());

  /// SignOutEverywhere ends every session of the caller and revokes every assistant grant.
  $async.Future<SignOutEverywhereResponse> signOutEverywhere(
          $pb.ClientContext? ctx, SignOutEverywhereRequest request) =>
      _client.invoke<SignOutEverywhereResponse>(ctx, 'AuthService',
          'SignOutEverywhere', request, SignOutEverywhereResponse());

  /// GetOAuthRequest returns what an assistant asks for, for the product's consent screen. It
  /// decides nothing. The request must have been started in the same browser.
  $async.Future<GetOAuthRequestResponse> getOAuthRequest(
          $pb.ClientContext? ctx, GetOAuthRequestRequest request) =>
      _client.invoke<GetOAuthRequestResponse>(ctx, 'AuthService',
          'GetOAuthRequest', request, GetOAuthRequestResponse());

  /// DecideOAuthRequest allows or denies an assistant's request, once, and returns the URL the
  /// browser must go to next. Allowing needs a recent sign-in.
  $async.Future<DecideOAuthRequestResponse> decideOAuthRequest(
          $pb.ClientContext? ctx, DecideOAuthRequestRequest request) =>
      _client.invoke<DecideOAuthRequestResponse>(ctx, 'AuthService',
          'DecideOAuthRequest', request, DecideOAuthRequestResponse());

  /// ListGrants returns the caller's connected assistants, oldest first.
  $async.Future<ListGrantsResponse> listGrants(
          $pb.ClientContext? ctx, ListGrantsRequest request) =>
      _client.invoke<ListGrantsResponse>(
          ctx, 'AuthService', 'ListGrants', request, ListGrantsResponse());

  /// RevokeGrant disconnects one of the caller's assistants at once.
  $async.Future<RevokeGrantResponse> revokeGrant(
          $pb.ClientContext? ctx, RevokeGrantRequest request) =>
      _client.invoke<RevokeGrantResponse>(
          ctx, 'AuthService', 'RevokeGrant', request, RevokeGrantResponse());

  /// GetIDTokenNonce returns a single-use nonce to put in a Google or Apple sign-in request. Apple
  /// takes its SHA-256, hex-encoded; Google takes it as is.
  $async.Future<GetIDTokenNonceResponse> getIDTokenNonce(
          $pb.ClientContext? ctx, GetIDTokenNonceRequest request) =>
      _client.invoke<GetIDTokenNonceResponse>(ctx, 'AuthService',
          'GetIDTokenNonce', request, GetIDTokenNonceResponse());

  /// SignInWithIDToken signs in with an ID token from Google or Apple. Called by a signed-in
  /// caller with a recent sign-in, it links the provider to the caller instead.
  $async.Future<SignInWithIDTokenResponse> signInWithIDToken(
          $pb.ClientContext? ctx, SignInWithIDTokenRequest request) =>
      _client.invoke<SignInWithIDTokenResponse>(ctx, 'AuthService',
          'SignInWithIDToken', request, SignInWithIDTokenResponse());

  /// StartPasswordReset e-mails a reset link and short code. It answers the same whether or not
  /// the address is known. Redeeming the link removes the password, ends every session and
  /// assistant, and signs the person in (purpose LINK_PURPOSE_RESET_PASSWORD), for the app to ask
  /// for a new password with SetPassword.
  $async.Future<StartPasswordResetResponse> startPasswordReset(
          $pb.ClientContext? ctx, StartPasswordResetRequest request) =>
      _client.invoke<StartPasswordResetResponse>(ctx, 'AuthService',
          'StartPasswordReset', request, StartPasswordResetResponse());

  /// SignInWithPassword signs in with an e-mail and password. A wrong password, an unknown
  /// address and an address without a password all fail with REASON_INVALID_CREDENTIALS.
  $async.Future<SignInWithPasswordResponse> signInWithPassword(
          $pb.ClientContext? ctx, SignInWithPasswordRequest request) =>
      _client.invoke<SignInWithPasswordResponse>(ctx, 'AuthService',
          'SignInWithPassword', request, SignInWithPasswordResponse());

  /// SetPassword sets the caller's password and ends the caller's other sessions. It needs a recent
  /// sign-in.
  $async.Future<SetPasswordResponse> setPassword(
          $pb.ClientContext? ctx, SetPasswordRequest request) =>
      _client.invoke<SetPasswordResponse>(
          ctx, 'AuthService', 'SetPassword', request, SetPasswordResponse());
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

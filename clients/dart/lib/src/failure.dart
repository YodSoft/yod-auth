import 'package:connectrpc/connect.dart';

import 'gen/yodauth/v1/auth.pb.dart';

const _failureType = 'yodauth.v1.Failure';

/// The typed failure behind an error thrown by a call, or null when the error carries none (a
/// network failure, a server that is not yod-auth). Branch on [Failure.reason], never on the
/// message.
Failure? failureOf(Object error) {
  if (error is! ConnectException) return null;
  for (final d in error.details) {
    if (d.type == _failureType) {
      try {
        return Failure.fromBuffer(d.value);
      } on Object {
        return null;
      }
    }
  }
  return null;
}

/// The failure reason of an error, or [Failure_Reason.REASON_UNSPECIFIED].
Failure_Reason reasonOf(Object error) =>
    failureOf(error)?.reason ?? Failure_Reason.REASON_UNSPECIFIED;

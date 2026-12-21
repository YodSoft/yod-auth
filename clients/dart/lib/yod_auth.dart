/// Dart client for yod-auth: e-mail link sign-in and session handling over ConnectRPC.
///
/// It has no widgets and no user-facing text: it returns typed results and failure reasons, and
/// the app words them.
library;

export 'src/client.dart';
export 'src/failure.dart';
export 'src/http_client.dart';
export 'src/link.dart';
export 'src/session_store.dart';
export 'src/gen/yodauth/v1/auth.pb.dart';
export 'src/gen/yodauth/v1/auth.pbenum.dart';
export 'src/gen/yodauth/v1/auth.connect.client.dart';

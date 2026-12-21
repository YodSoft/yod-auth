import 'dart:io' as io;

import 'package:connectrpc/connect.dart';
import 'package:connectrpc/io.dart' as connect_io;

/// The HTTP client yod-auth needs on this platform. On Android, iOS and desktop it is a plain
/// `dart:io` client; the session travels as a bearer token.
HttpClient yodAuthHttpClient() => connect_io.createHttpClient(io.HttpClient());

import 'package:connectrpc/connect.dart';
import 'package:connectrpc/web.dart' as connect_web;

/// The HTTP client yod-auth needs on this platform. On the web it sends credentials to the API
/// origin: Connect's default (`same-origin`) never sends the session cookie to an API on another
/// origin, so sign-in would pass in development and fail in production.
HttpClient yodAuthHttpClient() =>
    connect_web.createHttpClient(credentials: 'include');

import 'package:connectrpc/connect.dart';

/// Where the session token lives on the device.
///
/// On the web the server keeps the session in an HttpOnly cookie and the token never reaches
/// Dart: use [CookieSessionStore]. On Android and iOS keep it in the platform keystore, for
/// example with `flutter_secure_storage`:
///
/// ```dart
/// class SecureSessionStore implements SessionStore {
///   SecureSessionStore(this._storage);
///   final FlutterSecureStorage _storage;
///   static const _key = 'yod_auth_session';
///   @override
///   Future<String?> read() => _storage.read(key: _key);
///   @override
///   Future<void> write(String token) => _storage.write(key: _key, value: token);
///   @override
///   Future<void> clear() => _storage.delete(key: _key);
/// }
/// ```
abstract interface class SessionStore {
  Future<String?> read();
  Future<void> write(String token);
  Future<void> clear();
}

/// For browsers: the cookie is the store, so there is nothing to keep.
final class CookieSessionStore implements SessionStore {
  const CookieSessionStore();

  @override
  Future<String?> read() async => null;

  @override
  Future<void> write(String token) async {
    // The server never hands a browser a token; receiving one means the app is misconfigured,
    // and keeping it in Dart memory would expose it to scripts.
    throw StateError('a browser client received a session token');
  }

  @override
  Future<void> clear() async {}
}

/// Keeps the token in memory only, for tests and command-line tools.
final class MemorySessionStore implements SessionStore {
  MemorySessionStore([this._token]);

  String? _token;

  @override
  Future<String?> read() async => _token;

  @override
  Future<void> write(String token) async => _token = token;

  @override
  Future<void> clear() async => _token = null;
}

/// An interceptor that sends the stored token as `Authorization: Bearer`. Add it to the transport
/// of every service that needs the signed-in person, not only the AuthService.
Interceptor bearerInterceptor(SessionStore store) {
  return <I extends Object, O extends Object>(AnyFn<I, O> next) {
    return (request) async {
      final token = await store.read();
      if (token != null && token.isNotEmpty) {
        request.headers['authorization'] = 'Bearer $token';
      }
      return next(request);
    };
  };
}

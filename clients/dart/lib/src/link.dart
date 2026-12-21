/// Reads the code from a sign-in link such as `https://app.example.com/auth/link#code=exl_…`.
///
/// The code travels in the fragment so that it never reaches a server log or a `Referer`. Read it
/// on a page that shows a button, and redeem only when the person presses it: mail scanners open
/// links before people do, and a redemption on page load would spend the code for the scanner.
///
/// Returns null when the link carries no code.
String? linkCode(Uri link) {
  final fragment = link.fragment;
  if (fragment.isEmpty) return null;
  final Map<String, String> params;
  try {
    params = Uri.splitQueryString(fragment);
  } on FormatException {
    return null;
  }
  final code = params['code'];
  return (code == null || code.isEmpty) ? null : code;
}

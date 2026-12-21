# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## Unreleased

- Design draft (`docs/DESIGN.md`), revised after a security review: assistant tokens refused
  outside the MCP endpoint, an exported CORS handler, atomic refresh rotation, e-mail linking only
  where the provider vouches for the address, purpose fixed per entry point, short codes beside
  links, `RevokeAll` over sessions and grants, required `ClientIP`, and a reference `pgstore`.
- Contribution rules (`CLAUDE.md`), security policy (`SECURITY.md`) and README.

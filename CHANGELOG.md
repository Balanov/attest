# Changelog

## 0.1.0 — 2026-11-27

First release. Independent Go implementation of the PACT wire format.

- Canonical JSON: sorted keys, no insignificant whitespace, UTF-8, integers without a fractional
  part, exponents without a leading zero. Byte-compatible with the reference implementation.
- SHA-256 content digests and optional HMAC-SHA256 consent signatures, verified in constant time.
- Fail-closed verification of trails: 18 stable rejection codes.
- Policy file support: amount limit, currency, allowlisted merchants, required steps, consent
  secret.
- `attest verify` and `attest vectors` commands. Exit codes 0, 1 and 2.
- Runs the five reference vectors published with PACT, unmodified.
- Standard library only. No third-party dependencies.

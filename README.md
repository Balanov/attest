<div align="center">
  <img src="docs/readme/hero.png" alt="ATTEST: read, recompute, chain, verdict - an offline verifier for PACT trails" width="100%">
</div>

<div align="center">
  <h1>ATTEST</h1>
  <p><strong>Offline verifier for PACT agent payment trails.</strong></p>
  <p>one static binary · zero dependencies · fail-closed · no network</p>
  <p>
    <a href="#run">Run</a> ·
    <a href="#what-it-checks">What it checks</a> ·
    <a href="#conformance">Conformance</a> ·
    <a href="#why-go">Why a second implementation</a> ·
    <a href="https://github.com/Balanov/pact">PACT format</a> ·
    <a href="README_RU.md">Русский</a>
  </p>
</div>

<div align="center">
  <p><strong>A receipt is not proof. The chain is.</strong></p>
</div>

A PACT trail claims: this offer was quoted, this offer was consented to, this commit happened
once, and this receipt settles exactly that commit. `attest` checks the claim, offline, in
milliseconds, and refuses anything it cannot prove.

It is an **independent implementation** of the [PACT](https://github.com/Balanov/pact) wire
format: no JavaScript, no runtime, no network, no account. One binary, one file, one answer.

## Run

```bash
go install github.com/Balanov/attest/cmd/attest@latest

attest verify trail.json
attest verify trail.json --policy policy.json --json
attest vectors
```

Exit codes: `0` verified, `1` rejected, `2` usage error. There is no third state — an
unreadable trail, an unknown step kind and a violated policy are all rejections.

## What it checks

Every rejection has a stable code, so a verifier's answer can be logged and asserted on:

| Code | Meaning |
|---|---|
| `empty_trail` | the trail has no steps |
| `unknown_step_kind` | a step is not offer, consent, commit or receipt |
| `digest_mismatch` | a step does not hash to its own digest |
| `chain_break` | `prev_digest` does not match the previous step |
| `missing_consent` | a commit exists without a consent |
| `consent_not_bound_to_offer` | the consent approves a different offer |
| `receipt_without_commit` | a receipt exists without a commit |
| `receipt_not_bound_to_commit` | the receipt settles a different commit |
| `amount_mismatch` | the settled amount differs from the quoted total |
| `currency_mismatch` | receipt and offer disagree on currency |
| `missing_idempotency_key` | a commit carries no idempotency key |
| `idempotency_reuse` | an idempotency key appears twice |
| `offer_expired` | the offer expired before verification |
| `consent_signature_invalid` | the consent signature does not verify |
| `policy_max_amount` | the quoted total exceeds the policy limit |
| `policy_currency` | the offer currency is not allowed |
| `policy_merchant_not_allowed` | the merchant is not allowed |
| `policy_missing_step` | a step required by policy is absent |

Policy comes from the verifier, never from the trail. A trail cannot grant itself permission.

## Conformance

`vectors/` holds the reference vectors published with [PACT](https://github.com/Balanov/pact) — one
valid trail and four rejected ones. This implementation runs them unmodified:

```bash
attest vectors
```

The vectors are the definition of conformance, not examples of it. If your implementation disagrees
with them, your implementation is wrong.

```text
ok   valid
ok   expired
ok   tampered
ok   no-consent
ok   policy-violation
5 vectors, 0 failed
```

## Why a second implementation

A format that only one implementation reads is a private protocol. PACT is deliberately small —
canonical JSON, SHA-256, four steps — and this repository exists to prove that it is portable.

The hard part of a content-addressed format is not the hashing. It is agreeing on the bytes.
Canonical JSON has to be spelled out exactly: sorted keys, no whitespace, UTF-8, integers
without a fractional part, exponents without a leading zero. Two implementations that differ in
one of those rules produce different digests and silently reject each other's trails.

So this port is not decoration. It is the test: two independent code bases, in two languages,
agreeing byte for byte on the same documents.

## Boundaries

`attest` proves that a record is internally consistent and permitted. It does not prove that
money moved, that a human approved anything, or that goods were delivered.

- A receipt is **not** proof of settlement.
- A `provider_assertion` is a reference to evidence held elsewhere, not that evidence.
- A digest binds content, **not a person**.
- A signature authenticates content, **not a human**.

Do not use a `VERIFIED` verdict as evidence of a physical outcome.

## Related

- [PACT](https://github.com/Balanov/pact) — the wire format, the reference CLI and the vectors.

- [pact-conformance](https://github.com/Balanov/pact-conformance) — a GitHub Action that verifies a payment trail in CI and ships a badge.
- [awesome-pact](https://github.com/Balanov/awesome-pact) — implementations, merchants, adapters and writing about verifiable agent payments. Add yours in one line.
- [LATCH](https://github.com/Balanov/latch) — the same four-step shape for calls that move no money.
- [verdict](https://github.com/Balanov/verdict) — semantic verification for agent tool calls.

## License

MIT. See [LICENSE](LICENSE). Contributions: [CONTRIBUTING.md](CONTRIBUTING.md).

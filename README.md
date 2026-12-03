<div align="center">
  <img src="docs/readme/hero.png" alt="ATTEST: read, recompute, chain, verdict - an offline verifier for PACT trails" width="100%">
  <p><a href="https://github.com/Balanov/attest/actions/workflows/ci.yml"><img src="https://github.com/Balanov/attest/actions/workflows/ci.yml/badge.svg" alt="CI"></a> <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT license"></a> <a href="https://github.com/Balanov/attest"><img src="https://img.shields.io/github/stars/Balanov/attest?style=flat-square&label=stars" alt="Stars"></a></p>
  <p><strong>The verifier for PACT payment trails.</strong></p>
  <p>one static binary · standard library only · offline · fail-closed · MIT</p>
  <p>
    <a href="#run">Run</a> ·
    <a href="#exit-codes">Exit codes</a> ·
    <a href="#conformance">Conformance</a> ·
    <a href="#boundaries">Boundaries</a> ·
    <a href="README_RU.md">Русский</a>
  </p>
</div>

**The problem.** A payment trail is a claim until somebody checks it, and the checker is usually the same code that wrote it.

**What you get.**

- Reads a trail and answers VERIFIED, or names the exact reason it was rejected.
- Offline: no network, no keys, one static binary, standard library only.
- Runs the reference vectors unmodified - the same files the format publishes.
- Independent of the reference implementation - a second opinion, not a copy.
- Meant for CI: one exit code, no output parsing.
- Agrees with the PACT schema and its rejection codes.


A PACT trail is a claim: this quote was consented to, this commit happened once, this receipt
settles it. `attest` checks the claim offline and answers with a verdict or a list of rejection
codes.

It is an independent implementation on purpose. A format with one implementation is a private
protocol. This one is the second, in a different language, and it agrees with the reference byte for
byte on the canonical encoding.

PACT here means Protocol for Agent-initiated Commerce Transactions - the format in [github.com/Balanov/pact](https://github.com/Balanov/pact), not the unrelated PACT by openpactprotocol.

## Run

```bash
go install github.com/Balanov/attest/cmd/attest@latest

attest verify trail.json
attest verify trail.json --policy policy.json --json
attest vectors --dir vectors/
```

Or build it yourself:

```bash
git clone https://github.com/Balanov/attest
cd attest
make build
./attest verify ../pact/examples/trail.json
```

No dependencies beyond the Go standard library. No network calls. No configuration, no account, no
telemetry.

## What it checks

Digest integrity, chain continuity, consent binding, commit idempotency, receipt binding, amount
and currency agreement, offer expiry, consent signature, and the policy limits you supply.

Eighteen rejection codes, the same names the reference implementation uses. A verifier that
answers with different codes is not interoperable, so the codes are part of the contract.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | verified |
| 1 | rejected, the codes are printed |
| 2 | usage error, bad arguments or unreadable file |

## Conformance

```bash
attest vectors --dir vectors/
```

The vectors live in [Balanov/pact](https://github.com/Balanov/pact/tree/main/vectors): one valid
trail and four that must be rejected. This implementation runs them unmodified and passes.

A port in another language is wanted. [attest#1](https://github.com/Balanov/attest/issues/1) has the
details.

## Boundaries

- It proves the trail is internally consistent and permitted. It does not prove that money moved,
  that a human approved anything, or that goods were delivered.
- A digest binds content, not a person.
- A receipt is not proof of settlement.
- Policy comes from the caller, never from the trail.
- It fails closed: malformed input, unknown step kind, missing digest or policy violation all
  reject. There is no lenient mode.

## Related

- [PACT](https://github.com/Balanov/pact) - the format, the spec and the vectors.
- [pact-store](https://github.com/Balanov/pact-store) - a reference merchant.
- [pact-conformance](https://github.com/Balanov/pact-conformance) - the same check as a GitHub Action.

## Related projects

- [verdict](https://github.com/Balanov/verdict) - a local semantic verifier for agent tool calls.
- [latch](https://github.com/Balanov/latch) - one tiny HTTPS contract between any agent and any service.
- [priemka](https://github.com/Balanov/priemka) - acceptance gates for AI systems before production.
- [held](https://github.com/Balanov/held) - held-out measurement for claimed AI and robot improvements.

- [balanov.pro](https://balanov.pro/ai-agent-platform/) - the wider ecosystem: practical pages on AI agents, contracts and verification (in Russian).

## License

MIT. See [LICENSE](LICENSE). Contributions: [CONTRIBUTING.md](CONTRIBUTING.md).

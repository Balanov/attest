# Contributing to ATTEST

ATTEST is an independent implementation of the [PACT](https://github.com/Balanov/pact) wire format.
Contributions that make the verifier more portable, faster or easier to audit are welcome.

## What helps most

1. **A port to another language.** Implement the same verifier elsewhere, run it against
   `vectors/`, and open a pull request adding the port or a link to it.
2. **A vector that catches a real defect.** Add a trail under `vectors/` that every verifier must
   reject, with a note on which rule it exercises.
3. **A clearer rejection.** If a rule is ambiguous, propose wording that two implementations read
   the same way.

## What does not help

- Third-party dependencies.
- Changes to the canonical encoding.
- A warning channel, a partial-accept mode or a lenient mode.
- Benchmarks without a command that reproduces them.

## Pull requests

```bash
go test ./...
go vet ./...
go run ./cmd/attest vectors
```

Keep the diff focused. Describe the behaviour change and the conformance impact.

## License

MIT applies to every file here.

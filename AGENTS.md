# ATTEST contributor contract

## Commands

- Run tests: `go test ./...`
- Run the vectors: `go run ./cmd/attest vectors`
- Vet: `go vet ./...`
- Build a static binary: `make build`

## Engineering rules

- Standard library only. No third-party dependencies, ever.
- The canonical encoding must stay byte-compatible with the PACT reference implementation.
  If a change makes the digests differ, it is a breaking change to the wire format, not to this
  repository.
- Verification fails closed. Never add a warning channel and never downgrade a rejection.
- Rejection codes are a public contract. Do not rename or reuse them.
- Never claim a verdict proves money moved, goods shipped or a human approved anything.
- Never fabricate benchmark or conformance results. Every number in the README comes from a
  command in this repository.

## Pull requests

Run `go test ./...`, `go vet ./...` and `go run ./cmd/attest vectors` before submitting.
Security reports follow `SECURITY.md`, not public issues. MIT applies without a CLA.

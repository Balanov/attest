# Security policy

## Reporting

Report a vulnerability privately through GitHub's security advisory form for this repository.
Do not open a public issue for an unfixed vulnerability.

## Threat model

ATTEST reads local files and writes to standard output. It opens no network connection, loads no
plugins and executes nothing from the trail it verifies. A malicious trail must not be able to make
the verifier do anything except print a verdict.

## Known boundaries

- ATTEST proves that a record is internally consistent and permitted.
- It does not authenticate the human payer.
- It does not move money and does not prove settlement.
- A `provider_assertion` is a reference to evidence held elsewhere.

## Guidance

- Treat an unknown step kind as a rejection, never as a pass.
- Reject on malformed input, a missing digest or a policy violation.
- Do not "repair" a broken chain.
- Keep the standard library only: a dependency is a supply-chain surface.

# Architecture

ATTEST is four packages and no dependencies.

```text
cmd/attest        thin wrapper: os.Exit(cli.Run(...))
internal/cli      argument handling, policy loading, output
internal/pact     canonical encoding, digests, trail model, verification rules
vectors/          reference vectors published with the PACT format
```

## The canonical encoding

Every digest is SHA-256 over a canonical JSON rendering:

1. object keys sorted lexicographically;
2. no insignificant whitespace;
3. arrays keep their order;
4. null members are preserved;
5. UTF-8 bytes.

Numbers follow the JSON.stringify rules: an integral value prints without a fractional part, and
an exponent prints without a leading zero. Both details matter — they are the difference between
a compatible port and a silently incompatible one.

```go
digest = "sha256:" + hex(SHA-256(canonical_json(step_body)))
```

`step_body` is the step without its own digest field and without `prev_digest`. Binding fields
(`offer_digest` inside a consent) are content and stay inside the body.

## Verification

Verification is a single pass over the steps plus a small number of cross-step checks. It collects
problems rather than stopping at the first one, so a caller sees every reason a trail was rejected.
The verdict is ok only when the problem list is empty.

```go
verdict := pact.Verify(trail, policy, time.Now())
if !verdict.OK {
    // reject
}
```

The policy is supplied by the caller. A trail cannot widen its own permissions, and the verifier
never reaches the network to ask somebody else what it should think.

## Portability

The port exists to be compared. The reference vectors are the shared contract: the same five
trails, produced by the JavaScript implementation, must produce the same verdicts here. Any
divergence is a defect in one of the two, and the vectors say which.

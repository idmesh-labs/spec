# Conformance vectors

Language-neutral JSON fixtures shared by every SDK and the authority.

## Layout

```
vectors/
  token-validation.json   # verify_token cases for SDKs
  envelope-signing.json   # canonicalization and JWS cases
  event-chain.json        # hash chain and gap detection
```

## Format

```json
{
  "name": "reject-expired-token",
  "kind": "token_validation",
  "input": { "token": "...", "now": 1766000000, "audience": "s2.corp" },
  "expect": { "valid": false, "error": "token_expired" }
}
```

- `name` is unique per file.
- `input` is passed to the SDK's public verification function.
- `expect` is the exact outcome: `valid` plus either `claims` or `error`.
- Vectors must be deterministic: fixed keys, fixed clock, no network.

## Rules

- A new vector requires an update in all SDKs of the same release train.
- Fixture keys are public test keys and are clearly marked as such.
- The authority also runs the vectors where applicable.

## Running

Each SDK documents its runner in its README; the intended interface is:

```sh
idmesh-conformance --vectors ./vectors
```

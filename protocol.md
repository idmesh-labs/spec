# Protocol map

The narrative specification is in the parent repository at
`docs/protocol.md`, `docs/transport.md` and `docs/trust-model.md`. This file
records what lives where in this repository.

## HTTP API

- `openapi/node.yaml` - node metadata, OIDC discovery, WebFinger, health.
- `openapi/auth.yaml` - authorization code + PKCE, device flow, token exchange,
  refresh, revoke, userinfo, logout.
- `openapi/federation.yaml` - event pull/push, WebSocket upgrade, account links,
  revocation bundles, peer join, key distribution.
- `openapi/admin.yaml` - administrative operations, always behind an admin
  credential and (recommended) MFA.

## Async messages

OpenAPI describes the HTTP handshake only. WebSocket envelopes are defined as
JSON schemas here:

```
{
  "v": 1,
  "kind": "event" | "ack" | "ping" | "pong" | "hello" | "error",
  "from": "idm:s1.corp",
  "to": "idm:s2.corp",
  "msg_id": "01J...",
  "sent_at": "RFC3339",
  "payload": {},
  "sig": "base64url"
}
```

Rules:

- `sig` is a JWS over the RFC 8785 canonical form of the envelope without `sig`.
- `msg_id` is unique; duplicates are ignored.
- `ack` references the accepted `msg_id` or event `seq`.
- Unknown `kind` values are ignored with an `error` reply, never a crash.

## Conformance

`conformance/` holds JSON vectors:

```json
{
  "name": "reject-expired-token",
  "input": { "token": "...", "now": 1766000000, "audience": "s2.corp" },
  "expect": { "valid": false, "error": "token_expired" }
}
```

Every SDK runs the same vectors in CI. Adding a vector requires updating all
SDKs in the same release train.

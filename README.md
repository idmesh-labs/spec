# idmesh-spec

The machine-readable contract of the idmesh federation.

- `openapi/` - OpenAPI 3.1 documents for the authority HTTP API.
- `conformance/` - language-neutral JSON vectors every SDK must pass.
- `protocol.md` - a short map of the documents and versioning rules.

This repository contains no implementation. The authority lives in
`idmesh-authority`; SDKs live in `idmesh-sdk-*`.

## Documents

| File | Covers |
| --- | --- |
| `openapi/node.yaml` | Discovery, `.well-known`, health and readiness |
| `openapi/auth.yaml` | OAuth2/OIDC login, token, device, revocation, userinfo |
| `openapi/federation.yaml` | Event log sync, WebSocket stream, links, peer join, keys |
| `openapi/admin.yaml` | Users, clients, peers, trust bundle, plugins, audit |

## Versioning

- URLs carry the major version (`/federation/v1/...`).
- Additive fields are allowed; clients ignore unknown fields.
- Breaking changes require a new major URL and a new conformance corpus.

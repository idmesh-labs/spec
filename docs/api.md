# API reference

Four OpenAPI 3.1 documents, one WebSocket schema and one conformance corpus.
All documents are validated YAML and use the same error envelope.

## node.yaml

Discovery and health.

| Method | Path | Returns |
| --- | --- | --- |
| GET | `/.well-known/identity-node.json` | `NodeMetadata`: node id, display name, signing keys, encryption keys, endpoints, max staleness |
| GET | `/.well-known/openid-configuration` | OIDC configuration |
| GET | `/.well-known/webfinger?resource=acct:` | WebFinger links |
| GET | `/healthz` | `ok` |
| GET | `/readyz` | Storage and config readiness |

## auth.yaml

OAuth 2.1 / OIDC profile.

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/oauth/authorize` | code + PKCE S256, state, nonce, acr_values |
| POST | `/oauth/login` | browser form (HTML) |
| POST | `/oauth/magic` | always the same answer (no account enumeration) |
| GET | `/oauth/magic/verify` | redirect with code and state |
| GET/POST | `/oauth/consent` | session-bound approval |
| POST | `/oauth/token` | `authorization_code`, `refresh_token`, device, token exchange |
| POST | `/oauth/device_authorization` | RFC 8628 |
| GET | `/oauth/jwks.json` | Ed25519 public keys |
| POST | `/oauth/revoke` | RFC 7009 |
| GET | `/userinfo` | bearer token claims |
| POST | `/oauth/logout` | authority session logout |

Token response: `access_token`, `token_type`, `expires_in`, `refresh_token`,
`id_token`, `scope`. Errors: `error`, `error_description`, `trace_id`.

## federation.yaml

Peer-to-peer synchronization, authenticated with peer tokens.

| Method | Path | Scope |
| --- | --- | --- |
| GET | `/federation/v1/events` | `events:read` |
| POST | `/federation/v1/events` | `events:write` |
| GET | `/federation/v1/stream` | `events:read`, `events:write` (WS upgrade) |
| GET/POST | `/federation/v1/links` | `links:read`, `links:write` |
| GET | `/federation/v1/revocations` | `events:read` |
| GET | `/federation/v1/keys` | `keys:read` |
| POST | `/federation/v1/peer/join` | invitation |

Events carry `seq`, `prev`, `type`, `issuer`, `iat`, `payload` and `sig`.
The receiver checks the issuer namespace and the hash chain.

## admin.yaml

Administrative operations, always behind an admin credential.

`users` (list/create/read/update/disable), `clients`, `peers` (including token
rotation), `trust-bundle`, `plugins`, `audit`.

## schemas/ws-envelope.json

JSON Schema for `hello`, `event`, `ack`, `ping`, `pong` and `error` messages
on the WebSocket stream.

## conformance/vectors/token-validation.json

Generated corpus (fixed public test key) with 10 cases: valid, expired, wrong
audience, wrong issuer, not yet valid, missing exp, tampered payload, unknown
kid, unsupported algorithm, issued in the future. Runners exist in all four
SDKs.

## Versioning

URLs carry the major version (`/federation/v1/...`); additive fields are
allowed; breaking changes require a new major URL and a new corpus.

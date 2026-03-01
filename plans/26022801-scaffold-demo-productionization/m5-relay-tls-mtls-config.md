# M5 Relay TLS and mTLS Configuration

Date: 2026-02-28
Milestone: `M5` (step 54)

## Environment variables

Defined in `apps/relay/.env.example`:

- `RELAY_TLS_CERT_FILE`: server certificate PEM path.
- `RELAY_TLS_KEY_FILE`: server key PEM path.
- `RELAY_TLS_CLIENT_CA_FILE`: client CA PEM path for client certificate verification.
- `RELAY_TLS_REQUIRE_CLIENT_CERT`: `true|false` toggle for mandatory client cert.
- `RELAY_TLS_RELOAD_INTERVAL`: reload cadence for keypair and client CA.

## Modes

- TLS disabled: leave cert/key empty; relay listens cleartext.
- TLS enabled, no mTLS: set cert/key, leave `RELAY_TLS_CLIENT_CA_FILE` empty.
- TLS enabled, optional client cert verify: set cert/key + CA and `RELAY_TLS_REQUIRE_CLIENT_CERT=false`.
- TLS enabled, strict mTLS: set cert/key + CA and `RELAY_TLS_REQUIRE_CLIENT_CERT=true`.

## Validation and fail-fast behavior

Validated in `apps/relay/internal/relay/config.go`:

- Cert and key must both be set together.
- `RELAY_TLS_REQUIRE_CLIENT_CERT=true` requires `RELAY_TLS_CLIENT_CA_FILE`.
- `RELAY_TLS_RELOAD_INTERVAL` must be positive when TLS is enabled.
- Invalid cert/key/CA files fail service construction.

## Runtime reload behavior

- TLS state is managed by `tlsReloader` in `apps/relay/internal/relay/tls.go`.
- Listener uses dynamic certificate lookup (`GetCertificate`/`GetConfigForClient`).
- Reload loop updates cert and CA in memory without process restart.
- Reload failures increment `relay_tls_reload_errors_total`.

## Security notes

- Minimum TLS version is `TLS1.2`.
- In strict mTLS mode, clients without valid client cert are rejected during handshake.
- No secret material is logged by design in relay TLS paths.

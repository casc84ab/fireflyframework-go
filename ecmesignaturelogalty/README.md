# `ecmesignaturelogalty`

> **Tier:** Adapter · **Status:** Stub (port-asserting) · **Backing tech:** Logalty — EU qualified e-signature, OAuth2 client_credentials

## Overview

`ecmesignaturelogalty` is the placeholder `ecm.ESignatureProvider` adapter for Logalty — EU qualified e-signature, OAuth2 client_credentials.
The package and types are declared, the port assertion compiles, and
sentinel-error smoke tests guard the wire shape — but the SaaS / cloud
SDK integration is **not yet wired**. Every method returns
`ErrNotImplemented`.

```go
var ErrNotImplemented = errors.New("firefly/ecmesignaturelogalty: not yet implemented")
```

## Why ship a stub?

* The framework's tier diagram stays correct (no missing module).
* The port boundary stays locked — when the real implementation lands
  in v26.06, no consuming code needs to change.
* The wire contract is exercised end-to-end before the integration
  ships, via the smoke tests that assert the sentinel return.

## Configuration

```go
type Config struct {
    // Fields cover every wiring variable the production adapter needs.
    // See `adapter.go` for the full set.
}
```

## Roadmap

The real implementation is scheduled for **v26.06.x** — see
[`docs/AUDIT.md` § Roadmap](../docs/AUDIT.md) for sequencing.

## Testing

```bash
cd ecmesignaturelogalty
go test ./...
```

Smoke tests assert (a) compile-time port satisfaction
(`var _ ecm.ESignatureProvider = New(Config{})`) and (b) every method returns
`ErrNotImplemented`. Once the production adapter ships, these
tests are deleted in favour of integration tests against a real
provider container / mock server.

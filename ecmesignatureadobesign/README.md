# `ecmesignatureadobesign`

> **Tier:** Adapter · **Status:** Stub (port-asserting) · **Backing tech:** Adobe Sign — OAuth2 refresh-token + REST v6

## Overview

`ecmesignatureadobesign` is the placeholder `ecm.ESignatureProvider` adapter for Adobe Sign — OAuth2 refresh-token + REST v6.
The package and types are declared, the port assertion compiles, and
sentinel-error smoke tests guard the wire shape — but the SaaS / cloud
SDK integration is **not yet wired**. Every method returns
`ErrNotImplemented`.

```go
var ErrNotImplemented = errors.New("firefly/ecmesignatureadobesign: not yet implemented")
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
cd ecmesignatureadobesign
go test ./...
```

Smoke tests assert (a) compile-time port satisfaction
(`var _ ecm.ESignatureProvider = New(Config{})`) and (b) every method returns
`ErrNotImplemented`. Once the production adapter ships, these
tests are deleted in favour of integration tests against a real
provider container / mock server.

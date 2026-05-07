# `tests`

> **Tier:** Tests · **Status:** Full · **Java original:** `firefly-it` (integration tests) · **.NET project:** `tests/FireflyFramework.Tests/`

## Overview

`tests` holds the framework's **cross-module integration tests** — the
suite that proves several modules compose end-to-end:

| Test                                | What it exercises                                                      |
|-------------------------------------|------------------------------------------------------------------------|
| `TestEndToEndCommandToCallback`     | startercore + cqrs + callbacks (HMAC-signed delivery + audit)          |
| `TestWebhookIngestionRoundTrip`     | webhooks/core + webhooks/web (Stripe-style HMAC validation + processor) |
| `TestSagaRollsBackOnFailure`        | orchestration.Saga compensation rollback in reverse order              |

Per-module unit tests live alongside their sources as `_test.go` files
(Go idiom). This package is reserved for tests that span three or more
modules.

## Run

```bash
cd tests
go test -race ./...
```

The suite has no external dependencies — every collaborator is wired
in-memory (httptest server for the receiver, in-memory broker, in-memory
DLQ, in-memory callback store).

## Adding a new integration test

* The test must exercise at least **three** modules (otherwise it
  belongs in the originating module's `_test.go`).
* Prefer `httptest.NewServer` for HTTP collaborators — faster boot
  than spinning up a real `lifecycle.Application`.
* Use `testkit.SignHMAC` / `testkit.SignStripe` for signature
  generation — the wire shape is guaranteed identical to the
  framework's validators.

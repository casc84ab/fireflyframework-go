# Changelog

All notable changes to the Go port of Firefly Framework.

## 26.05.01 — 2026-05-07

First public release. Adds per-module documentation matching the
.NET sibling's depth (overview, mental model, public surface, quick
start) for every one of the 52 modules; full GoDoc-grade comments on
every exported symbol; `Directory.Build.props`-style canonical version
through `Makefile.VERSION` + `kernel.Version`. The repository is now
hosted at <https://github.com/fireflyframework/fireflyframework-go>.

### Added

- Per-module `README.md` for every framework module + sub-package,
  cross-linked from `MODULES.md` and the root `README.md`. Each
  README documents the public surface, design rationale, mental
  model, and a runnable quick-start snippet.
- Comprehensive GoDoc-style comments on every exported function,
  type, method, constant, and variable. `go doc` against any module
  yields a complete reference page.

### Changed

- `kernel.Version` bumped to `"26.05.01"` to match the May calendar
  release of the platform.
- README modules diagram and tier counts updated to reflect the
  v26.04.02 Spring-parity additions.

## 26.04.02 — 2026-05-07

Adds the Spring-Boot-equivalent infrastructure modules previously
covered only on the JVM and Python (PyFly) ports — typed
configuration, application lifecycle, actuator endpoints, scheduling,
resilience patterns, HTTP-layer security, SQL migrations, OpenAPI
generation, i18n, SSE streaming, transactional helpers, and a shared
testing toolkit. The Orders sample now wires `lifecycle.Application`
and `actuator.Mount` to demonstrate the full management surface.

### Added (12 new modules)

- `config` — typed YAML / env / flag binding with profile selection
- `lifecycle` — `Application.Run(ctx)` orchestrator with signal trap + drain
- `actuator` — `/actuator/{health,info,metrics,env,goroutines,version}` endpoints
- `scheduling` — Cron + FixedRate + FixedDelay task runner
- `resilience` — CircuitBreaker, RateLimiter, Bulkhead, Timeout, [Chain]
- `security` — `Authentication` ctx, `BearerMiddleware`, path-pattern `FilterChain`
- `migrations` — Flyway-style versioned `V{n}__{desc}.sql` runner
- `openapi` — OpenAPI 3.1 generator + Swagger-UI shim
- `i18n` — locale-aware message bundles + `Accept-Language` resolver
- `sse` — Server-Sent Events writer with heartbeat + Last-Event-Id
- `transactional` — context-bound `WithTx(ctx, fn)` over `database/sql`
- `testkit` — HMAC signers, SpyBroker, JSON test helpers

### Changed

- `startercore.New` now wires `actuator.Registry`, `scheduling.Scheduler`,
  and adds a default cache health indicator. New helpers:
  `Core.ActuatorHandler(...)`, `Core.NewApplication()`.
- `samples/orders/web` now binds the public API on `:8080` and the
  management endpoints on `:8081`, runs under
  `lifecycle.Application.Run`, and is signal-aware.

### Quality bar (sweep 2026-05-07)

- 52 / 52 modules build green (`go build ./...`)
- 52 / 52 modules pass `go test ./...`
- 52 / 52 modules pass `go test -race ./...`
- 0 `go vet` issues; `gofmt -l .` clean
- New cross-module integration tests cover actuator wiring + lifecycle
  drain semantics.

## 26.04.01 — 2026-05-07

Initial Go port of the Java/Spring Boot Firefly Framework, ported faithfully
from the .NET 10 port (`fireflyframework-dotnet/`). Targets Go 1.25+ with
modern Go conventions (stdlib `log/slog`, OpenTelemetry, `pgx/v5`,
`go-redis/v9`, `franz-go`, `amqp091-go`, `failsafe-go`).

### Added

- Foundational tier: `kernel`, `utils`, `validators`, `web`
- Platform tier: `cache`, `observability`, `data`, `cqrs`, `eda`,
  `eventsourcing`, `orchestration`, `ruleengine`, `plugins`
- Adapter tier: `client`, `configserver`, `idp`, `idpinternaldb`,
  `idpkeycloak` (port + Keycloak admin), `idpazuread`, `idpawscognito`,
  `ecm`, `ecmstorageaws`, `ecmstorageazure`, `ecmesignaturedocusign`,
  `ecmesignatureadobesign`, `ecmesignaturelogalty`, `notifications`,
  `notificationssendgrid`, `notificationsresend`, `notificationstwilio`,
  `notificationsfirebase`, `callbacks`, `webhooks`
- Starter tier: `startercore`, `starterapplication`, `starterdomain`,
  `starterdata`, `backoffice`
- Reference sample: `samples/orders` (5-package layout)
- Cross-module integration tests in `tests/`
- Documentation: `ARCHITECTURE.md`, `MODULES.md`, `MIGRATION-GUIDE.md`,
  `CONFIGURATION.md`, `SERVICE-SCAFFOLDING.md`, `AUDIT.md`

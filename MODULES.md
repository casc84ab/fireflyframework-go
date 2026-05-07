# Module index

> Top-level index of every module shipped in the Firefly Go workspace.
> Each module ships its own `README.md` describing its public surface,
> design rationale, and a runnable quick-start snippet — click the
> module name to open it.

## 01 — Foundational

| Module | What it provides |
|--------|------------------|
| [`kernel`](kernel/README.md) | RFC 7807 `ProblemDetail`, generic `Result[T]`, `Clock`, `FireflyError` hierarchy |
| [`utils`](utils/README.md) | `Try`, `Retry.Do`, slug, AES-256-GCM, templates |
| [`validators`](validators/README.md) | IBAN, BIC, Luhn, currency, phone, password, sort code, VAT, Spanish IDs |
| [`web`](web/README.md) | Problem renderer, correlation, idempotency, PII masking |
| [`config`](config/README.md) | Typed YAML+env+flag binding with profile selection |
| [`i18n`](i18n/README.md) | Locale-aware message bundles + Accept-Language picker |

## 02 — Platform

| Module | What it provides |
|--------|------------------|
| [`cache`](cache/README.md) | `Adapter` port + Memory / NoOp / Fallback + typed `Typed[T]` |
| [`observability`](observability/README.md) | `slog` + correlation, health composite, startup banner |
| [`data`](data/README.md) | Filter DSL, `Page[T]`, `Repository[T,K]` |
| [`cqrs`](cqrs/README.md) | Command + query bus with validation + caching middleware |
| [`eda`](eda/README.md) | Event envelope, Publisher/Subscriber, in-memory broker, Kafka/RabbitMQ scaffolds |
| [`eventsourcing`](eventsourcing/README.md) | AggregateRoot + EventStore + Snapshots + Projections |
| [`orchestration`](orchestration/README.md) | Saga, Workflow (DAG), TCC engines |
| [`ruleengine`](ruleengine/README.md) | YAML DSL → AST → evaluator (sub-packages: interfaces, models, core, web, sdk) |
| [`plugins`](plugins/README.md) | Lifecycle SPI + composite Registry |
| [`lifecycle`](lifecycle/README.md) | `Application.Run(ctx)` orchestrator with signal trap + drain |
| [`actuator`](actuator/README.md) | `/actuator/{health,info,metrics,env,goroutines,version}` |
| [`scheduling`](scheduling/README.md) | Cron + FixedRate + FixedDelay scheduler |
| [`resilience`](resilience/README.md) | CircuitBreaker, RateLimiter, Bulkhead, Timeout, Chain |
| [`security`](security/README.md) | `Authentication` ctx, `BearerMiddleware`, RBAC `FilterChain` |
| [`migrations`](migrations/README.md) | Versioned SQL migrations (`V001__init.sql`) |
| [`openapi`](openapi/README.md) | OpenAPI 3.1 generator + Swagger-UI shim |
| [`sse`](sse/README.md) | Server-Sent Events writer w/ heartbeat + Last-Event-Id |
| [`transactional`](transactional/README.md) | `WithTx(ctx, db, fn)` over `database/sql` |
| [`testkit`](testkit/README.md) | HMAC signers, SpyBroker, JSON test helpers |

## 03 — Adapters

### Service client + config server

| Module | What it provides |
|--------|------------------|
| [`client`](client/README.md) | REST builder with retry, problem decode, correlation propagation; SOAP/gRPC/WS scaffolds |
| [`configserver`](configserver/README.md) | Spring-Cloud-Config-compatible REST endpoint |

### Identity providers

| Module | Backing |
|--------|---------|
| [`idp`](idp/README.md) | Common `Adapter` port |
| [`idpinternaldb`](idpinternaldb/README.md) | Self-hosted (bcrypt + HS256 JWT) — **Full** |
| [`idpkeycloak`](idpkeycloak/README.md) | Keycloak OIDC + admin REST — Stub |
| [`idpazuread`](idpazuread/README.md) | Azure AD / Entra ID (MSAL + Microsoft Graph) — Stub |
| [`idpawscognito`](idpawscognito/README.md) | AWS Cognito — Stub |

### Enterprise content management

| Module | Backing |
|--------|---------|
| [`ecm`](ecm/README.md) | Adapter framework + LocalStore — **Full** |
| [`ecmstorageaws`](ecmstorageaws/README.md) | AWS S3 — Stub |
| [`ecmstorageazure`](ecmstorageazure/README.md) | Azure Blob Storage — Stub |
| [`ecmesignaturedocusign`](ecmesignaturedocusign/README.md) | DocuSign — Stub |
| [`ecmesignatureadobesign`](ecmesignatureadobesign/README.md) | Adobe Sign — Stub |
| [`ecmesignaturelogalty`](ecmesignaturelogalty/README.md) | Logalty — Stub |

### Notifications

| Module | Channel |
|--------|---------|
| [`notifications`](notifications/README.md) | Dispatcher + MemoryChannel — **Full** |
| [`notificationssendgrid`](notificationssendgrid/README.md) | SendGrid (email) — Stub |
| [`notificationsresend`](notificationsresend/README.md) | Resend (email) — Stub |
| [`notificationstwilio`](notificationstwilio/README.md) | Twilio (SMS) — Stub |
| [`notificationsfirebase`](notificationsfirebase/README.md) | Firebase (push) — Stub |

### Webhooks (outbound + inbound)

| Module | What it provides |
|--------|------------------|
| [`callbacks`](callbacks/README.md) | Outbound webhook subsystem (HMAC dispatcher + audit + REST admin + SDK) |
| [`webhooks`](webhooks/README.md) | Inbound ingestion (Stripe / GitHub / Twilio / generic HMAC validators + DLQ + SDK) |

## 04 — Starters

| Module | What it bundles |
|--------|------------------|
| [`startercore`](startercore/README.md) | web + cache + observability + eda + cqrs + actuator + lifecycle + scheduling |
| [`starterapplication`](starterapplication/README.md) | startercore + plugins.Registry |
| [`starterdomain`](starterdomain/README.md) | startercore + in-memory event-sourcing stores |
| [`starterdata`](starterdata/README.md) | startercore (consumer supplies their own DB) |
| [`backoffice`](backoffice/README.md) | starterapplication + back-office context middleware |

## 05 — Tests

| Module | Purpose |
|--------|---------|
| [`tests/`](tests) | Cross-module integration suite (CQRS + callbacks + webhooks + saga roundtrips) |

## 06 — Samples

| Path | Purpose |
|------|---------|
| [`samples/orders/`](samples/orders/README.md) | Five-package reference service demonstrating idempotent POST + cached GET + actuator + lifecycle |

# Service Scaffolding

Every Firefly microservice follows the canonical five-package layout —
the same shape as the multi-module Maven projects on the Java side and
the five-project layout on the .NET side.

```
your-service/
├── interfaces/   # public DTOs, enums, V1-namespaced wire contract
├── models/       # persistence entities + repository contracts
├── core/         # commands, queries, handlers, mappers
├── web/          # runnable net/http host
├── sdk/          # typed client consuming only interfaces
├── go.mod        # one Go module for the whole service
└── README.md
```

The dependency graph is strictly layered:

```
interfaces ◄── models ◄── core ◄── web
   ▲
   └────── sdk
```

`sdk` references **only** `interfaces`, so cross-service callers pull in
the wire contract and nothing else — no persistence types, no business
logic.

## Naming

- The service module path is `your-org.com/your-service`.
- Each sub-package's Go `package` declaration is `{service}{layer}` —
  e.g. `ordersinterfaces`, `ordersmodels`, `orderscore`, `orderssdk`.
  The `web` package always declares `package main`.

## Reference

[`samples/orders`](../samples/orders) is the canonical reference. It
exercises every cross-cutting concern (idempotency, query caching,
problem details, correlation-id propagation, banner) end-to-end on
the in-memory infrastructure tier — no Kafka, Redis, or database
required.

## Skeleton

```go
// interfaces/types.go
package <service>interfaces

type PlaceOrderRequest struct { /* ... */ }
func (r PlaceOrderRequest) Validate() error { /* ... */ }

type OrderDTO struct { /* ... */ }

type GetOrderQuery struct{ ID string }
func (GetOrderQuery) CacheTTL() time.Duration { return 30 * time.Second }
```

```go
// models/order.go
package <service>models

type Order struct { /* persistence shape */ }
type Repository interface { /* CRUD against Order */ }
```

```go
// core/handlers.go
package <service>core

func Register(bus *cqrs.Bus, repo mdl.Repository) {
    cqrs.Register[ifc.PlaceOrderRequest, ifc.OrderDTO](bus, /* ... */)
    cqrs.Register[ifc.GetOrderQuery,    ifc.OrderDTO](bus, /* ... */)
}
```

```go
// web/main.go
package main

func main() {
    core := startercore.New(startercore.Config{AppName: "<service>", StarterName: "starter-core"})
    queryCache := cqrs.NewQueryCache()
    core.Bus.Use(queryCache.Middleware())

    repo := mdl.NewMemoryRepository()
    <service>core.Register(core.Bus, repo)

    mux := http.NewServeMux()
    // … register routes …

    core.PrintBanner()
    log.Fatal(http.ListenAndServe(":8080", core.Middleware()(mux)))
}
```

```go
// sdk/client.go
package <service>sdk

type Client struct{ rc *client.RESTClient }
func New(baseURL string) *Client { return &Client{rc: client.NewREST(baseURL).Build()} }
```

## Dockerfile

The reference sample ships a `Dockerfile` (multi-stage, distroless,
~16 MB image) at the same level as the `web/` package. The same
pattern works for any service.

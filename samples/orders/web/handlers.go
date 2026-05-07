package main

import (
	"net/http"

	"github.com/fireflyframework/fireflyframework-go/cqrs"
	orderscore "github.com/fireflyframework/fireflyframework-go/samples/orders/core"
	mdl "github.com/fireflyframework/fireflyframework-go/samples/orders/models"
	"github.com/fireflyframework/fireflyframework-go/startercore"
)

// BuildHandler is the testable composition root: returns the full handler
// wired with idempotency, problem rendering, correlation, and the orders
// CQRS handlers. The main() entry point uses this same wiring.
func BuildHandler() http.Handler {
	core := startercore.New(startercore.Config{AppName: "orders-sample", StarterName: "starter-core"})
	queryCache := cqrs.NewQueryCache()
	core.Bus.Use(queryCache.Middleware())

	repo := mdl.NewMemoryRepository()
	orderscore.Register(core.Bus, repo)

	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/orders", placeOrderHandler(core.Bus))
	mux.Handle("GET /api/v1/orders/{id}", getOrderHandler(core.Bus))
	return core.Middleware()(mux)
}

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/fireflyframework/fireflyframework-go/cqrs"
	"github.com/fireflyframework/fireflyframework-go/kernel"
	orderscore "github.com/fireflyframework/fireflyframework-go/samples/orders/core"
	ifc "github.com/fireflyframework/fireflyframework-go/samples/orders/interfaces"
	mdl "github.com/fireflyframework/fireflyframework-go/samples/orders/models"
	"github.com/fireflyframework/fireflyframework-go/startercore"
	"github.com/fireflyframework/fireflyframework-go/web"
)

func main() {
	core := startercore.New(startercore.Config{
		AppName:     "orders-sample",
		AppVersion:  kernel.Version,
		StarterName: "starter-core",
	})
	queryCache := cqrs.NewQueryCache()
	core.Bus.Use(queryCache.Middleware())

	repo := mdl.NewMemoryRepository()
	orderscore.Register(core.Bus, repo)

	// Public traffic.
	apiMux := http.NewServeMux()
	apiMux.Handle("POST /api/v1/orders", placeOrderHandler(core.Bus))
	apiMux.Handle("GET /api/v1/orders/{id}", getOrderHandler(core.Bus))

	// Management endpoints — bind on a separate port so /actuator/* never
	// leaks onto the public network unintentionally.
	adminMux := http.NewServeMux()
	adminMux.Handle("/actuator/", core.ActuatorHandler(func() map[string]any {
		return map[string]any{"sample": map[string]any{"orders": "in-memory"}}
	}))

	core.PrintBanner()

	app := core.NewApplication().
		OnHTTP(":8080", core.Middleware()(apiMux)).
		OnHTTP(":8081", adminMux)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if err := app.Run(ctx); err != nil && err != context.Canceled {
		core.Logger.Error("application failed", "err", err)
		os.Exit(1)
	}
}

func placeOrderHandler(bus *cqrs.Bus) http.Handler {
	return web.ErrorHandler(func(w http.ResponseWriter, r *http.Request) error {
		var req ifc.PlaceOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return kernel.NewBadRequest("invalid json: " + err.Error())
		}
		out, err := cqrs.Send[ifc.PlaceOrderRequest, ifc.OrderDTO](r.Context(), bus, req)
		if err != nil {
			if !kernel.IsFirefly(err) {
				return kernel.NewValidation(err.Error())
			}
			return err
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Location", "/api/v1/orders/"+out.ID)
		w.WriteHeader(http.StatusCreated)
		return json.NewEncoder(w).Encode(out)
	}).AsHandler()
}

func getOrderHandler(bus *cqrs.Bus) http.Handler {
	return web.ErrorHandler(func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")
		if id == "" {
			id = strings.TrimPrefix(r.URL.Path, "/api/v1/orders/")
		}
		out, err := cqrs.Query[ifc.GetOrderQuery, ifc.OrderDTO](r.Context(), bus, ifc.GetOrderQuery{ID: id})
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(out)
	}).AsHandler()
}

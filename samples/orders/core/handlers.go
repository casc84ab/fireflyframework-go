package orderscore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/fireflyframework/fireflyframework-go/cqrs"
	"github.com/fireflyframework/fireflyframework-go/kernel"
	ifc "github.com/fireflyframework/fireflyframework-go/samples/orders/interfaces"
	mdl "github.com/fireflyframework/fireflyframework-go/samples/orders/models"
)

// Register wires the orders handlers onto bus.
func Register(bus *cqrs.Bus, repo mdl.Repository) {
	cqrs.Register[ifc.PlaceOrderRequest, ifc.OrderDTO](bus, func(ctx context.Context, req ifc.PlaceOrderRequest) (ifc.OrderDTO, error) {
		o := mdl.Order{
			ID:        newID(),
			Customer:  req.Customer,
			Sku:       req.Sku,
			Quantity:  req.Quantity,
			Total:     req.Total,
			Status:    "placed",
			CreatedAt: time.Now().UTC(),
		}
		saved, err := repo.Save(ctx, o)
		if err != nil {
			return ifc.OrderDTO{}, err
		}
		return toDTO(saved), nil
	})

	cqrs.Register[ifc.GetOrderQuery, ifc.OrderDTO](bus, func(ctx context.Context, q ifc.GetOrderQuery) (ifc.OrderDTO, error) {
		o, err := repo.Get(ctx, q.ID)
		if err != nil {
			if errors.Is(err, mdl.ErrNotFound) {
				return ifc.OrderDTO{}, kernel.NewNotFound("order " + q.ID + " not found")
			}
			return ifc.OrderDTO{}, err
		}
		return toDTO(o), nil
	})
}

func toDTO(o mdl.Order) ifc.OrderDTO {
	return ifc.OrderDTO{
		ID:        o.ID,
		Customer:  o.Customer,
		Sku:       o.Sku,
		Quantity:  o.Quantity,
		Total:     o.Total,
		Status:    o.Status,
		CreatedAt: o.CreatedAt,
	}
}

func newID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "ord_" + hex.EncodeToString(b[:])
}

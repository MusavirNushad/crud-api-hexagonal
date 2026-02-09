package domain

import "context"

type OrderRepository interface {
	Save(ctx context.Context, order *Order) error
	FindByID(ctx context.Context, id OrderID) (*Order, error)
	UpdateStatus(ctx context.Context, order *Order) error
	UpdateAddress(ctx context.Context, order *Order) error
}

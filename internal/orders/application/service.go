package application

import (
	"context"

	"github.com/MusavirNushad/crud_api_hex/internal/orders/domain"
)

type OrderService struct {
	repo domain.OrderRepository
}

func NewOrderService(r domain.OrderRepository) OrderService {
	return OrderService{
		repo: r,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *domain.Order) error {
	return s.repo.Save(ctx, order)
}

func (s *OrderService) GetOrder(ctx context.Context, orderID string) (*domain.Order, error) {
	id, err := domain.NewOrderID(orderID)
	if err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}


func (s *OrderService) PayOrder(ctx context.Context, orderID string) error {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	err = order.Pay()
	if err != nil {
		return err
	}

	return s.repo.UpdateStatus(ctx, order)
}

func (s *OrderService) ShipOrder(ctx context.Context, orderID string) error {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	err = order.Ship()
	if err != nil {
		return err
	}

	return s.repo.UpdateStatus(ctx, order)
}

func (s *OrderService) ChangeAddress(ctx context.Context, orderID string, address domain.Address) error {
	order, err := s.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	err = order.ChangeAddress(address)
	if err != nil {
		return err
	}

	return s.repo.UpdateAddress(ctx, order)
}

package transport

import (
	"errors"
	"fmt"

	"github.com/MusavirNushad/crud_api_hex/internal/orders/domain"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// OrderResponseDTO represents an order in the response
type OrderResponseDTO struct {
	ID       string              `json:"id"`
	Status   string              `json:"status"`
	Street   string              `json:"street"`
	City     string              `json:"city"`
	HouseNo  string              `json:"house_no"`
	Items    []LineItemDTO       `json:"items"`
}

func (o *OrderResponseDTO) MapFromDomain(order *domain.Order) {
	o.ID = string(order.ID())
	o.Status = string(order.Status())
	
	address := order.Address()
	o.Street = address.Street()
	o.City = address.City()
	o.HouseNo = address.HouseNumber()
	
	o.Items = make([]LineItemDTO, len(order.Items()))
	for i, item := range order.Items() {
		o.Items[i] = LineItemDTO{
			ProductID: string(item.ProductID()),
			Quantity:  item.Quantity(),
			Price:     item.Price().Amount(),
		}
	}
}

// LineItemDTO represents a line item in an order
type LineItemDTO struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Price     int64  `json:"price"`
}

// CreateOrderRequest is the request to create an order
type CreateOrderRequest struct {
	ID      string           `json:"id"`
	Items   []CreateLineItem `json:"items"`
	Street  string           `json:"street"`
	City    string           `json:"city"`
	HouseNo string           `json:"house_no"`
}

// CreateLineItem represents a line item in the create request
type CreateLineItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Price     int64  `json:"price"`
}

func (c *CreateOrderRequest) MapToDomain() (*domain.Order, error) {
	// Create order ID
	orderID, err := domain.NewOrderID(c.ID)
	if err != nil {
		return nil, err
	}

	// Create address
	address, err := domain.NewAddress(c.Street, c.City, c.HouseNo)
	if err != nil {
		return nil, err
	}

	// Create line items
	items := make([]domain.LineItem, len(c.Items))
	for i, item := range c.Items {
		productID, err := domain.NewProductID(item.ProductID)
		if err != nil {
			return nil, err
		}

		money, err := domain.NewMoney(item.Price)
		if err != nil {
			return nil, err
		}

		lineItem, err := domain.NewLineItem(productID, item.Quantity, money)
		if err != nil {
			return nil, err
		}

		items[i] = lineItem
	}

	// Create order
	order, err := domain.NewOrder(orderID, items, address)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// ChangeAddressRequest is the request to change an order's address
type ChangeAddressRequest struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	HouseNo string `json:"house_no"`
}

func (c *ChangeAddressRequest) MapToDomain() (domain.Address, error) {
	return domain.NewAddress(c.Street, c.City, c.HouseNo)
}


// Validate performs validation on CreateOrderRequest using Ozzo validation
func (c *CreateOrderRequest) ValidateOrder() error {
	err := validation.ValidateStruct(c,
		validation.Field(&c.ID,
			validation.Required,
		),

		validation.Field(&c.Street,
			validation.Required,
			validation.Length(3, 255),
		),

		validation.Field(&c.City,
			validation.Required,
			validation.Length(3, 100),
		),

		validation.Field(&c.HouseNo,
			validation.Required,
			validation.Length(1, 50),
		),

		validation.Field(&c.Items,
			validation.Required,
			validation.By(func(value interface{}) error {
				items, ok := value.([]CreateLineItem)
				if !ok {
					return errors.New("invalid items format")
				}
				if len(items) == 0 {
					return errors.New("at least one item is required")
				}
				return nil
			}),
		),
	)

	if err != nil {
		return err
	}

	// validate each line item
	for i, item := range c.Items {
		if err := item.ValidateOrderItem(); err != nil {
			return fmt.Errorf("invalid item at index %d: %w", i, err)
		}
	}

	return nil
}



// Validate performs validation on CreateLineItem using Ozzo validation
func (c *CreateLineItem) ValidateOrderItem() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.ProductID, validation.Required),
		validation.Field(&c.Quantity, validation.Required, validation.Min(1)),
		validation.Field(&c.Price, validation.Required, validation.Min(int64(1))),
	)
}


// Validate performs validation on ChangeAddressRequest using Ozzo validation
func (c *ChangeAddressRequest) ValidateAddress() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.Street, validation.Required, validation.Length(3, 255)),
		validation.Field(&c.City, validation.Required, validation.Length(3, 100)),
		validation.Field(&c.HouseNo, validation.Required, validation.Length(1, 50)),
	)
}


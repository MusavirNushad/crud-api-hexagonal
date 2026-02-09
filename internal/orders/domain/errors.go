package domain

import "errors"

var (
	ErrInvalidOrderID      = errors.New("invalid order ID")
	ErrInvalidProductID    = errors.New("invalid product ID")
	ErrInvalidMoneyAmount  = errors.New("invalid money amount")
	ErrInvalidAddress      = errors.New("invalid address")

	ErrEmptyOrder          = errors.New("order must contain at least one line item")
	ErrInvalidQuantity     = errors.New("quantity must be greater than zero")
	ErrInvalidOrderState   = errors.New("invalid order state")
	ErrOrderNotPaid        = errors.New("order must be paid before shipping")
	ErrOrderAlreadyShipped = errors.New("cannot modify a shipped order")
)

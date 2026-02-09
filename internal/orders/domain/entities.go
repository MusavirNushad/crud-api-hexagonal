package domain

type OrderStatus string

const (
	OrderStatusCreated OrderStatus = "CREATED"
	OrderStatusPaid    OrderStatus = "PAID"
	OrderStatusShipped OrderStatus = "SHIPPED"
)

// Order (Aggregate Root)
type Order struct {
	orderID OrderID
	items   []LineItem
	address Address
	status  OrderStatus
}

func NewOrder(orderID OrderID, items []LineItem, address Address) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}

	return &Order{
		orderID: orderID,
		items:   items,
		address: address,
		status:  OrderStatusCreated,
	}, nil
}

func (o *Order) ID() OrderID {
	return o.orderID
}

func (o *Order) Items() []LineItem {
	return o.items
}

func (o *Order) Address() Address {
	return o.address
}

func (o *Order) Status() OrderStatus {
	return o.status
}

// Domain behavior
func (o *Order) Pay() error {
	if o.status != OrderStatusCreated {
		return ErrInvalidOrderState
	}
	o.status = OrderStatusPaid
	return nil
}

func (o *Order) Ship() error {
	if o.status != OrderStatusPaid {
		return ErrOrderNotPaid
	}
	o.status = OrderStatusShipped
	return nil
}

func (o *Order) ChangeAddress(address Address) error {
	if o.status == OrderStatusShipped {
		return ErrOrderAlreadyShipped
	}
	o.address = address
	return nil
}




// LineItem (part of Order)
type LineItem struct {
	productID ProductID
	quantity  int
	price     Money
}

func NewLineItem(productID ProductID, quantity int, price Money) (LineItem, error) {
	if quantity <= 0 {
		return LineItem{}, ErrInvalidQuantity
	}

	return LineItem{
		productID: productID,
		quantity:  quantity,
		price:     price,
	}, nil
}

func (li LineItem) ProductID() ProductID {
	return li.productID
}

func (li LineItem) Quantity() int {
	return li.quantity
}

func (li LineItem) Price() Money {
	return li.price
}







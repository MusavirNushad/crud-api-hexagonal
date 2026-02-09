package domain

type OrderID string

func NewOrderID(value string) (OrderID, error) {
	if value == "" {
		return "", ErrInvalidOrderID
	}
	return OrderID(value), nil
}

type ProductID string

func NewProductID(value string) (ProductID, error) {
	if value == "" {
		return "", ErrInvalidProductID
	}
	return ProductID(value), nil
}

type Money struct {
	amount int64
}

func NewMoney(amount int64) (Money, error) {
	if amount <= 0 {
		return Money{}, ErrInvalidMoneyAmount
	}
	return Money{amount: amount}, nil
}

func (m Money) Amount() int64 {
	return m.amount
}




type Address struct {
	street      string
	city        string
	houseNumber string
}

func NewAddress(street, city, houseNumber string) (Address, error) {
	if street == "" || city == "" || houseNumber == "" {
		return Address{}, ErrInvalidAddress
	}

	return Address{
		street:      street,
		city:        city,
		houseNumber: houseNumber,
	}, nil
}

func (a Address) Street() string {
	return a.street
}

func (a Address) City() string {
	return a.city
}

func (a Address) HouseNumber() string {
	return a.houseNumber
}

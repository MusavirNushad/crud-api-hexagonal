package database

// OrderModel represents how Order is stored in DB
type OrderModel struct {
	ID      string
	Status  string
	Street  string
	City    string
	HouseNo string
}

// LineItemModel represents line items in DB
type LineItemModel struct {
	OrderID   string
	ProductID string
	Quantity  int
	Price     int64
}


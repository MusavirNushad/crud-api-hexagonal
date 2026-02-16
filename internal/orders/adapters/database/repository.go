package database

import (
	"context"
	"database/sql"

	"github.com/MusavirNushad/crud_api_hex/internal/orders/domain"
)


type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}


func (r *OrderRepository) Save(ctx context.Context, order *domain.Order) (err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// Insert order
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO orders (id, status, street, city, house_no)
		 VALUES (?, ?, ?, ?, ?)`,
		string(order.ID()),
		string(order.Status()),
		order.Address().Street(),
		order.Address().City(),
		order.Address().HouseNumber(),
	)
	if err != nil {
		return err
	}

	// Insert order items
	for _, item := range order.Items() {
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO order_items (order_id, product_id, quantity, price)
			 VALUES (?, ?, ?, ?)`,
			string(order.ID()),
			string(item.ProductID()),
			item.Quantity(),
			item.Price().Amount(),
		)
		if err != nil {
			return err
		}
	}

	// Commit transaction
	err = tx.Commit()
	return err
}


func (r *OrderRepository) UpdateStatus(ctx context.Context, order *domain.Order) error {
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE orders SET status = ? WHERE id = ?`,
		string(order.Status()),
		string(order.ID()),
	)
	return err
}

func (r *OrderRepository) UpdateAddress(ctx context.Context, order *domain.Order) error {
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE orders SET street = ?, city = ?, house_no = ? WHERE id = ?`,
		order.Address().Street(),
		order.Address().City(),
		order.Address().HouseNumber(),
		string(order.ID()),
	)
	return err
}

func (r *OrderRepository) FindByID(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	var (
		status   string
		street   string
		city     string
		houseNo  string
	)

	err := r.db.QueryRowContext(
		ctx,
		`SELECT status, street, city, house_no
		 FROM orders
		 WHERE id = ?`,
		string(id),
	).Scan(&status, &street, &city, &houseNo)

	if err != nil {
		return nil, err
	}

	// Load line items
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT product_id, quantity, price
		 FROM order_items
		 WHERE order_id = ?`,
		string(id),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.LineItem

	for rows.Next() {
		var (
			productID string
			quantity  int
			price     int64
		)

		if err := rows.Scan(&productID, &quantity, &price); err != nil {
			return nil, err
		}

		pid, err := domain.NewProductID(productID)
		if err != nil {
			return nil, err
		}

		money, err := domain.NewMoney(price)
		if err != nil {
			return nil, err
		}

		item, err := domain.NewLineItem(pid, quantity, money)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	// Rebuild value objects
	address, err := domain.NewAddress(street, city, houseNo)
	if err != nil {
		return nil, err
	}

	order, err := domain.NewOrder(id, items, address)
	if err != nil {
		return nil, err
	}

	// Restore status
	switch status {
	case string(domain.OrderStatusPaid):
		_ = order.Pay()
	case string(domain.OrderStatusShipped):
		_ = order.Pay()
		_ = order.Ship()
	}

	return order, nil
}

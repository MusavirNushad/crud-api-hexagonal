package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/MusavirNushad/crud_api_hex/internal/products/domain"
)


type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetProductByID(ctx context.Context, id domain.ID) (*domain.Product, error) {
	query := "Select p.id, p.name, p.description, p.price, c.id, c.name from products p join categories c on p.category_id = c.id where p.id = ?"
	row := r.db.QueryRowContext(ctx, query, id.ToInt())
	var queryDB ProductQueryDB
	err := row.Scan(&queryDB.Id, &queryDB.Name, &queryDB.Description, &queryDB.Price, &queryDB.CategoryID, &queryDB.CategoryName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("repository: failed to get product by id: %w", err)
	}
	product, err := queryDB.MapToDomain()
	if err != nil {
		return nil, fmt.Errorf("repository: failed to map product query result to domain: %w", err)
	}
	return product, nil
}




func (r *Repository) GetProducts(
	ctx context.Context,
	limit int,
	cursor int,
) ([]domain.Product, *int, error) {

	query := `
	SELECT id, name, description, price, category_id
	FROM products
	WHERE id > ?
	ORDER BY id
	LIMIT ?
	`

	rows, err := r.db.QueryContext(ctx, query, cursor, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("repository: failed to query products: %w", err)
	}
	defer rows.Close()

	var dbProducts []ProductQueryDB
	for rows.Next() {
		var p ProductQueryDB
		if err := rows.Scan(
			&p.Id,
			&p.Name,
			&p.Description,
			&p.Price,
		); err != nil {
			return nil, nil, fmt.Errorf("repository: failed to scan product row: %w", err)
		}
		dbProducts = append(dbProducts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("repository: rows error: %w", err)
	}

	// determine next cursor
	var nextCursor int
	if len(dbProducts) < limit {
		nextCursor = 0 // no more pages
	} else {
		nextCursor = dbProducts[len(dbProducts)-1].Id
	}

	// map to domain
	var products []domain.Product
	for _, p := range dbProducts {
		pr, err := p.MapToDomain()
		if err != nil {
			return nil, nil, fmt.Errorf("repository: failed to map product: %w", err)
		}
		products = append(products, *pr)
	}

	return products, &nextCursor, nil
}


func (r *Repository) CreateProduct(ctx context.Context, p domain.Product) error {
	query := "INSERT INTO products (id, name, description, price, category_id) VALUES (?, ?, ?, ?, ?)"
	_, err := r.db.ExecContext(ctx, query, p.ID().ToInt(), p.Name().ToString(), p.Description().ToString(), p.Price().ToFloat(), p.Category().ID())
	if err != nil {
		return fmt.Errorf("repository: failed to create product: %w", err)
	}
	return nil
}


func (r *Repository) DeleteProduct(ctx context.Context, id domain.ID) error {
	query := "DELETE FROM products WHERE id = ?"
	result, err := r.db.ExecContext(ctx, query, id.ToInt())
	if err != nil {
		return fmt.Errorf("repository: failed to delete product: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository: failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}



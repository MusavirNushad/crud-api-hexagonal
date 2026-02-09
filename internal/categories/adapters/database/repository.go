package database 


import(
	"context"
	"database/sql"
	"fmt"

	"github.com/MusavirNushad/crud_api_hex/internal/categories/domain"

	"github.com/go-sql-driver/mysql"
)


type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) ListCategory(ctx context.Context) ([]domain.Category, error) {
	query := "SELECT id, name FROM categories order by id"
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var queryDB CategoryQueryDB
		if err := rows.Scan(&queryDB.Id, &queryDB.Name); err != nil {
			return nil, err
		}
		category, err := queryDB.MapToDomain()
		if err != nil {
			return nil, err
		}
		categories = append(categories, *category)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *Repository) CreateCategory(ctx context.Context, c domain.Category) error {
	query := "INSERT INTO categories (id, name) VALUES (?, ?)"
	_, err := r.db.ExecContext(ctx, query, c.ID().ToInt(), c.Name().ToString())
		if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return domain.ErrCategoryAlreadyExists
			}
		}
		return fmt.Errorf("repository: failed to create category: %w", err)
	}
	return nil
}

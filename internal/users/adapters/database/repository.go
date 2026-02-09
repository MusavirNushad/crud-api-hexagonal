package database

import(
	"context"
	"database/sql"
	"fmt"
	"github.com/MusavirNushad/crud_api_hex/internal/users/domain"
	"github.com/MusavirNushad/crud_api_hex/pkg/hash"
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

func (r *Repository) CreateUser(ctx context.Context, u domain.User) error {
	hashedPassword, err := hash.HashPassword(u.Password().ToString())
	if err != nil {
		return fmt.Errorf("repository: failed to hash password: %w", err)
	}

	query := "INSERT INTO users (id, email, password, role) VALUES (?, ?, ?, ?)"
	_, err = r.db.ExecContext(ctx, query, u.ID().ToInt(), u.Email().ToString(), hashedPassword, u.Role().ToString())
	if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return domain.ErrUserAlreadyExists
			}
		}
		return fmt.Errorf("repository: failed to create user: %w", err)
	}
	return nil
}



func (r Repository) AuthenticateUser(ctx context.Context, e domain.Email, pa domain.Password) (*domain.User, error) {
	var storedUser UserQueryDB
	err := r.db.QueryRowContext(ctx, "SELECT * FROM users WHERE email = ?", e).Scan(&storedUser.Id, &storedUser.Email, &storedUser.Password, &storedUser.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository: failed to authenticate user: %w", err)
	}
	err = hash.CheckPasswordHash(pa.ToString(), storedUser.Password)
	if err != nil {
		return nil, fmt.Errorf("repository: invalid password: %w", err)
	}
	
	u, err := storedUser.MapToDomain()
	if err != nil {
		return nil, domain.ErrUserCorrupted
	}
	return u, nil

}
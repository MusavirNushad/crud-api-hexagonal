package application

import(
	"context"
	"github.com/MusavirNushad/crud_api_hex/internal/users/domain"
)

type UserService struct {
	repo domain.Repository
}

func NewUserService(r domain.Repository) UserService {
	return UserService{
		repo: r,
	}
}

func (s *UserService) CreateUser(ctx context.Context, u domain.User) error {
	return s.repo.CreateUser(ctx, u)
}


func (s *UserService) AuthenticateUser(ctx context.Context, e domain.Email, p domain.Password) (*domain.User, error) {
	return s.repo.AuthenticateUser(ctx, e, p)
}



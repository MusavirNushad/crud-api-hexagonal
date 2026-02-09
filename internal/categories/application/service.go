package application


import(
	"context"

	"github.com/MusavirNushad/crud_api_hex/internal/categories/domain"
)

type CategoryService struct {
	repo domain.Repository
}

func NewService(r domain.Repository) CategoryService {
	return CategoryService{
		repo: r,
	}
}

func (s *CategoryService) ListCategory(ctx context.Context) ([]domain.Category, error) {
	return s.repo.ListCategory(ctx)
}

func (s *CategoryService) CreateCategory(ctx context.Context, c domain.Category) error {
	return s.repo.CreateCategory(ctx, c)
}

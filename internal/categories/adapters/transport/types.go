package transport


import(
	"github.com/MusavirNushad/crud_api_hex/internal/categories/domain"
)

type CreateCategoryRequestDTO struct {
	Name string `json:"name" validate:"required,min=3,max=50"`
}

func (dto *CreateCategoryRequestDTO) MapToDomain() (*domain.Category, error){
	name, err := domain.NewName(dto.Name)
	if err != nil {
		return nil, err
	}
	cat, err := domain.NewCategory(domain.ID(0), *name)
	if err != nil {
		return nil, err
	}
	return cat, nil
}

type CategoryResponseDTO struct {
	Id int `json:"id"`
	Name string `json:"name"`
}

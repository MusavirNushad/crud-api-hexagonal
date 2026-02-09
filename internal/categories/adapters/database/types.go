package database

import (
	"github.com/MusavirNushad/crud_api_hex/internal/categories/domain"
)


type CategoryQueryDB struct {
	Id int 						 `json:"id"`
	Name string 			 `json:"name"`
}

func (dto *CategoryQueryDB) MapToDomain() (*domain.Category, error){
	name, err := domain.NewName(dto.Name)
	if err != nil {
		return nil,  err
	}

	cat, err := domain.NewCategory(domain.ID(dto.Id), *name)
	if err != nil {
		return nil, err
	}
	return cat, nil
}



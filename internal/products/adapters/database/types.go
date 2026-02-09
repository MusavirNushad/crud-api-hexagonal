package database

import (
	"github.com/MusavirNushad/crud_api_hex/internal/products/domain"
)

type ProductQueryDB struct {
	Id int 						 		`json:"id"`
	Name string 			 		`json:"name"`
	Description string		`json:"description"`
	Price float64 			  `json:"price"`
	CategoryID *int			  `json:"category_id"`
	CategoryName *string	  `json:"category_name"`

}

func (pq *ProductQueryDB) MapToDomain() (*domain.Product, error){
	name, err := domain.NewName(pq.Name)
	if err != nil {
		return nil,  err
	}
	description, err := domain.NewDescription(pq.Description)
	if err != nil {
		return nil,  err
	}
	price, err := domain.NewPrice(pq.Price)
	if err != nil {
		return nil,  err
	}
	var category *domain.Category
	if pq.CategoryID == nil {
		category = nil
	}else{
		catName, err := domain.NewName(*pq.CategoryName)
		category, err = domain.NewCategory(*pq.CategoryID, *catName)
		if err != nil {
			return nil, err
		}
	}
	product, err := domain.NewProduct(domain.ID(pq.Id), *name, *description, *price, category)
	if err != nil {
		return nil, err
	}
	return product, nil
}


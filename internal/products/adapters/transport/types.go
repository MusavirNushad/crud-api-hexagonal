package transport

import (
	"github.com/MusavirNushad/crud_api_hex/internal/products/domain"
)


type ProductResponseDTO struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       float64 `json:"price"`
	CategoryID  *int   `json:"category_id,omitempty"`
	CategoryName *string `json:"category_name,omitempty"`
}

func (p *ProductResponseDTO) MapFromDomain(product *domain.Product) {
	p.ID = uint(product.ID().ToInt())
	p.Name = product.Name().ToString()
	p.Description = product.Description().ToString()
	p.Price = product.Price().ToFloat()
	if product.Category() != nil {
		catID := int(product.Category().ID())
		catName := product.Category().Name().ToString()
		p.CategoryID = &catID
		p.CategoryName = &catName
	} else {
		p.CategoryID = nil
		p.CategoryName = nil
	}
}

type GetProductsResponse struct {
	Products []ProductResponseDTO `json:"products"`
	NextCursor *int `json:"next_cursor,omitempty"`
}

type CreateProductRequest struct {
	Name string `json:"name"`
	Description string `json:"description"`
	Price float64 `json:"price"`
	CategoryID *int `json:"category_id,omitempty"`
}

func (p *CreateProductRequest) MapToDomain() (*domain.Product, error) {
	name, err := domain.NewName(p.Name)
	if err != nil {
		return nil, err
	}
	description, err := domain.NewDescription(p.Description)
	if err != nil {
		return nil, err
	}
	price, err := domain.NewPrice(p.Price)
	if err != nil {
		return nil, err
	}
	category, err := domain.NewCategory(*p.CategoryID, "")
	if err != nil {
	return nil, err
	}
	product, err := domain.NewProduct(0, *name, *description, *price, category)
	if err != nil {
		return nil, err
	}
	return product, nil
}


type DeleteProductDTO struct {
	ID int `json:"id"`
}

func (p *DeleteProductDTO) MapToDomain() (domain.ID, error) {
	return domain.ID(p.ID), nil
}
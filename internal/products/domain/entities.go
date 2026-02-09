package domain

type Product struct {
	id ID 
	name Name
	description Description
	price Price
	category  *Category
}

func NewProduct(id ID, name Name, description Description, price Price, category *Category) (*Product, error) {
	return &Product{
		id: id, 
		name: name, 
		description: description, 
		price: price, 
		category: category,
		}, nil
}

func (p  *Product) ID() ID {
	return p.id
}

func (p *Product) Name() Name {
	return p.name
}

func (p *Product) Description() Description {
	return p.description
}

func (p *Product) Price() Price {
	return p.price
}

func (p *Product) Category() *Category {
	return p.category
}


type Category struct {
	id int  
	name Name 
}

func NewCategory(id int, name Name) (*Category, error) {
	return &Category{id: id, name: name}, nil
}

func (c *Category) ID() int {
	return c.id
}

func (c *Category) Name() Name {
	return c.name
}
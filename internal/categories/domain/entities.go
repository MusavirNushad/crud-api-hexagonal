package domain

type Category struct {
	id ID  
	name Name 
}

func NewCategory(id ID, name Name) (*Category, error) {
	
	return &Category{id: id, name: name}, nil
}

func (c* Category) ID() ID {
	return c.id
}

func (c* Category) Name() Name{
	return c.name 
}


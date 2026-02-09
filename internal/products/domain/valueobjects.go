package domain

type ID int 

func NewID (id int) (*ID, error){
	if id < 0 {
		return nil, ErrInvalidProductID
	}

	idValue := ID(id)
	return &idValue, nil
}

func (id ID) ToInt() int {
	return int(id)
}

type Name string 

func NewName(name string) (*Name, error){
	if name == "" {
		return nil, ErrInvalidProductName
	}
	nameValue := Name(name)
	return &nameValue, nil
}

func (n Name) ToString() string {
	return string(n)
}

type Description string 

func NewDescription(description string) (*Description, error){
	if description == "" {
		return nil, ErrInvalidProductDescription
	}
	descriptionValue := Description(description)
	return &descriptionValue, nil
}

func (d Description) ToString() string {
	return string(d)
}

type Price float64

func NewPrice(price float64) (*Price, error){
	if price < 0 {
		return nil, ErrInvalidProductPrice
	}
	priceValue := Price(price)
	return &priceValue, nil
}

func (p Price) ToFloat() float64 {
	return float64(p)
}





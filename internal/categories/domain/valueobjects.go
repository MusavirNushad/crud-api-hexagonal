package domain

type ID int 

func NewID(id int) (*ID, error){
	 if id < 0 {
		return nil, ErrInvalidCategoryID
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
	return nil, ErrInvalidCategoryName
 }

 namelength := len(name)
 if namelength < 3 || namelength > 50 {
	return nil, ErrInvalidCategoryName
 }
 
 nameValue := Name(name)
 return &nameValue, nil
}

func (n Name) ToString() string{
	return string(n)
}



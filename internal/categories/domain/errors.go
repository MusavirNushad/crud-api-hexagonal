package domain 

import "errors"

var ErrInvalidCategoryID = errors.New("Category ID cannot be negative")
var ErrInvalidCategoryName = errors.New("Category name must be between 3 and 50 characters and cannot be empty")

var ErrCategoryAlreadyExists = errors.New("Category with the same name already exists")

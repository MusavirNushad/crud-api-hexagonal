package domain


import (
	"errors"
)

var ErrInvalidProductID = errors.New("invalid product ID")
var ErrInvalidProductName = errors.New("invalid product name")
var ErrInvalidProductPrice = errors.New("invalid product price")
var ErrInvalidProductCategoryID = errors.New("invalid product category ID")
var ErrInvalidProductDescription = errors.New("invalid product description")

var ErrProductNotFound = errors.New("product not found")

var ErrInvalidCategory = errors.New("invalid category")
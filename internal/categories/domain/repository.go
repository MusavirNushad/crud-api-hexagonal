package domain

import "context"

type Repository interface {
	ListCategory (context.Context) ([]Category, error)
	CreateCategory (context.Context, Category) error
}
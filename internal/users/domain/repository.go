package domain

import "context"

type Repository interface {
	CreateUser(context.Context, User) error
	AuthenticateUser(context.Context, Email, Password) (*User, error)
}


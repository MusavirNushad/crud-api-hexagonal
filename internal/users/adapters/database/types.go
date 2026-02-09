package database

import (
	"github.com/MusavirNushad/crud_api_hex/internal/users/domain"
)

type UserQueryDB struct {
	Id int 				 `json:"id"`
	Email string 			 `json:"email"`
	Password string 	`json:"password"`
	Role string 			 `json:"role"`
}


func (u *UserQueryDB) MapToDomain() (*domain.User, error) {
	email, err := domain.NewEmail(u.Email)
	if err != nil {
		return nil, err
	}
	password, err := domain.NewPassword(u.Password)
	if err != nil {
		return nil, err
	}
	role, err := domain.NewRole(u.Role)
	if err != nil {
		return nil, err
	}
	id, err := domain.NewId(u.Id)
	if err != nil {
		return nil, err
	}


	user:= domain.NewUser(*id, *email, *password, *role)
	return user, nil
}



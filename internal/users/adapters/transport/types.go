package transport

import (
	"github.com/MusavirNushad/crud_api_hex/internal/users/domain"
)


type CreateUserDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (dto *CreateUserDTO) MapToDomain() (*domain.User, error) {
	id , err := domain.NewId(0)
	email, err := domain.NewEmail(dto.Email)
	if err != nil {
		return nil, err
	}
	password, err := domain.NewPassword(dto.Password)
	if err != nil {
		return nil, err
	}
	role, err := domain.NewRole("user")

	return domain.NewUser(*id, *email, *password, *role), nil		
}



type AuthenticateUserDTO struct {
Email    string `json:"email"`
Password string `json:"password"`
}

func (dto *AuthenticateUserDTO) MapToDomain() (*domain.Email, *domain.Password, error) {
	email, err := domain.NewEmail(dto.Email)
	if err != nil {
		return nil, nil, err
	}
	password, err := domain.NewPassword(dto.Password)
	if err != nil {
		return nil, nil, err
	}
	return email, password, nil
}


type UserResponseDTO struct {
Id 		 int    `json:"id"`
Email    string `json:"email"`
Role string `json:"role"`
}


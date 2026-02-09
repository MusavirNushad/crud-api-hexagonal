package domain

import (
	"regexp"

)


var emailRegex = regexp.MustCompile(
	`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`,
)


type Email string

func NewEmail(email string) (*Email, error) {

	if email == "" {
		return nil, ErrInvalidEmail
	}

	if !emailRegex.MatchString(email) {
		return nil, ErrInvalidEmail
	}
	emailValue := Email(email)
	return &emailValue, nil
}


func (e Email) ToString() string{
	return string(e)
}




type ID int

func NewId(id int) (*ID, error) {
		if id < 0{
			return nil, ErrInvalidUserID
		}
		idValue := ID(id)
		return &idValue, nil
}

func (i ID) ToInt() int {
	return int(i)
}



type Password string

func NewPassword(password string) (*Password, error) {
	if password == "" {
		return nil, ErrInvalidPassword
	}
	if len(password) < 8 {
		return nil, ErrInvalidPassword
	}
	passwordValue := Password(password)
	return &passwordValue, nil
}

func (p Password) ToString() string{
	return string(p)
}



type Role string 

func NewRole(role string) (*Role, error) {
	if role == "" {
		return nil, ErrInvalidRole
	}
	if role != "admin" && role != "user" {
		return nil, ErrInvalidRole
	}

	roleValue := Role(role)
	return &roleValue, nil
}

func (r Role) ToString() string{
	return string(r)
}






package domain

type User struct {
	id  ID
	email Email
	password Password
	role Role
}

func NewUser(id ID, email Email, password Password, role Role) *User {
	return &User{id: id, email: email, password: password, role: role}
}

func (u *User) ID() ID{
	return u.id
}


func (u *User) Email() Email{
	return u.email
}


func (u *User) Password() Password{
	return u.password
}

func (u *User) Role() Role{
	return u.role
}

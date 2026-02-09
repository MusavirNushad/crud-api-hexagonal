package domain

import "errors"

var ErrUserAlreadyExists = errors.New("User with the same email already exists")
var ErrUserNotFound = errors.New("User not found")

var ErrInvalidUserID = errors.New("User ID cannot be negative")

var  ErrInvalidEmail = errors.New("Email must be a valid email address")
var ErrInvalidPassword = errors.New("Password must be at least 8 characters long ")
var ErrInvalidRole = errors.New("Role must be either 'admin' or 'user'")

var ErrInvalidUserData = errors.New("Invalid user data")

var ErrUserCorrupted = errors.New("User data is corrupted")
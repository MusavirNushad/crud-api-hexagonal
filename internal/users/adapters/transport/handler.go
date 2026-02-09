package transport

import (
	"net/http"

	"github.com/MusavirNushad/crud_api_hex/internal/users/application"
	"github.com/MusavirNushad/crud_api_hex/pkg/hash"
	"github.com/MusavirNushad/crud_api_hex/pkg/jwt"
	"github.com/MusavirNushad/crud_api_hex/pkg/serializer"
)



type UserHandler struct {
svc application.UserService
jwtConfig jwt.JWTConfig
}

func NewUserHandler(svc application.UserService, jwtConfig jwt.JWTConfig) UserHandler {
	return UserHandler{
		svc: svc,
		jwtConfig: jwtConfig,
	}
}


func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	context := r.Context()
	var userDTO CreateUserDTO
	err := serializer.Read(r, &userDTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}


	
	hashed, err := hash.HashPassword(userDTO.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}
	userDTO.Password = hashed

	user, err := userDTO.MapToDomain()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.svc.CreateUser(context, *user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = serializer.Write(w, http.StatusCreated, "User created successfully")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}


func (h *UserHandler) AuthenticateUser(w http.ResponseWriter, r *http.Request) {

ctx := r.Context()
var authDTO AuthenticateUserDTO
err := serializer.Read(r, &authDTO)
if err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
}

email, password ,err := authDTO.MapToDomain()
if err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
}

user, err := h.svc.AuthenticateUser(ctx, *email, *password)
if err != nil {
	http.Error(w, err.Error(), http.StatusUnauthorized)
	return
}

token, err := h.jwtConfig.GenerateToken(user.Email().ToString(), user.Role().ToString())
if err != nil {
	http.Error(w, "Failed to generate token", http.StatusInternalServerError)
	return	
}

userResponse := UserResponseDTO{
	Id: user.ID().ToInt(),
	Email: user.Email().ToString(),
	Role: user.Role().ToString(),
}

err = serializer.Write(w, http.StatusOK, struct {
	User UserResponseDTO `json:"user"`
	Token string `json:"token"`
}{
	User: userResponse,
	Token: token,
})	
if err != nil {
	http.Error(w, err.Error(), http.StatusInternalServerError)
	return
}
}


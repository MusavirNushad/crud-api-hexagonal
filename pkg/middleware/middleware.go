package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/MusavirNushad/crud_api_hex/pkg/jwt"
)


type middleware struct {
	jwtConfig jwt.JWTConfig
}

type Middleware interface {
	AuthenticateMW(next http.Handler) http.Handler
	AuthenticateAdminMW(next http.Handler) http.Handler
}

func NewMiddleware(jwtConfig jwt.JWTConfig) Middleware {
	return &middleware{
		jwtConfig: jwtConfig,
	}
}

func (m *middleware) AuthenticateMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "User is unauthorized", http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := m.jwtConfig.ParseToken(tokenStr)
		if err != nil {
			http.Error(w, "User is unauthorized", http.StatusUnauthorized)
			return
		}
		log.Printf("Authenticated user with email: %s and role: %s", claims.Email, claims.Role)

		var userCtx userContextDTO
		userCtx.Email = claims.Email
		userCtx.Role = claims.Role

		ctx := context.WithValue(r.Context(), "user", userCtx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}




func (u *middleware) AuthenticateAdminMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authUserDTO, ok := r.Context().Value("user").(userContextDTO)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if authUserDTO.Role != "admin" {
			http.Error(w, "Unauthorized: Not an admin", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(r.Context()))
	})
}

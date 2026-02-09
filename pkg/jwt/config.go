package jwt 

import (
	"log"

	"github.com/MusavirNushad/crud_api_hex/pkg/config"
)


type jwtConfig struct {
	SecretKey string `mapstructure:"secret_key"`
}


type JWTConfig interface {
	GenerateToken(email, role string) (string, error)
	ParseToken(tokenStr string) (*claims, error)
}

func NewJWTConfig(c *config.Config) JWTConfig {
	var cfg jwtConfig
	err := c.LoadConfig("jwt", &cfg)
	if err != nil {
		log.Fatalf("Failed to load the JWT Configs: %v", err)
	}
	return &cfg
}

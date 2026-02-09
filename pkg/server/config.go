package server

import (
	"log"

	"github.com/MusavirNushad/crud_api_hex/pkg/config"
)

type serverConfig struct {
	Port string `mapstructure:"port"`
}

func NewServerConfig(c *config.Config) serverConfig {
	var srvConfig serverConfig
	err := c.LoadConfig("server", &srvConfig)
	if err != nil {
		log.Fatalf("Failed to load the Server Configs: %v", err)
	}
	return srvConfig
}

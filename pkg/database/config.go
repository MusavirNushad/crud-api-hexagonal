package database

import (

	"log"
	"github.com/MusavirNushad/crud_api_hex/pkg/config"
)

type databaseConfig struct {
	User  string  `mapstructure:"user"`
	Password string  `mapstructure:"password"`
	Host string  `mapstructure:"host"`
	Port string `mapstructure:"port"`
	DBName string  `mapstructure:"dbname"`
} 


func NewDatabaseConfig(c *config.Config) databaseConfig {
	var dbConfig databaseConfig
	err := c.LoadConfig("database", &dbConfig)
	if err != nil {
		log.Fatalf("Failed to load the Database Configs: %v", err)
	}
	return dbConfig
}


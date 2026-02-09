package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	viper *viper.Viper
}

func NewConfig() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("..")

	err := v.ReadInConfig()

	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	return &Config{viper: v}, nil
}


func (c *Config) LoadConfig(key string, cfg any) error {

	err := c.viper.UnmarshalKey(key, cfg)

	if err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return nil
}




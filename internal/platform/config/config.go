package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type AppConfig struct {

	// name: application name for logging and metrics
	Name string `mapstructure:"name"`

	// env: application environment (development, staging, production)
	Env string `mapstructure:"env"`

	// port: port to listen on for incoming requests
	Port int `mapstructure:"port"`

	// log_level: logging level (debug, info, warn, error)
	LogLevel string `mapstructure:"log_level"`

	// Database: configuration for the database connectivity module
	Database DBConfig `mapstructure:"database"`

	// Auth: configuration for authentication and authorization
	//Auth AuthConfig `mapstructure:"auth"`

}

func setDefaults(v *viper.Viper) {
	// App defaults
	v.SetDefault("app.name", "example-service")
	v.SetDefault("app.port", 8080)
	v.SetDefault("app.env", "DEV")
	v.SetDefault("log_level", "info")

	// Database defaults
	setDatabaseDefaults(v)

	// Auth defaults
	//setDefaultAuthConfig(v)
}

func validateConfig(cfg *AppConfig) error {
	// Validate required fields
	if cfg.Name == "" {
		return fmt.Errorf("app.name is required")
	}

	if cfg.Port <= 0 || cfg.Port > 65535 {
		return fmt.Errorf("invalid app.port")
	}

	// validate log level
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}

	if _, ok := validLogLevels[strings.ToLower(cfg.LogLevel)]; !ok {
		return fmt.Errorf("invalid log_level: %s", cfg.LogLevel)
	}

	//err := validateAuthConfig(&cfg.Auth)
	// if err != nil {
	// 	return fmt.Errorf("auth config validation error: %w", err)
	// }

	err := validateDatabaseConfig(&cfg.Database)
	if err != nil {
		return fmt.Errorf("database config validation error: %w", err)
	}

	return nil
}

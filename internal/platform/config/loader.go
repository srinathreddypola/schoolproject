package config

import (
	"flag"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func Load() (*AppConfig, error) {
	configPath := ParseFlags()

	v := viper.New()

	// 1. Set default values for all configuration fields
	setDefaults(v)

	// 2. YAML file is the primary source of configuration
	v.SetConfigFile(configPath)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 3. Environment variables override YAML file
	v.SetEnvPrefix("APP")                              // Prefix for environment variables (e.g., APP_KAFKA_ACKS)
	v.AutomaticEnv()                                   // Automatically read environment variables
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // Replace dots with underscores for env vars

	// 4. Flags - runtime overrides for specific fields
	bindFlags(v)

	// 5. Unmarshalling into AppConfig struct
	var cfg AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// 6. Validating required fields
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("config validation error: %w", err)
	}

	return &cfg, nil
}

func ParseFlags() string {
	var configPath string

	flag.StringVar(&configPath, "config", "configs/config.yaml", "config file path")
	flag.Parse()

	return configPath
}

func bindFlags(v *viper.Viper) {
	flag.Visit(func(f *flag.Flag) {
		v.Set(f.Name, f.Value.String())
	})
}

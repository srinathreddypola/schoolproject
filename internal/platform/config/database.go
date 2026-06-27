package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// DBConfig defines the database connectivity and pool settings.
type DBConfig struct {
	// Enabled controls whether the application creates a database pool at startup.
	Enabled bool `mapstructure:"enabled"`

	// ConnectionString is the PostgreSQL connection URL used by pgxpool.
	ConnectionString string `mapstructure:"connection_string"`

	DBHost     string `mapstructure:"db_host"`
	DBPort     int    `mapstructure:"db_port"`
	DBUser     string `mapstructure:"db_user"`
	DBPassword string `mapstructure:"db_password"`
	DBName     string `mapstructure:"db_name"`

	// MaxOpenConns limits the number of open connections to the database.
	MaxOpenConns int `mapstructure:"max_open_conns"`

	// MaxIdleConns maps to pgxpool MinConns and keeps a warm baseline of idle connections.
	MaxIdleConns int `mapstructure:"max_idle_conns"`

	// ConnMaxLifetime is the maximum lifetime for a single physical connection.
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`

	// ConnMaxIdleTime is the maximum idle time for a single physical connection.
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time"`

	// ConnectTimeout bounds the startup ping used to verify connectivity.
	ConnectTimeout time.Duration `mapstructure:"connect_timeout"`

	// ShutdownTimeout bounds how long the service waits for database shutdown.
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`

	// RetryAttempts controls how many times transient database work is retried.
	RetryAttempts int `mapstructure:"retry_attempts"`

	// RetryBackoff is the fixed delay between retry attempts.
	RetryBackoff time.Duration `mapstructure:"retry_backoff"`
}

// setDatabaseDefaults applies safe defaults for the database module.
func setDatabaseDefaults(v *viper.Viper) {
	v.SetDefault("database.enabled", false)
	v.SetDefault("database.max_open_conns", 10)
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.conn_max_lifetime", 5*time.Minute)
	v.SetDefault("database.conn_max_idle_time", 5*time.Minute)
	v.SetDefault("database.connect_timeout", 5*time.Second)
	v.SetDefault("database.shutdown_timeout", 10*time.Second)
	v.SetDefault("database.retry_attempts", 3)
	v.SetDefault("database.retry_backoff", 100*time.Millisecond)
}

// validateDatabaseConfig verifies the database settings before startup.
func validateDatabaseConfig(cfg *DBConfig) error {
	if !cfg.Enabled {
		return nil
	}

	if cfg.ConnectionString == "" && (cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "") {
		return fmt.Errorf("database.connection_string or db details required")
	}

	if cfg.MaxOpenConns <= 0 {
		return fmt.Errorf("database.max_open_conns must be greater than zero")
	}

	if cfg.MaxIdleConns < 0 {
		return fmt.Errorf("database.max_idle_conns cannot be negative")
	}

	if cfg.MaxIdleConns > cfg.MaxOpenConns {
		return fmt.Errorf("database.max_idle_conns cannot be greater than database.max_open_conns")
	}

	if cfg.ConnectTimeout <= 0 {
		return fmt.Errorf("database.connect_timeout must be greater than zero")
	}

	if cfg.ShutdownTimeout <= 0 {
		return fmt.Errorf("database.shutdown_timeout must be greater than zero")
	}

	if cfg.RetryAttempts < 0 || cfg.RetryAttempts > 10 {
		return fmt.Errorf("database.retry_attempts must be between 0 and 10")
	}

	if cfg.RetryBackoff < 0 {
		return fmt.Errorf("database.retry_backoff cannot be negative")
	}

	return nil
}

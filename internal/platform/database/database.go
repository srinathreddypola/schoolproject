package database

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"imsdemo/internal/platform/config"
	// L "internal-pam-simulator/internal/platform/observability/logging"
)

// Row represents a single row from a query result.
type Row interface {
	Scan(dest ...any) error
}

// Tx defines the transaction interface for database operations.
type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// Manager owns the shared database pool and its lifecycle.
type Manager struct {
	db            *pgxpool.Pool
	cfg           config.DBConfig
	metricsCancel context.CancelFunc
}

func BuildConnString(cfg config.DBConfig) (string, error) {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword), // auto-encodes everything
		Host:   fmt.Sprintf("%s:%d", cfg.DBHost, cfg.DBPort),
		Path:   cfg.DBName,
	}

	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// New creates and validates a database pool when the feature is enabled.
func New(cfg config.DBConfig) (*Manager, error) {
	if !cfg.Enabled {
		return nil, nil
	}

	if cfg.ConnectionString == "" {
		connStr, err := BuildConnString(cfg)
		if err != nil {
			return nil, fmt.Errorf("build connection string: %w", err)
		}
		cfg.ConnectionString = connStr
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.ConnectionString)
	if err != nil {
		return nil, fmt.Errorf("parse database Connection String: %w", err)
	}

	// ✅ Disable TLS for internal/non-SSL postgres
	poolConfig.ConnConfig.TLSConfig = nil

	poolConfig.MaxConns = int32(cfg.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.ConnMaxIdleTime

	db, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("open database pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	if err := WithRetry(ctx, cfg.RetryAttempts, cfg.RetryBackoff, func() error {
		return db.Ping(ctx)
	}); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	manager := &Manager{db: db, cfg: cfg}

	return manager, nil
}

// DB returns the underlying pooled database handle.
func (m *Manager) DB() *pgxpool.Pool {
	if m == nil {
		return nil
	}
	return m.db
}

// Ping checks whether the pool can reach the database within the given context.
func (m *Manager) Ping(ctx context.Context) error {
	if m == nil || m.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	return m.db.Ping(ctx)
}

// RetryConfig returns retry attempts and backoff configured for database operations.
func (m *Manager) RetryConfig() (int, time.Duration) {
	if m == nil {
		return 0, 0
	}
	return m.cfg.RetryAttempts, m.cfg.RetryBackoff
}

// Close shuts down the pool while respecting the caller context.
func (m *Manager) Close(ctx context.Context) error {
	if m == nil || m.db == nil {
		return nil
	}

	done := make(chan error, 1)
	go func() {
		m.db.Close()
		done <- nil
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

// WithTx runs a function inside a database transaction.
func (m *Manager) WithTx(ctx context.Context, fn func(Tx) error) error {
	if m == nil || m.db == nil {
		return fmt.Errorf("database is not initialized")
	}

	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Exec executes a write operation with context propagation.
func (m *Manager) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	if m == nil || m.db == nil {
		return pgconn.CommandTag{}, fmt.Errorf("database is not initialized")
	}

	cmd, err := m.db.Exec(ctx, query, args...)
	if err != nil {

		return pgconn.CommandTag{}, err
	}

	return cmd, nil
}

// Query executes a read operation with context propagation.
func (m *Manager) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	if m == nil || m.db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	rows, err := m.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

// QueryRow executes a single-row read with context propagation.
func (m *Manager) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if m == nil || m.db == nil {
		return nil
	}

	return m.db.QueryRow(ctx, query, args...)
}

func queryOperation(query string) string {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return "unknown"
	}
	parts := strings.Fields(trimmed)
	if len(parts) == 0 {
		return "unknown"
	}
	return strings.ToUpper(parts[0])
}

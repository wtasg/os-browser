package database

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wtasg/os-browser/src/server/config"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const defaultRecentLimit = 50

type Store interface {
	Ping(ctx context.Context) error
	AddRecent(ctx context.Context, path, fileType string) error
	ListRecent(ctx context.Context, limit int) ([]RecentFile, error)
	PruneRecent(ctx context.Context, limit int) error

	// Favorites extensions (plan.md §15)
	AddFavorite(ctx context.Context, path, name, fileType string) (*Favorite, error)
	RemoveFavorite(ctx context.Context, id int64) error
	ListFavorites(ctx context.Context) ([]Favorite, error)
	IsFavorite(ctx context.Context, path string) (bool, error)

	SetSetting(ctx context.Context, key string, value any) error
	GetSetting(ctx context.Context, key string) (json.RawMessage, bool, error)
	ListSettings(ctx context.Context) (map[string]json.RawMessage, error)
	Close()
}
type PostgresStore struct {
	pool *pgxpool.Pool
}

// Compile-time check: PostgresStore satisfies Store.
var _ Store = (*PostgresStore)(nil)

type options struct {
	maxConns        int32
	connectTimeout  time.Duration
	attempts        int
	applyMigrations bool
}

type Option func(*options)

func WithMaxConns(n int32) Option {
	return func(o *options) { o.maxConns = n }
}

func WithConnectTimeout(d time.Duration) Option {
	return func(o *options) { o.connectTimeout = d }
}

func WithRetryAttempts(n int) Option {
	return func(o *options) { o.attempts = n }
}

func WithMigrations(apply bool) Option {
	return func(o *options) { o.applyMigrations = apply }
}

func defaultOptions() options {
	return options{
		maxConns:        10,
		connectTimeout:  10 * time.Second,
		attempts:        3,
		applyMigrations: true,
	}
}

// Connect opens a PostgreSQL pool from the database config, retrying with
// bounded attempts, and applies migrations by default. It returns a clean
// error when the database is unreachable.
func Connect(ctx context.Context, cfg config.Database, opts ...Option) (*PostgresStore, error) {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	poolCfg, err := pgxpool.ParseConfig(databaseURL(cfg))
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	poolCfg.MaxConns = o.maxConns
	poolCfg.ConnConfig.ConnectTimeout = o.connectTimeout

	var pool *pgxpool.Pool
	var lastErr error
	for attempt := 1; attempt <= o.attempts; attempt++ {
		p, err := pgxpool.NewWithConfig(ctx, poolCfg)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
			continue
		}
		pingCtx, cancel := context.WithTimeout(ctx, o.connectTimeout)
		err = p.Ping(pingCtx)
		cancel()
		if err == nil {
			pool = p
			break
		}
		p.Close()
		lastErr = err
		if attempt < o.attempts {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
	}
	if pool == nil {
		return nil, fmt.Errorf("connect to postgres: %w", lastErr)
	}

	s := &PostgresStore{pool: pool}
	if o.applyMigrations {
		if err := s.Migrate(ctx); err != nil {
			pool.Close()
			return nil, fmt.Errorf("run migrations: %w", err)
		}
	}
	return s, nil
}

func databaseURL(cfg config.Database) string {
	u := url.URL{
		Scheme: "postgresql",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:   "/" + cfg.Name,
	}
	return u.String()
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *PostgresStore) Close() {
	s.pool.Close()
}

// Migrate applies embedded migrations that have not yet been recorded in
// schema_migrations, each inside its own transaction. Safe to run repeatedly.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	applied := map[string]bool{}
	rows, err := s.pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("list applied migrations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return err
		}
		applied[v] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}

	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("glob migrations: %w", err)
	}
	sort.Strings(names)

	for _, name := range names {
		version := name[len("migrations/"):]
		if applied[version] {
			continue
		}
		sql, err := migrationsFS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", version, err)
		}
		if err := s.applyMigration(ctx, version, string(sql)); err != nil {
			return err
		}
	}
	return nil
}

func (s *PostgresStore) applyMigration(ctx context.Context, version, sql string) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection for migration %s: %w", version, err)
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", version, err)
	}
	// Multi-statement SQL via the simple protocol (pgx extended protocol
	// rejects multiple commands in one Exec).
	if _, err := tx.Conn().PgConn().Exec(ctx, sql).ReadAll(); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("apply migration %s: %w", version, err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("record migration %s: %w", version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", version, err)
	}
	return nil
}

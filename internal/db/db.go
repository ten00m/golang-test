package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ten00m/golang-test/internal/config"
)

func Connect(ctx context.Context, cfg config.DBConfig) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.ConnString())
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	const migration = `
        CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
        CREATE TABLE IF NOT EXISTS wallets (
            wallet_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            balance NUMERIC(20,2) NOT NULL DEFAULT 0
        );
    `

	if _, err := pool.Exec(ctx, migration); err != nil {
		return fmt.Errorf("apply migration: %w", err)
	}

	return nil
}

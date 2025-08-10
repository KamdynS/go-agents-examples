//go:build adapters_pgvector

package store

import (
	"context"
	"fmt"

	pgvectorstore "github.com/KamdynS/go-agents/memory/vector/pgvector"
	"github.com/jackc/pgx/v5"
)

func MustConnect(ctx context.Context, url string) *pgx.Conn {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		panic(fmt.Errorf("connect postgres: %w", err))
	}
	return conn
}

func EnsureSchema(ctx context.Context, conn *pgx.Conn, table string) error {
	_, _ = conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector")
	_, err := conn.Exec(ctx, fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            id text PRIMARY KEY,
            content text NOT NULL,
            embedding vector(1536)
        )`, table))
	return err
}

func NewVector(conn *pgx.Conn, table string) *pgvectorstore.Store {
	return pgvectorstore.New(conn, table)
}

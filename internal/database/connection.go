package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Connection *pgxpool.Pool
	Queries    *Queries
}

func NewDatabaseConnection(ctx context.Context, connectionString string) (*DB, error) {
	if connectionString == "" {
		return nil, errors.New("DB_URL required")
	}
	conn, err := pgxpool.New(ctx, connectionString)
	if err != nil {
		return nil, err
	}

	q := New(conn)
	return &DB{
		Connection: conn,
		Queries:    q,
	}, nil
}

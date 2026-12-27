// Package pgbox
package pgbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func InitPostgresContainer(ctx context.Context) (*postgres.PostgresContainer, error) {
	pgc, err := postgres.Run(ctx,
		"postgres:latest",
		postgres.BasicWaitStrategies(),
	)

	return pgc, err
}

func StopPostgresContainer(pgc *postgres.PostgresContainer) error {
	ctx := context.Background()

	deadline := 30 * time.Second
	return pgc.Stop(ctx, &deadline)
}

func GetPostgresConnection(ctx context.Context, pgc *postgres.PostgresContainer) (*pgx.Conn, error) {
	connString, err := pgc.ConnectionString(ctx)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	return conn, nil
}

func ExecuteCommand(ctx context.Context, pgc *postgres.PostgresContainer, sql string, arguments ...any) (err error) {
	conn, err := GetPostgresConnection(ctx, pgc)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	defer func() {
		closeErr := conn.Close(ctx)

		if closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close connection: %w", closeErr))
		}
	}()

	_, err = conn.Exec(ctx, sql, arguments...)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

func ExecuteQuery(ctx context.Context, pgc *postgres.PostgresContainer, sql string, arguments ...any) (pgx.Rows, error) {
	conn, err := GetPostgresConnection(ctx, pgc)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	defer func() {
		closeErr := conn.Close(ctx)

		if closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close connection: %w", closeErr))
		}
	}()

	rows, err := conn.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	return rows, nil
}

func ExecuteQueryAndCollectRows[T any](ctx context.Context, pgc *postgres.PostgresContainer, sql string, arguments ...any) ([]T, error) {
	conn, err := GetPostgresConnection(ctx, pgc)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	defer func() {
		closeErr := conn.Close(ctx)

		if closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close connection: %w", closeErr))
		}
	}()

	rows, err := conn.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	entries, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	return entries, nil
}

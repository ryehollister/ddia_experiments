// Package pgbox
package pgbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func InitPostgresContainer() (*postgres.PostgresContainer, error) {
	ctx := context.Background()

	pgc, err := postgres.Run(ctx,
		"postgres:latest",
		postgres.BasicWaitStrategies(),
	)

	return pgc, err
}

func GetPostgresConnection(pgc *postgres.PostgresContainer) (*pgx.Conn, error) {
	ctx := context.Background()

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

func ExecuteCommand(pgc *postgres.PostgresContainer, sql string, arguments ...any) (err error) {
	ctx := context.Background()

	conn, err := GetPostgresConnection(pgc)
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

func ExecuteQuery(pgc *postgres.PostgresContainer, sql string, arguments ...any) (pgx.Rows, error) {
	ctx := context.Background()

	conn, err := GetPostgresConnection(pgc)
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

func ExecuteQueryAndCollectRows[T any](pgc *postgres.PostgresContainer, sql string, arguments ...any) ([]T, error) {
	ctx := context.Background()

	conn, err := GetPostgresConnection(pgc)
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

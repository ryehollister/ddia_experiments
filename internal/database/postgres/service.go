// Package postgres
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func InitPostgresContainer() (*postgres.PostgresContainer, error) {
	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:latest",
		postgres.BasicWaitStrategies(),
	)

	return postgresContainer, err
}

func GetPostgresConnection(postgresContainer *postgres.PostgresContainer) (*pgx.Conn, error) {
	ctx := context.Background()

	connString, err := postgresContainer.ConnectionString(ctx)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return conn, nil
}

func ExecuteCommand(postgresContainer *postgres.PostgresContainer, sql string, arguments ...any) error {
	ctx := context.Background()

	conn, err := GetPostgresConnection(postgresContainer)
	if err != nil {
		return fmt.Errorf("unexpected error - %v", err)
	}

	_, err = conn.Exec(ctx, sql, arguments...)
	if err != nil {
		return fmt.Errorf("unexpected error - %v", err)
	}

	return nil
}

func ExecuteQuery(postgresContainer *postgres.PostgresContainer, sql string, arguments ...any) (pgx.Rows, error) {
	ctx := context.Background()

	conn, err := GetPostgresConnection(postgresContainer)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	rows, err := conn.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return rows, nil
}

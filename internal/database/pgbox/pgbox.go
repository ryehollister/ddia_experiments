// Package pgbox
package pgbox

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type PgBox struct {
	container *postgres.PostgresContainer
	conn      *pgx.Conn
}

func InitPgBox(ctx context.Context) (*PgBox, error) {
	pgc, err := postgres.Run(ctx,
		"postgres:latest",
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	connString, err := pgc.ConnectionString(ctx)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	pgb := PgBox{
		container: pgc,
		conn:      conn,
	}

	return &pgb, err
}

func (pgb *PgBox) Stop() error {
	ctx := context.Background()

	deadline := 30 * time.Second
	return pgb.container.Stop(ctx, &deadline)
}

func (pgb *PgBox) ExecuteCommand(ctx context.Context, sql string, arguments ...any) (err error) {
	_, err = pgb.conn.Exec(ctx, sql, arguments...)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

func (pgb *PgBox) ExecuteQuery(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	rows, err := pgb.conn.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	return rows, nil
}

func ExecuteQueryAndCollectRows[T any](ctx context.Context, pgb *PgBox, sql string, arguments ...any) ([]T, error) {
	rows, err := pgb.conn.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	entries, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	return entries, nil
}

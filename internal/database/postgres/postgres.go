// Package postgres
package postgres

import (
	"context"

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

// Package postgres
package postgres

import (
	"context"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func InitPostgresContainer() (*postgres.PostgresContainer, error) {
	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.BasicWaitStrategies(),
	)

	return postgresContainer, err
}

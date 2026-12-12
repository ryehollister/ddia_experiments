// Package career
package career

import (
	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateUsersTable(postgresContainer *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE users_table (
			user_id int PRIMARY KEY
	)`

	return pgbox.ExecuteCommand(postgresContainer, cmd)
}

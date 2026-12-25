// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreatePosition(pgc *postgres.PostgresContainer, userID int, p Position) error {
	sql := `
		INSERT INTO positions_table (
			user_id,
			job_title,
			organization
		)
		VALUES ($1, $2, $3)
	`

	err := pgbox.ExecuteCommand(pgc, sql, userID, p.JobTitle, p.Organization)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

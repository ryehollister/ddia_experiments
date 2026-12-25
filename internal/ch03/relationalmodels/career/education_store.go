// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateEducation(pgc *postgres.PostgresContainer, userID int, e Education) error {
	sql := `
		INSERT INTO education_table (
			user_id,
			school_name,
			start_year,
			end_year
		)
		VALUES ($1, $2, $3, $4)
	`

	err := pgbox.ExecuteCommand(pgc, sql, userID, e.SchoolName, e.StartYear, e.EndYear)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

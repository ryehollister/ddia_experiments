// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func UpsertEducation(pgc *postgres.PostgresContainer, userID int, e Education) error {
	sql := `
		INSERT INTO education_table (
			user_id,
			school_name,
			start_year,
			end_year
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE
		SET
			school_name = EXCLUDED.school_name,
			start_year = EXCLUDED.start_year,
			end_year = EXCLUDED.end_year;
	`

	err := pgbox.ExecuteCommand(pgc, sql, userID, e.SchoolName, e.StartYear, e.EndYear)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func GetEducation(pgc *postgres.PostgresContainer, userID int) (*Education, error) {
	sql := `
		SELECT * FROM education_table
			WHERE user_id=$1
	`

	education, err := pgbox.ExecuteQueryAndCollectRows[Education](pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(education) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &education[0], nil
}

func DeleteEducation(pgc *postgres.PostgresContainer, userID int) error {
	sql := `
		DELETE FROM education_table 
			WHERE user_id=$1
	`

	err := pgbox.ExecuteCommand(pgc, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

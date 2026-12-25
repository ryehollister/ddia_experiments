// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateContactInfo(pgc *postgres.PostgresContainer, userID int, c ContactInfo) error {
	sql := `
		INSERT INTO contact_info_table (
			user_id,
			type,
			url
		)
		VALUES ($1, $2, $3)
	`

	err := pgbox.ExecuteCommand(pgc, sql, userID, c.Type, c.URL)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateRegion(pgc *postgres.PostgresContainer, region Region) error {
	sql := `
		INSERT INTO regions_table (
			id,
			region_name
		)
		VALUES ($1, $2)
	`

	err := pgbox.ExecuteCommand(pgc, sql, region.ID, region.RegionName)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

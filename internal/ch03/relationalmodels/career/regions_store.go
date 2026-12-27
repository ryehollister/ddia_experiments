// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func UpsertRegion(ctx context.Context, pgc *postgres.PostgresContainer, region Region) error {
	sql := `
		INSERT INTO regions_table (
			id,
			region_name
		)
		VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE
		SET
			region_name = EXCLUDED.region_name;
	`

	err := pgbox.ExecuteCommand(ctx, pgc, sql, region.ID, region.RegionName)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func GetRegion(ctx context.Context, pgc *postgres.PostgresContainer, id int) (*Region, error) {
	sql := `
		SELECT * FROM regions_table 
			WHERE id=$1
	`

	regions, err := pgbox.ExecuteQueryAndCollectRows[Region](ctx, pgc, sql, id)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(regions) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &regions[0], nil
}

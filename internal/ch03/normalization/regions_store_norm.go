// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/pgbox"
)

func UpsertRegion(ctx context.Context, pgb *pgbox.PgBox, region RegionRow) error {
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

	err := pgb.ExecuteCommand(ctx, sql, region.ID, region.RegionName)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func GetRegion(ctx context.Context, pgb *pgbox.PgBox, id int) (*RegionRow, error) {
	sql := `
		SELECT * FROM regions_table 
			WHERE id=$1
	`

	regions, err := pgbox.ExecuteQueryAndCollectRows[RegionRow](ctx, pgb, sql, id)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(regions) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &regions[0], nil
}

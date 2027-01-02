// Package career
package career

import (
	"context"
	"fmt"
	"strings"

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

func BulkUpsertRegions(ctx context.Context, pgb *pgbox.PgBox, regions []RegionRow) error {
	if len(regions) == 0 {
		return nil
	}

	const batchSize = 500
	const colsPerRow = 2

	for start := 0; start < len(regions); start += batchSize {
		end := min(start+batchSize, len(regions))
		chunk := regions[start:end]

		var b strings.Builder
		b.WriteString(`
			INSERT INTO regions_table (
				id,
				region_name
			)
			VALUES
		`)

		args := make([]any, 0, len(chunk)*colsPerRow)
		for i, region := range chunk {
			if i > 0 {
				b.WriteString(",\n")
			}

			base := i * colsPerRow
			fmt.Fprintf(&b, "($%d, $%d)",
				base+1, base+2,
			)
			args = append(args, region.ID, region.RegionName)
		}

		b.WriteString(`
			ON CONFLICT (id) DO UPDATE
			SET
				region_name = EXCLUDED.region_name;
		`)

		err := pgb.ExecuteCommand(ctx, b.String(), args...)
		if err != nil {
			return fmt.Errorf("failed to bulk upsert regions")
		}
	}

	return nil
}

func GetRegions(ctx context.Context, pgb *pgbox.PgBox) ([]RegionRow, error) {
	sql := `
		SELECT * FROM regions_table 
	`

	regions, err := pgbox.ExecuteQueryAndCollectRows[RegionRow](ctx, pgb, sql)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return regions, nil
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

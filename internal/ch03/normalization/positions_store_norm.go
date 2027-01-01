// Package career
package career

import (
	"context"
	"fmt"
	"strings"

	"ddia_experiments/internal/database/pgbox"
)

func UpsertPosition(ctx context.Context, pgb *pgbox.PgBox, userID int, p PositionRow) error {
	sql := `
		INSERT INTO positions_table (
			user_id,
			id,
			job_title,
			organization
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET
			user_id = EXCLUDED.user_id,
			job_title = EXCLUDED.job_title,
			organization = EXCLUDED.organization;
	`

	err := pgb.ExecuteCommand(ctx, sql, userID, p.ID, p.JobTitle, p.Organization)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func BulkUpsertPositions(ctx context.Context, pgb *pgbox.PgBox, positions []PositionRow) error {
	if len(positions) == 0 {
		return nil
	}

	const batchSize = 500
	const colsPerRow = 4

	for start := 0; start < len(positions); start += batchSize {
		end := min(start+batchSize, len(positions))
		chunk := positions[start:end]

		var b strings.Builder
		b.WriteString(`
			INSERT INTO positions_table (
				user_id,
				id,
				job_title,
				organization
			)
			VALUES
		`)

		args := make([]any, 0, len(chunk)*colsPerRow)
		for i, position := range chunk {
			if i > 0 {
				b.WriteString(",\n")
			}

			base := i * colsPerRow
			fmt.Fprintf(&b, "($%d, $%d, $%d, $%d)",
				base+1, base+2, base+3, base+4,
			)
			args = append(args, position.UserID, position.ID, position.JobTitle, position.Organization)
		}

		b.WriteString(`
			ON CONFLICT (user_id) DO UPDATE
			SET
				user_id = EXCLUDED.user_id,
				job_title = EXCLUDED.job_title,
				organization = EXCLUDED.organization;
		`)

		err := pgb.ExecuteCommand(ctx, b.String(), args...)
		if err != nil {
			return fmt.Errorf("failed to bulk upsert positions")
		}
	}

	return nil
}

func GetPositions(ctx context.Context, pgb *pgbox.PgBox, userID int) (*[]PositionRow, error) {
	sql := `
		SELECT * FROM positions_table
			WHERE user_id=$1
	`

	positions, err := pgbox.ExecuteQueryAndCollectRows[PositionRow](ctx, pgb, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &positions, nil
}

func DeletePositions(ctx context.Context, pgb *pgbox.PgBox, userID int) error {
	sql := `
		DELETE FROM positions_table 
			WHERE user_id=$1
	`

	err := pgb.ExecuteCommand(ctx, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func UpsertPosition(ctx context.Context, pgc *postgres.PostgresContainer, userID int, p Position) error {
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

	err := pgbox.ExecuteCommand(ctx, pgc, sql, userID, p.ID, p.JobTitle, p.Organization)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func GetPositions(ctx context.Context, pgc *postgres.PostgresContainer, userID int) (*[]Position, error) {
	sql := `
		SELECT * FROM positions_table
			WHERE user_id=$1
	`

	positions, err := pgbox.ExecuteQueryAndCollectRows[Position](ctx, pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &positions, nil
}

func DeletePositions(ctx context.Context, pgc *postgres.PostgresContainer, userID int) error {
	sql := `
		DELETE FROM positions_table 
			WHERE user_id=$1
	`

	err := pgbox.ExecuteCommand(ctx, pgc, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

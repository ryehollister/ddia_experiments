// Package career
package career

import (
	"context"
	"encoding/json"
	"fmt"

	"ddia_experiments/internal/database/pgbox"
)

func UpsertUserDenormalized(ctx context.Context, pgb *pgbox.PgBox, user User) error {
	positionsJSON, err := json.Marshal(user.Positions)
	if err != nil {
		return fmt.Errorf("marshal positions: %w", err)
	}

	sql := `
		INSERT INTO users_table_denorm (
			user_id,
			first_name,
			last_name,
			photo_url,
			headline,
			region_name,
			positions
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE
		SET
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			photo_url = EXCLUDED.photo_url,
			headline = EXCLUDED.headline,
			region_name = EXCLUDED.region_name,
			positions = EXCLUDED.positions;
	`

	return pgb.ExecuteCommand(ctx, sql, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.RegionName, positionsJSON)
}

func GetUserDenormalized(ctx context.Context, pgb *pgbox.PgBox, userID int) (*User, error) {
	sql := `
		SELECT * FROM users_table_denorm 
			WHERE user_id=$1
	`

	users, err := pgbox.ExecuteQueryAndCollectRows[User](ctx, pgb, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(users) == 0 {
		return nil, nil
	}

	return &users[0], nil
}

func DeleteUserDenormalized(ctx context.Context, pgb *pgbox.PgBox, userID int) error {
	err := DeletePositions(ctx, pgb, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	sql := `
		DELETE FROM users_table_denorm 
			WHERE user_id=$1
	`

	err = pgb.ExecuteCommand(ctx, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

// Package career
package career

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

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

func BulkUpsertUsersDenormalized(ctx context.Context, pgb *pgbox.PgBox, users []User) error {
	if len(users) == 0 {
		return nil
	}

	const batchSize = 500
	const colsPerRow = 7

	for start := 0; start < len(users); start += batchSize {
		end := min(start+batchSize, len(users))
		chunk := users[start:end]

		var b strings.Builder
		b.WriteString(`
			INSERT INTO users_table_denorm (
				user_id,
				first_name,
				last_name,
				photo_url,
				headline,
				region_name,
				positions
			)
			VALUES
		`)

		args := make([]any, 0, len(chunk)*colsPerRow)
		for i, user := range chunk {
			if i > 0 {
				b.WriteString(",\n")
			}

			positionsJSON, err := json.Marshal(user.Positions)
			if err != nil {
				return fmt.Errorf("marshal positions for user %d: %w", user.UserID, err)
			}

			base := i * colsPerRow
			fmt.Fprintf(&b, "($%d, $%d, $%d, $%d, $%d, $%d, $%d)",
				base+1, base+2, base+3, base+4, base+5, base+6, base+7,
			)
			args = append(args, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.RegionName, positionsJSON)
		}

		b.WriteString(`
			ON CONFLICT (user_id) DO UPDATE
			SET
				first_name = EXCLUDED.first_name,
				last_name = EXCLUDED.last_name,
				photo_url = EXCLUDED.photo_url,
				headline = EXCLUDED.headline,
				region_name = EXCLUDED.region_name,
				positions = EXCLUDED.positions;
		`)

		err := pgb.ExecuteCommand(ctx, b.String(), args...)
		if err != nil {
			return fmt.Errorf("failed to bulk upsert denormalized users")
		}
	}

	return nil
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

func GetUsersInRegionDenormalized(ctx context.Context, pgb *pgbox.PgBox, regionName string) ([]User, error) {
	sql := `
		SELECT * FROM users_table_denorm 
			WHERE region_name=$1
	`

	users, err := pgbox.ExecuteQueryAndCollectRows[User](ctx, pgb, sql, regionName)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(users) == 0 {
		return nil, nil
	}

	return users, nil
}

func DeleteUserDenormalized(ctx context.Context, pgb *pgbox.PgBox, userID int) error {
	sql := `
		DELETE FROM users_table_denorm 
			WHERE user_id=$1
	`

	err := pgb.ExecuteCommand(ctx, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

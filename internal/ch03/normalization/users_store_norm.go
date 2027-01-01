// Package career
package career

import (
	"context"
	"fmt"
	"strings"

	"ddia_experiments/internal/database/pgbox"
)

func UpsertUser(ctx context.Context, pgb *pgbox.PgBox, user NormalizedUser) error {
	err := UpsertRegion(ctx, pgb, user.Region)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	sql := `
		INSERT INTO users_table (
			user_id,
			first_name,
			last_name,
			photo_url,
			headline,
			region_id
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO UPDATE
		SET
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			photo_url = EXCLUDED.photo_url,
			headline = EXCLUDED.headline,
			region_id = EXCLUDED.region_id;
	`

	err = pgb.ExecuteCommand(ctx, sql, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.Region.ID)
	if err != nil {
		return fmt.Errorf("failed to upsert user %w", err)
	}

	for _, p := range user.Positions {
		err = UpsertPosition(ctx, pgb, user.UserID, p)
		if err != nil {
			return fmt.Errorf("failed to upsert position %w", err)
		}
	}

	return nil
}

func BulkUpsertUsers(ctx context.Context, pgb *pgbox.PgBox, users []NormalizedUser, regions []RegionRow) error {
	if len(users) == 0 {
		return nil
	}

	err := BulkUpsertRegions(ctx, pgb, regions)
	if err != nil {
		return fmt.Errorf("failed to bulk update regions")
	}

	const batchSize = 500
	const colsPerRow = 6

	for start := 0; start < len(users); start += batchSize {
		end := min(start+batchSize, len(users))
		chunk := users[start:end]

		var b strings.Builder
		b.WriteString(`
			INSERT INTO users_table (
				user_id,
				first_name,
				last_name,
				photo_url,
				headline,
				region_id
			)
			VALUES
		`)

		args := make([]any, 0, len(chunk)*colsPerRow)
		for i, user := range chunk {
			if i > 0 {
				b.WriteString(",\n")
			}

			base := i * colsPerRow
			fmt.Fprintf(&b, "($%d, $%d, $%d, $%d, $%d, $%d)",
				base+1, base+2, base+3, base+4, base+5, base+6,
			)
			args = append(args, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.Region.ID)
		}

		b.WriteString(`
			ON CONFLICT (user_id) DO UPDATE
			SET
				first_name = EXCLUDED.first_name,
				last_name = EXCLUDED.last_name,
				photo_url = EXCLUDED.photo_url,
				headline = EXCLUDED.headline,
				region_id = EXCLUDED.region_id;
		`)

		err := pgb.ExecuteCommand(ctx, b.String(), args...)
		if err != nil {
			return fmt.Errorf("failed to bulk upsert users")
		}
	}

	positionsCount := 0
	for _, u := range users {
		positionsCount += len(u.Positions)
	}

	positions := make([]PositionRow, 0, positionsCount)
	for _, u := range users {
		positions = append(positions, u.Positions...)
	}

	err = BulkUpsertPositions(ctx, pgb, positions)
	if err != nil {
		return fmt.Errorf("failed to bulk update positions")
	}

	return nil
}

func GetUser(ctx context.Context, pgb *pgbox.PgBox, userID int) (*User, error) {
	user := User{
		UserID: userID,
	}

	sql := `
		SELECT * FROM users_table 
			WHERE user_id=$1
	`

	users, err := pgbox.ExecuteQueryAndCollectRows[UserRow](ctx, pgb, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(users) == 0 {
		return nil, nil
	}

	user.FirstName = users[0].FirstName
	user.LastName = users[0].LastName
	user.PhotoURL = users[0].PhotoURL
	user.Headline = users[0].Headline
	regionID := users[0].RegionID

	region, err := GetRegion(ctx, pgb, regionID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.RegionName = region.RegionName

	positions, err := GetPositions(ctx, pgb, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	for _, p := range *positions {
		user.Positions = append(user.Positions, Position{
			JobTitle:     p.JobTitle,
			Organization: p.Organization,
		})
	}

	return &user, nil
}

func DeleteUser(ctx context.Context, pgb *pgbox.PgBox, userID int) error {
	err := DeletePositions(ctx, pgb, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	sql := `
		DELETE FROM users_table 
			WHERE user_id=$1
	`

	err = pgb.ExecuteCommand(ctx, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

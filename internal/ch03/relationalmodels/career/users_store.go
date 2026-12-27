// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func UpsertUser(ctx context.Context, pgc *postgres.PostgresContainer, user User) error {
	err := UpsertRegion(ctx, pgc, user.Region)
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

	err = pgbox.ExecuteCommand(ctx, pgc, sql, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.Region.ID)
	if err != nil {
		return fmt.Errorf("failed to upsert user %w", err)
	}

	for _, p := range user.Positions {
		err = UpsertPosition(ctx, pgc, user.UserID, p)
		if err != nil {
			return fmt.Errorf("failed to upsert position %w", err)
		}
	}

	err = UpsertEducation(ctx, pgc, user.UserID, user.Education)
	if err != nil {
		return fmt.Errorf("failed to upsert education %w", err)
	}

	err = UpsertContactInfo(ctx, pgc, user.UserID, user.ContactInfo)
	if err != nil {
		return fmt.Errorf("failed to upsert contact info %w", err)
	}

	return nil
}

func GetUser(ctx context.Context, pgc *postgres.PostgresContainer, userID int) (*User, error) {
	user := User{
		UserID: userID,
	}

	sql := `
		SELECT * FROM users_table 
			WHERE user_id=$1
	`

	users, err := pgbox.ExecuteQueryAndCollectRows[UserRow](ctx, pgc, sql, userID)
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
	user.Region.ID = users[0].RegionID

	region, err := GetRegion(ctx, pgc, user.Region.ID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Region = *region

	positions, err := GetPositions(ctx, pgc, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Positions = *positions

	education, err := GetEducation(ctx, pgc, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Education = *education

	contactInfo, err := GetContactInfo(ctx, pgc, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	user.ContactInfo = *contactInfo

	return &user, nil
}

func DeleteUser(ctx context.Context, pgc *postgres.PostgresContainer, userID int) error {
	err := DeletePositions(ctx, pgc, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	err = DeleteEducation(ctx, pgc, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	err = DeleteContactInfo(ctx, pgc, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	sql := `
		DELETE FROM users_table 
			WHERE user_id=$1
	`

	err = pgbox.ExecuteCommand(ctx, pgc, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

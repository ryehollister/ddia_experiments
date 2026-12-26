// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func UpsertUser(pgc *postgres.PostgresContainer, user User) error {
	err := UpsertRegion(pgc, user.Region)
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

	err = pgbox.ExecuteCommand(pgc, sql, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.Region.ID)
	if err != nil {
		return fmt.Errorf("failed to upsert user %w", err)
	}

	for _, p := range user.Positions {
		err = UpsertPosition(pgc, user.UserID, p)
		if err != nil {
			return fmt.Errorf("failed to upsert position %w", err)
		}
	}

	err = UpsertEducation(pgc, user.UserID, user.Education)
	if err != nil {
		return fmt.Errorf("failed to upsert education %w", err)
	}

	err = UpsertContactInfo(pgc, user.UserID, user.ContactInfo)
	if err != nil {
		return fmt.Errorf("failed to upsert contact info %w", err)
	}

	return nil
}

func GetUser(pgc *postgres.PostgresContainer, userID int) (*User, error) {
	user := User{
		UserID: userID,
	}

	sql := `
		SELECT * FROM users_table 
			WHERE user_id=$1
	`

	users, err := pgbox.ExecuteQueryAndCollectRows[UserRow](pgc, sql, userID)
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

	region, err := GetRegion(pgc, user.Region.ID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Region = *region

	positions, err := GetPositions(pgc, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Positions = *positions

	education, err := GetEducation(pgc, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Education = *education

	contactInfo, err := GetContactInfo(pgc, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %w", err)
	}

	user.ContactInfo = *contactInfo

	return &user, nil
}

func DeleteUser(pgc *postgres.PostgresContainer, userID int) error {
	err := DeletePositions(pgc, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	err = DeleteEducation(pgc, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	err = DeleteContactInfo(pgc, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	sql := `
		DELETE FROM users_table 
			WHERE user_id=$1
	`

	err = pgbox.ExecuteCommand(pgc, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

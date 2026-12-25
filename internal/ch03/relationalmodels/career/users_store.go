// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateUser(pgc *postgres.PostgresContainer, user User) error {
	err := CreateRegion(pgc, user.Region)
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
	`

	err = pgbox.ExecuteCommand(pgc, sql, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.Region.ID)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	for _, p := range user.Positions {
		err = CreatePosition(pgc, user.UserID, p)
		if err != nil {
			return fmt.Errorf("unexpected error %w", err)
		}
	}

	err = CreateEducation(pgc, user.UserID, user.Education)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	err = CreateContactInfo(pgc, user.UserID, user.ContactInfo)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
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
		return nil, fmt.Errorf("unexpected error - %v", err)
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

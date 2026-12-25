// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateUser(pgc *postgres.PostgresContainer, user User) error {
	CreateRegion(pgc, user.Region)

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

	err := pgbox.ExecuteCommand(pgc, sql, user.UserID, user.FirstName, user.LastName, user.PhotoURL, user.Headline, user.Region.ID)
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

	sql = `
		SELECT * FROM regions_table 
			WHERE id=$1
	`

	regions, err := pgbox.ExecuteQueryAndCollectRows[Region](pgc, sql, user.Region.ID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(regions) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Region.RegionName = regions[0].RegionName

	sql = `
		SELECT * FROM positions_table 
			WHERE user_id=$1
	`

	positions, err := pgbox.ExecuteQueryAndCollectRows[Position](pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Positions = make([]Position, len(positions))

	for i := range user.Positions {
		user.Positions[i].UserID = user.UserID
		user.Positions[i].JobTitle = positions[i].JobTitle
		user.Positions[i].Organization = positions[i].Organization
	}

	sql = `
		SELECT * FROM education_table 
			WHERE user_id=$1
	`

	educations, err := pgbox.ExecuteQueryAndCollectRows[Education](pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(educations) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Education.UserID = userID
	user.Education.SchoolName = educations[0].SchoolName
	user.Education.StartYear = educations[0].StartYear
	user.Education.EndYear = educations[0].EndYear

	sql = `
		SELECT * FROM contact_info_table 
			WHERE user_id=$1
	`

	contactInfos, err := pgbox.ExecuteQueryAndCollectRows[ContactInfo](pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(contactInfos) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.ContactInfo.UserID = userID
	user.ContactInfo.Type = contactInfos[0].Type
	user.ContactInfo.URL = contactInfos[0].URL

	return &user, nil
}

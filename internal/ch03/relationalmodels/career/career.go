// Package career
package career

import (
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

/**
*
*  - CRUD each table
*  - Master CRUD
*  -
*  - Searches -> job title, school name, region
*
 */

type User struct {
	UserID      int         `json:"user_id"`
	FirstName   string      `json:"first_name"`
	LastName    string      `json:"last_name"`
	PhotoURL    string      `json:"photo_url"`
	Headline    string      `json:"headline"`
	Region      Region      `json:"region"`
	Positions   []Positions `json:"positions"`
	Education   Education   `json:"education"`
	ContactInfo ContactInfo `json:"contact_info"`
}

type UserRow struct {
	UserID    int    `db:"user_id"`
	FirstName string `db:"first_name"`
	LastName  string `db:"last_name"`
	PhotoURL  string `db:"photo_url"`
	Headline  string `db:"headline"`
	RegionID  int    `db:"region_id"`
}

type Region struct {
	ID         int    `db:"id" json:"id"`
	RegionName string `db:"region_name" json:"region_name"`
}

type Positions struct {
	UserID       int    `db:"user_id" json:"user_id"`
	JobTitle     string `db:"job_title" json:"job_title"`
	Organization string `db:"organization" json:"organization"`
}

type Education struct {
	UserID     int    `db:"user_id" json:"user_id"`
	SchoolName string `db:"school_name" json:"school_name"`
	StartYear  int    `db:"start_year" json:"start"`
	EndYear    int    `db:"end_year" json:"end"`
}

type ContactInfo struct {
	UserID int    `db:"user_id" json:"user_id"`
	Type   string `db:"type" json:"type"`
	URL    string `db:"url" json:"url"`
}

func CreateUser(pgc *postgres.PostgresContainer, user User) error {
	sql := `
		INSERT INTO regions_table (
			id,
			region_name
		)
		VALUES ($1, $2)
	`

	err := pgbox.ExecuteCommand(pgc, sql, user.Region.ID, user.Region.RegionName)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	sql = `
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

	sql = `
		INSERT INTO positions_table (
			user_id,
			job_title,
			organization
		)
		VALUES ($1, $2, $3)
	`

	for _, p := range user.Positions {
		err = pgbox.ExecuteCommand(pgc, sql, user.UserID, p.JobTitle, p.Organization)
		if err != nil {
			return fmt.Errorf("unexpected error %w", err)
		}
	}

	sql = `
		INSERT INTO education_table (
			user_id,
			school_name,
			start_year,
			end_year
		)
		VALUES ($1, $2, $3, $4)
	`

	err = pgbox.ExecuteCommand(pgc, sql, user.UserID, user.Education.SchoolName, user.Education.StartYear, user.Education.EndYear)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	sql = `
		INSERT INTO contact_info_table (
			user_id,
			type,
			url
		)
		VALUES ($1, $2, $3)
	`

	err = pgbox.ExecuteCommand(pgc, sql, user.UserID, user.ContactInfo.Type, user.ContactInfo.URL)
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

	fmt.Println(sql)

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

	fmt.Println(sql)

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

	fmt.Println(sql)

	positions, err := pgbox.ExecuteQueryAndCollectRows[Positions](pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	fmt.Println(positions)

	if len(positions) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Positions = make([]Positions, len(positions))

	for i := range user.Positions {
		user.Positions[i].UserID = user.UserID
		user.Positions[i].JobTitle = positions[i].JobTitle
		user.Positions[i].Organization = positions[i].Organization
	}

	sql = `
		SELECT * FROM education_table 
			WHERE user_id=$1
	`
	fmt.Println(sql)

	educations, err := pgbox.ExecuteQueryAndCollectRows[Education](pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(educations) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	user.Education.UserID = userID
	user.Education.SchoolName = educations[0].SchoolName
	user.Education.EndYear = educations[0].StartYear
	user.Education.StartYear = educations[0].EndYear

	sql = `
		SELECT * FROM contact_info_table 
			WHERE user_id=$1
	`

	fmt.Println(sql)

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

	fmt.Println(user)

	return &user, nil
}

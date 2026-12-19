// Package career
package career

import (
	"encoding/json"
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

type TableWithUserID struct {
	UserID int `db:"user_id" json:"user_id"`
}

type User struct {
	TableWithUserID
	FirstName   string      `db:"first_name" json:"first_name"`
	LastName    string      `db:"last_name" json:"last_name"`
	PhotoURL    string      `db:"photo_url" json:"photo_url"`
	Headline    string      `db:"headline" json:"headline"`
	Region      Region      `db:"region" json:"region"`
	Positions   []Positions `db:"positions" json:"positions"`
	Education   Education   `db:"education" json:"education"`
	ContactInfo ContactInfo `db:"contact_info" json:"contact_info"`
}

type Region struct {
	ID         int    `db:"id" json:"id"`
	RegionName string `db:"region_name" json:"region_name"`
}

type Positions struct {
	TableWithUserID
	JobTitle     string `db:"job_title" json:"job_title"`
	Organization string `db:"organization" json:"organization"`
}

type Education struct {
	TableWithUserID
	SchoolName string `db:"school_name" json:"school_name"`
	Start      int    `db:"start" json:"start"`
	End        int    `db:"end" json:"end"`
}

type ContactInfo struct {
	TableWithUserID
	Type string `db:"type" json:"type"`
	URL  string `db:"url" json:"url"`
}

func CreateUser(pgc *postgres.PostgresContainer, user User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("unexpected error - %v", err)
	}

	sql := fmt.Sprintf(`
		INSERT into users_table
			VALUES %s
	`, string(data))

	return pgbox.ExecuteCommand(pgc, sql)
}

func GetUser(pgc *postgres.PostgresContainer, userID string) (*User, error) {
	sql := fmt.Sprintf(`
		SELECT *  FROM users_table 
			WHERE user_id=%s
	`, userID)

	users, err := pgbox.ExecuteQueryAndCollectRows[User](pgc, sql)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &users[0], nil
}

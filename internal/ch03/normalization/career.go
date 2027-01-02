// Package career
package career

type User struct {
	UserID     int        `json:"user_id"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	PhotoURL   string     `json:"photo_url"`
	Headline   string     `json:"headline"`
	RegionName string     `json:"region"`
	Positions  []Position `json:"positions"`
}

type UserNormalized struct {
	UserID    int           `json:"user_id"`
	FirstName string        `json:"first_name"`
	LastName  string        `json:"last_name"`
	PhotoURL  string        `json:"photo_url"`
	Headline  string        `json:"headline"`
	Region    RegionRow     `json:"region"`
	Positions []PositionRow `json:"positions"`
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
	RegionName string `db:"region_name" json:"region_name"`
}

type RegionRow struct {
	ID         int    `db:"id" json:"id"`
	RegionName string `db:"region_name" json:"region_name"`
}

type Position struct {
	JobTitle     string `db:"job_title" json:"job_title"`
	Organization string `db:"organization" json:"organization"`
}

type PositionRow struct {
	ID           int    `db:"id" json:"id"`
	UserID       int    `db:"user_id" json:"user_id"`
	JobTitle     string `db:"job_title" json:"job_title"`
	Organization string `db:"organization" json:"organization"`
}

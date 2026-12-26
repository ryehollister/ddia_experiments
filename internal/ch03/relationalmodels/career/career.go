// Package career
package career

type User struct {
	UserID      int         `json:"user_id"`
	FirstName   string      `json:"first_name"`
	LastName    string      `json:"last_name"`
	PhotoURL    string      `json:"photo_url"`
	Headline    string      `json:"headline"`
	Region      Region      `json:"region"`
	Positions   []Position  `json:"positions"`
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

type Position struct {
	ID           int    `db:"id" json:"id"`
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

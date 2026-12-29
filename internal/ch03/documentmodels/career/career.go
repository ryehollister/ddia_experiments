// Package career
package career

type User struct {
	UserID      int         `dynamodbav:"userID" json:"user_id"`
	FirstName   string      `dynamodbav:"first_name" json:"first_name"`
	LastName    string      `dynamodbav:"last_name" json:"last_name"`
	PhotoURL    string      `dynamodbav:"photo_url" json:"photo_url"`
	Headline    string      `dynamodbav:"headline" json:"headline"`
	Region      Region      `dynamodbav:"region" json:"region"`
	Positions   []Position  `dynamodbav:"positions" json:"positions"`
	Education   Education   `dynamodbav:"education" json:"education"`
	ContactInfo ContactInfo `dynamodbav:"contact_info" json:"contact_info"`
}

type Region struct {
	RegionName string `dynamodbav:"region_name" db:"region_name" json:"region_name"`
}

type Position struct {
	JobTitle     string `dynamodbav:"job_title" db:"job_title" json:"job_title"`
	Organization string `dynamodbav:"organization" db:"organization" json:"organization"`
}

type Education struct {
	SchoolName string `dynamodbav:"school_name" db:"school_name" json:"school_name"`
	StartYear  int    `dynamodbav:"start" db:"start_year" json:"start"`
	EndYear    int    `dynamodbav:"end" db:"end_year" json:"end"`
}

type ContactInfo struct {
	Type string `dynamodbav:"type" db:"type" json:"type"`
	URL  string `dynamodbav:"url" db:"url" json:"url"`
}

// Package career
package career

import (
	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateTables(postgresContainer *postgres.PostgresContainer) error {
	err := CreateUsersTable(postgresContainer)
	if err != nil {
		return err
	}

	err = CreateRegionsTable(postgresContainer)
	if err != nil {
		return err
	}

	err = CreatePositionsTable(postgresContainer)
	if err != nil {
		return err
	}

	// err = CreateEducationTable(postgresContainer)
	// if err != nil {
	// 	return err
	// }
	//
	// err = CreateContactInfoTable(postgresContainer)
	// if err != nil {
	// 	return err
	// }

	return nil
}

func CreateUsersTable(postgresContainer *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE users_table (
			user_id int PRIMARY KEY,
			first_name varchar(255),
			last_name varchar(255),
			photo_url varchar(255),
			headline varchar(255)
		);
	`

	return pgbox.ExecuteCommand(postgresContainer, cmd)
}

func CreateRegionsTable(postgresContainer *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE regions_table (
			id int PRIMARY KEY,
			region_name varchar(255)
		);

		ALTER TABLE users_table
			ADD COLUMN region_id int;

		ALTER TABLE users_table
			ADD CONSTRAINT fk_users_regions
			FOREIGN KEY (region_id)
			REFERENCES regions_table(id)
	`

	return pgbox.ExecuteCommand(postgresContainer, cmd)
}

func CreatePositionsTable(postgresContainer *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE positions_table (
			id int PRIMARY KEY,
			user_id int,
			job_title varchar(255),
			organization varchar(255),
			
			CONSTRAINT fk_positions_users
			FOREIGN KEY (user_id)
			REFERENCES users_table(user_id)
		);
	`

	return pgbox.ExecuteCommand(postgresContainer, cmd)
}

func CreateEducationTable(postgresContainer *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE education_table (
			id int PRIMARY KEY,
			user_id int,
			school_name varchar(255),
			start int,
			end int,
			
			ADD CONSTRAINT fk_education_users
			FOREIGN KEY (user_id)
			REFERENCES users_table(user_id)
		);
	`

	return pgbox.ExecuteCommand(postgresContainer, cmd)
}

func CreateContactInfoTable(postgresContainer *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE contact_info_table (
			id int PRIMARY KEY,
			user_id int,
			type varchar(255),
			url varchar(255),
			
			ADD CONSTRAINT fk_contact_info_users
			FOREIGN KEY (user_id)
			REFERENCES users_table(user_id)
		);
	`

	return pgbox.ExecuteCommand(postgresContainer, cmd)
}

// Package career
package career

import (
	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateTables(pgc *postgres.PostgresContainer) error {
	err := CreateUsersTable(pgc)
	if err != nil {
		return err
	}

	err = CreateRegionsTable(pgc)
	if err != nil {
		return err
	}

	err = CreatePositionsTable(pgc)
	if err != nil {
		return err
	}

	err = CreateEducationTable(pgc)
	if err != nil {
		return err
	}

	err = CreateContactInfoTable(pgc)
	if err != nil {
		return err
	}

	return nil
}

func CreateUsersTable(pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE users_table (
			user_id int PRIMARY KEY,
			first_name varchar(255),
			last_name varchar(255),
			photo_url varchar(255),
			headline varchar(255)
		);
	`

	return pgbox.ExecuteCommand(pgc, cmd)
}

func CreateRegionsTable(pgc *postgres.PostgresContainer) error {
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
		;
	`

	return pgbox.ExecuteCommand(pgc, cmd)
}

func CreatePositionsTable(pgc *postgres.PostgresContainer) error {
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

	return pgbox.ExecuteCommand(pgc, cmd)
}

func CreateEducationTable(pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE education_table (
			id int PRIMARY KEY,
			user_id int,
			school_name varchar(255),
			start_year int,
			end_year int
		);

		ALTER TABLE education_table
			ADD CONSTRAINT fk_education_users
			FOREIGN KEY (user_id)
			REFERENCES users_table(user_id)
		;
	`

	return pgbox.ExecuteCommand(pgc, cmd)
}

func CreateContactInfoTable(pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE contact_info_table (
			id int PRIMARY KEY,
			user_id int,
			type varchar(255),
			url varchar(255)
		);

		ALTER TABLE contact_info_table
			ADD CONSTRAINT fk_contact_info_users
			FOREIGN KEY (user_id)
			REFERENCES users_table(user_id)
		;
	`

	return pgbox.ExecuteCommand(pgc, cmd)
}

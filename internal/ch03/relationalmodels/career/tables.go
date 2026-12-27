// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func CreateTables(ctx context.Context, pgc *postgres.PostgresContainer) error {
	err := CreateUsersTable(ctx, pgc)
	if err != nil {
		return err
	}

	err = CreateRegionsTable(ctx, pgc)
	if err != nil {
		return err
	}

	err = CreatePositionsTable(ctx, pgc)
	if err != nil {
		return err
	}

	err = CreateEducationTable(ctx, pgc)
	if err != nil {
		return err
	}

	err = CreateContactInfoTable(ctx, pgc)
	if err != nil {
		return err
	}

	return nil
}

func CreateUsersTable(ctx context.Context, pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE users_table (
			user_id int PRIMARY KEY,
			first_name varchar(255),
			last_name varchar(255),
			photo_url varchar(255),
			headline varchar(255)
		);
	`

	return pgbox.ExecuteCommand(ctx, pgc, cmd)
}

func CreateRegionsTable(ctx context.Context, pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE regions_table (
			id int PRIMARY KEY,
			region_name varchar(255)
		);

		ALTER TABLE users_table
			ADD COLUMN region_id int
		;

		ALTER TABLE users_table
			ADD CONSTRAINT fk_users_regions
			FOREIGN KEY (region_id)
			REFERENCES regions_table(id)
		;
	`

	return pgbox.ExecuteCommand(ctx, pgc, cmd)
}

func CreatePositionsTable(ctx context.Context, pgc *postgres.PostgresContainer) error {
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

	return pgbox.ExecuteCommand(ctx, pgc, cmd)
}

func CreateEducationTable(ctx context.Context, pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE education_table (
			user_id int PRIMARY KEY,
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

	return pgbox.ExecuteCommand(ctx, pgc, cmd)
}

func CreateContactInfoTable(ctx context.Context, pgc *postgres.PostgresContainer) error {
	cmd := `
		CREATE TABLE contact_info_table (
			user_id int PRIMARY KEY,
			type varchar(255),
			url varchar(255)
		);

		ALTER TABLE contact_info_table
			ADD CONSTRAINT fk_contact_info_users
			FOREIGN KEY (user_id)
			REFERENCES users_table(user_id)
		;
	`

	return pgbox.ExecuteCommand(ctx, pgc, cmd)
}

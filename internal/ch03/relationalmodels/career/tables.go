// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/pgbox"
)

func CreateTables(ctx context.Context, pgb *pgbox.PgBox) error {
	err := CreateUsersTable(ctx, pgb)
	if err != nil {
		return err
	}

	err = CreateRegionsTable(ctx, pgb)
	if err != nil {
		return err
	}

	err = CreatePositionsTable(ctx, pgb)
	if err != nil {
		return err
	}

	err = CreateEducationTable(ctx, pgb)
	if err != nil {
		return err
	}

	err = CreateContactInfoTable(ctx, pgb)
	if err != nil {
		return err
	}

	return nil
}

func CreateUsersTable(ctx context.Context, pgb *pgbox.PgBox) error {
	cmd := `
		CREATE TABLE users_table (
			user_id int PRIMARY KEY,
			first_name varchar(255),
			last_name varchar(255),
			photo_url varchar(255),
			headline varchar(255)
		);
	`

	return pgb.ExecuteCommand(ctx, cmd)
}

func CreateRegionsTable(ctx context.Context, pgb *pgbox.PgBox) error {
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

	return pgb.ExecuteCommand(ctx, cmd)
}

func CreatePositionsTable(ctx context.Context, pgb *pgbox.PgBox) error {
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

	return pgb.ExecuteCommand(ctx, cmd)
}

func CreateEducationTable(ctx context.Context, pgb *pgbox.PgBox) error {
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

	return pgb.ExecuteCommand(ctx, cmd)
}

func CreateContactInfoTable(ctx context.Context, pgb *pgbox.PgBox) error {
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

	return pgb.ExecuteCommand(ctx, cmd)
}

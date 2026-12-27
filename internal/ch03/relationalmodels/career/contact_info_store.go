// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/pgbox"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func UpsertContactInfo(ctx context.Context, pgc *postgres.PostgresContainer, userID int, c ContactInfo) error {
	sql := `
		INSERT INTO contact_info_table (
			user_id,
			type,
			url
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET
			type = EXCLUDED.type,
			url = EXCLUDED.url;
	`

	err := pgbox.ExecuteCommand(ctx, pgc, sql, userID, c.Type, c.URL)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func GetContactInfo(ctx context.Context, pgc *postgres.PostgresContainer, userID int) (*ContactInfo, error) {
	sql := `
		SELECT * FROM contact_info_table 
			WHERE user_id=$1
	`

	contactInfos, err := pgbox.ExecuteQueryAndCollectRows[ContactInfo](ctx, pgc, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(contactInfos) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &contactInfos[0], nil
}

func DeleteContactInfo(ctx context.Context, pgc *postgres.PostgresContainer, userID int) error {
	sql := `
		DELETE FROM contact_info_table 
			WHERE user_id=$1
	`

	err := pgbox.ExecuteCommand(ctx, pgc, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/pgbox"
)

func UpsertContactInfo(ctx context.Context, pgb *pgbox.PgBox, userID int, c ContactInfo) error {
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

	err := pgb.ExecuteCommand(ctx, sql, userID, c.Type, c.URL)
	if err != nil {
		return fmt.Errorf("unexpected error %w", err)
	}

	return nil
}

func GetContactInfo(ctx context.Context, pgb *pgbox.PgBox, userID int) (*ContactInfo, error) {
	sql := `
		SELECT * FROM contact_info_table 
			WHERE user_id=$1
	`

	contactInfos, err := pgbox.ExecuteQueryAndCollectRows[ContactInfo](ctx, pgb, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	if len(contactInfos) == 0 {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	return &contactInfos[0], nil
}

func DeleteContactInfo(ctx context.Context, pgb *pgbox.PgBox, userID int) error {
	sql := `
		DELETE FROM contact_info_table 
			WHERE user_id=$1
	`

	err := pgb.ExecuteCommand(ctx, sql, userID)
	if err != nil {
		return fmt.Errorf("unexpected error - %w", err)
	}

	return nil
}

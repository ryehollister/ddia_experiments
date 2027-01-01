// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/pgbox"
)

func SeedNormalizedUsers(ctx context.Context, pgb *pgbox.PgBox, count int) error {
	cg := NewCareerGenerator(0)

	err := CreateNormalizedTable(ctx, pgb)
	if err != nil {
		return err
	}

	for range count {
		u := cg.NormalizedUser()
		err := UpsertUser(ctx, pgb, u)
		if err != nil {
			return err
		}
	}

	return nil
}

func SeedDenormalizedUsers(ctx context.Context, pgb *pgbox.PgBox, count int) error {
	cg := NewCareerGenerator(0)

	err := CreateDenormalizedTable(ctx, pgb)
	if err != nil {
		return err
	}

	for range count {
		u := cg.DenormalizedUser()
		err = UpsertUserDenormalized(ctx, pgb, u)
		if err != nil {
			return err
		}
	}

	return nil
}

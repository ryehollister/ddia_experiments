// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/pgbox"
)

func SeedNormalizedUsers(ctx context.Context, pgb *pgbox.PgBox, count int) error {
	cg := NewCareerGenerator(0)
	regions := cg.NewRegionRowsCatalog(500)
	regionRowPicker := cg.RegionRowPicker(regions)

	err := CreateNormalizedTable(ctx, pgb)
	if err != nil {
		return err
	}

	users := make([]NormalizedUser, count)

	for i := range count {
		u := cg.NormalizedUser(regionRowPicker)
		users[i] = u
	}

	err = BulkUpsertUsers(ctx, pgb, users, regions)
	if err != nil {
		return err
	}

	return nil
}

func SeedDenormalizedUsers(ctx context.Context, pgb *pgbox.PgBox, count int) error {
	cg := NewCareerGenerator(0)
	regions := cg.NewRegionRowsCatalog(500)
	regionRowPicker := cg.RegionRowPicker(regions)

	err := CreateDenormalizedTable(ctx, pgb)
	if err != nil {
		return err
	}

	users := make([]User, count)

	for i := range count {
		u := cg.DenormalizedUser(regionRowPicker)
		users[i] = u
	}

	err = BulkUpsertUsersDenormalized(ctx, pgb, users)
	if err != nil {
		return err
	}

	return nil
}

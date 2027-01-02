// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/pgbox"
)

var (
	seed       uint64 = 0
	maxRegions        = 500
)

func SeedNormalizedUsers(ctx context.Context, pgb *pgbox.PgBox, count int) error {
	cg := NewCareerGenerator(seed, maxRegions)
	regions := cg.NewRegionRowsCatalog()
	regionRowPicker := cg.RegionRowPicker(regions)

	err := CreateNormalizedTable(ctx, pgb)
	if err != nil {
		return err
	}

	users := make([]UserNormalized, count)

	for i := range count {
		u := cg.UserNormalized(regionRowPicker)
		users[i] = u
	}

	err = BulkUpsertUsers(ctx, pgb, users, regions)
	if err != nil {
		return err
	}

	return nil
}

func SeedDenormalizedUsers(ctx context.Context, pgb *pgbox.PgBox, count int) error {
	cg := NewCareerGenerator(seed, maxRegions)
	regions := cg.NewRegionRowsCatalog()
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

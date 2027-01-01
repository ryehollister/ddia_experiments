// Package career
package career

import (
	"context"
	"fmt"
	"os"
	"testing"

	"ddia_experiments/internal/database/pgbox"
)

var pgb *pgbox.PgBox

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgb, err := pgbox.InitPgBox(ctx)
	if err != nil {
		os.Exit(1)
	}

	err = SeedNormalizedUsers(ctx, pgb, 1000)
	if err != nil {
		os.Exit(1)
	}

	err = SeedDenormalizedUsers(ctx, pgb, 1000)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

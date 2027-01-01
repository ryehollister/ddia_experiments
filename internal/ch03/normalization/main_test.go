// Package career
package career

import (
	"context"
	"log"
	"os"
	"testing"

	"ddia_experiments/internal/database/pgbox"
)

var globalPgb *pgbox.PgBox

func TestMain(m *testing.M) {
	ctx := context.Background()

	globalPgb, err := pgbox.InitPgBox(ctx)
	if err != nil {
		log.Printf("init globalPgbox: %v", err)
		os.Exit(1)
	}

	err = SeedNormalizedUsers(ctx, globalPgb, 1000)
	if err != nil {
		log.Printf("seed normalized users: %v", err)
		os.Exit(1)
	}

	err = SeedDenormalizedUsers(ctx, globalPgb, 1000)
	if err != nil {
		log.Printf("seed denormalized users: %v", err)
		os.Exit(1)
	}

	code := m.Run()

	err = globalPgb.Stop()
	if err != nil {
		log.Printf("stop globalPgbox: %v", err)
	}

	os.Exit(code)
}

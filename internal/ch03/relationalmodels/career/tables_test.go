// Package career
package career

import (
	"testing"

	"ddia_experiments/internal/database/pgbox"
)

func TestUsersTable(t *testing.T) {
	pgc, err := pgbox.InitPostgresContainer(t.Context())
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}

	t.Cleanup(func() {
		err := pgbox.StopPostgresContainer(pgc)
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTables(t.Context(), pgc)
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}
}

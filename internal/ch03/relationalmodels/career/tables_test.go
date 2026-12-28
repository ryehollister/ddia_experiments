// Package career
package career

import (
	"testing"

	"ddia_experiments/internal/database/pgbox"
)

func TestUsersTable(t *testing.T) {
	pgb, err := pgbox.InitPgBox(t.Context())
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}

	t.Cleanup(func() {
		err := pgb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTables(t.Context(), pgb)
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}
}

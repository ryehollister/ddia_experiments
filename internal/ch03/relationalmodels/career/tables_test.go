// Package career
package career

import (
	"testing"

	"ddia_experiments/internal/database/pgbox"
)

func TestUsersTable(t *testing.T) {
	postgresContainer, err := pgbox.InitPostgresContainer()
	if err != nil {
		t.Errorf("unexpected error - %v", err)
	}

	err = CreateTables(postgresContainer)
	if err != nil {
		t.Errorf("unexpected error - %v", err)
	}
}

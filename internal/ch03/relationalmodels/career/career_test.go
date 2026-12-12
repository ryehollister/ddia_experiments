// Package career
package career

import (
	"testing"

	"ddia_experiments/internal/database/pgbox"
)

func TestCreateTestUsersTable(t *testing.T) {
	postgresContainer, err := pgbox.InitPostgresContainer()
	if err != nil {
		t.Errorf("unexpected error - %v", err)
	}

	err = CreateUsersTable(postgresContainer)
	if err != nil {
		t.Errorf("unexpected error - %v", err)
	}
}

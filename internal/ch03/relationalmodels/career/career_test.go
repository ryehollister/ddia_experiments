// Package career
package career

import (
	"testing"

	"ddia_experiments/internal/database/pgbox"

	"github.com/google/go-cmp/cmp"
)

func TestCreateUserAndGetUser(t *testing.T) {
	pgc, err := pgbox.InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	err = CreateTables(pgc)
	if err != nil {
		t.Errorf("failed to create tables - %v", err)
	}

	cg := NewCareerGenerator(0)

	user := cg.User()

	err = CreateUser(pgc, user)
	if err != nil {
		t.Errorf("failed to create user - %v", err)
	}

	fetchedUser, err := GetUser(pgc, user.UserID)
	if err != nil {
		t.Errorf("failed to fetch user - %v", err)
	}

	if diff := cmp.Diff(user, fetchedUser); diff != "" {
		t.Errorf("user mismatched: (-want +got):\n%s", diff)
	}
}

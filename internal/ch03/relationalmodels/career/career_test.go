// Package career
package career

import (
	"fmt"
	"testing"

	"ddia_experiments/internal/database/pgbox"

	"github.com/google/go-cmp/cmp"
)

func TestUpsertUserAndGetUser(t *testing.T) {
	pgc, err := pgbox.InitPostgresContainer(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := pgbox.StopPostgresContainer(pgc)
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTables(t.Context(), pgc)
	if err != nil {
		t.Fatalf("failed to create tables - %v", err)
	}

	cg := NewCareerGenerator(0)

	user := cg.User()

	err = UpsertUser(t.Context(), pgc, user)
	if err != nil {
		t.Fatalf("failed to create user - %v", err)
	}

	fetchedUser, err := GetUser(t.Context(), pgc, user.UserID)
	if err != nil {
		t.Fatalf("failed to fetch user - %v", err)
	}

	if diff := cmp.Diff(user, *fetchedUser); diff != "" {
		t.Fatalf("user mismatched: (-want +got):\n%s", diff)
	}

	r := cg.Region()

	err = UpsertRegion(t.Context(), pgc, r)
	if err != nil {
		t.Fatalf("failed to insert region - %v", err)
	}

	user.FirstName = "Foo"
	user.ContactInfo.URL = "foo.web"
	user.Education.EndYear = user.Education.EndYear + 1
	user.Region = r
	user.Positions[0].JobTitle = fmt.Sprintf("Senior %s", user.Positions[0].JobTitle)

	err = UpsertUser(t.Context(), pgc, user)
	if err != nil {
		t.Fatalf("failed to create user - %v", err)
	}

	fetchedUser, err = GetUser(t.Context(), pgc, user.UserID)
	if err != nil {
		t.Fatalf("failed to fetch user - %v", err)
	}

	if diff := cmp.Diff(user, *fetchedUser); diff != "" {
		t.Fatalf("user mismatched: (-want +got):\n%s", diff)
	}
}

func TestDeleteUser(t *testing.T) {
	pgc, err := pgbox.InitPostgresContainer(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := pgbox.StopPostgresContainer(pgc)
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTables(t.Context(), pgc)
	if err != nil {
		t.Fatalf("failed to create tables - %v", err)
	}

	cg := NewCareerGenerator(0)

	user := cg.User()

	err = UpsertUser(t.Context(), pgc, user)
	if err != nil {
		t.Fatalf("failed to create user - %v", err)
	}

	err = DeleteUser(t.Context(), pgc, user.UserID)
	if err != nil {
		t.Fatalf("failed to delete user - %v", err)
	}

	fetchedUser, err := GetUser(t.Context(), pgc, user.UserID)
	if err != nil {
		t.Fatalf("failed to fetch user - %v", err)
	}

	if fetchedUser != nil {
		t.Fatalf("failed to delete user - %v", fetchedUser)
	}
}

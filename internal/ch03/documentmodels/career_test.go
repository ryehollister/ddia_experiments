// Package career
package career

import (
	"fmt"
	"testing"

	"ddia_experiments/internal/database/ddbbox"

	"github.com/google/go-cmp/cmp"
)

func TestUpsertUserAndGetUser(t *testing.T) {
	ddbb, err := ddbbox.InitDdbBox(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := ddbb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTable(t.Context(), ddbb)
	if err != nil {
		t.Fatalf("failed to create tables - %v", err)
	}

	cg := NewCareerGenerator(0)

	user := cg.User()

	err = UpsertUser(t.Context(), ddbb, user)
	if err != nil {
		t.Fatalf("failed to create user - %v", err)
	}

	fetchedUser, err := GetUser(t.Context(), ddbb, user.UserID)
	if err != nil {
		t.Fatalf("failed to fetch user - %v", err)
	}

	if diff := cmp.Diff(user, *fetchedUser); diff != "" {
		t.Fatalf("user mismatched: (-want +got):\n%s", diff)
	}

	r := cg.Region()

	user.FirstName = "Foo"
	user.ContactInfo.URL = "foo.web"
	user.Education.EndYear = user.Education.EndYear + 1
	user.Region = r
	user.Positions[0].JobTitle = fmt.Sprintf("Senior %s", user.Positions[0].JobTitle)

	err = UpsertUser(t.Context(), ddbb, user)
	if err != nil {
		t.Fatalf("failed to create user - %v", err)
	}

	fetchedUser, err = GetUser(t.Context(), ddbb, user.UserID)
	if err != nil {
		t.Fatalf("failed to fetch user - %v", err)
	}

	if diff := cmp.Diff(user, *fetchedUser); diff != "" {
		t.Fatalf("user mismatched: (-want +got):\n%s", diff)
	}
}

func TestDeleteUser(t *testing.T) {
	ddbb, err := ddbbox.InitDdbBox(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := ddbb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTable(t.Context(), ddbb)
	if err != nil {
		t.Fatalf("failed to create tables - %v", err)
	}

	cg := NewCareerGenerator(0)

	user := cg.User()

	err = UpsertUser(t.Context(), ddbb, user)
	if err != nil {
		t.Fatalf("failed to create user - %v", err)
	}

	err = DeleteUser(t.Context(), ddbb, user.UserID)
	if err != nil {
		t.Fatalf("failed to delete user - %v", err)
	}

	fetchedUser, err := GetUser(t.Context(), ddbb, user.UserID)
	if err != nil {
		t.Fatalf("failed to fetch user - %v", err)
	}

	if fetchedUser != nil {
		t.Fatalf("failed to delete user - %v", fetchedUser)
	}
}

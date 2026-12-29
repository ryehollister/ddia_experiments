// Package pgbox
package pgbox

import (
	"testing"
)

func TestInitPgbox(t *testing.T) {
	pgb, err := InitPgBox(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := pgb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	if !pgb.Container.IsRunning() {
		t.Fatalf("failed to start postgres container")
	}
}

func TestExecuteCommand(t *testing.T) {
	pgb, err := InitPgBox(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := pgb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = pgb.ExecuteCommand(t.Context(), "SELECT 1")
	if err != nil {
		t.Fatalf("failed to execute command - %v", err)
	}
}

func TestExecuteQuery(t *testing.T) {
	pgb, err := InitPgBox(t.Context())
	if err != nil {
		t.Fatalf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := pgb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	_, err = pgb.ExecuteQuery(t.Context(), "SELECT 1")
	if err != nil {
		t.Fatalf("failed to execute command - %v", err)
	}
}

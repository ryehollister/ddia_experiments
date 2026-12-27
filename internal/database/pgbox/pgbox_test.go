// Package pgbox
package pgbox

import (
	"testing"
)

func TestInitPostgresContainer(t *testing.T) {
	pgc, err := InitPostgresContainer(t.Context())
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := StopPostgresContainer(pgc)
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	if !pgc.IsRunning() {
		t.Errorf("failed to start postgres container")
	}
}

func TestExecuteCommand(t *testing.T) {
	pgc, err := InitPostgresContainer(t.Context())
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := StopPostgresContainer(pgc)
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = ExecuteCommand(t.Context(), pgc, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}
}

func TestExecuteQuery(t *testing.T) {
	pgc, err := InitPostgresContainer(t.Context())
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	t.Cleanup(func() {
		err := StopPostgresContainer(pgc)
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	_, err = ExecuteQuery(t.Context(), pgc, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}
}

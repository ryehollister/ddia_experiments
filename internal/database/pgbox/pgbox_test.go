// Package pgbox
package pgbox

import (
	"testing"
)

func TestInitPostgresContainer(t *testing.T) {
	pgc, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	if !pgc.IsRunning() {
		t.Errorf("failed to start postgres container")
	}
}

func TestExecuteCommand(t *testing.T) {
	pgc, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	err = ExecuteCommand(pgc, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}
}

func TestExecuteQuery(t *testing.T) {
	pgc, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	_, err = ExecuteQuery(pgc, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}
}

// Package postgres
package postgres

import (
	"testing"
)

func TestInitPostgresContainer(t *testing.T) {
	postgresContainer, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	if !postgresContainer.IsRunning() {
		t.Errorf("failed to start postgres container")
	}
}

func TestExecuteCommand(t *testing.T) {
	postgreContainer, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	_, err = ExecuteCommand(postgreContainer, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}
}

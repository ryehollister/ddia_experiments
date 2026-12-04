// Package postgres
package postgres

import (
	"fmt"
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

	err = ExecuteCommand(postgreContainer, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}
}

func TestExecuteQuery(t *testing.T) {
	postgreContainer, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	rows, err := ExecuteQuery(postgreContainer, "SELECT 1")
	if err != nil {
		t.Errorf("failed to execute command - %v", err)
	}

	rawValues := rows.RawValues()

	fmt.Println(len(rawValues))

	for i := range len(rawValues) {
		fmt.Println(string(rawValues[i]))
	}
}

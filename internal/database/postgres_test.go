// Package postgres
package postgres

import "testing"

func TestInitPostgresContainer(t *testing.T) {
	postgresContainer, err := InitPostgresContainer()
	if err != nil {
		t.Errorf("failed to init postgres container - %v", err)
	}

	if !postgresContainer.IsRunning() {
		t.Errorf("failed to start postgres container")
	}
}

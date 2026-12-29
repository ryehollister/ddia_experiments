// Package ddbbox
package ddbbox

import "testing"

func TestInitDdbBox(t *testing.T) {
	ddbb, err := InitDdbBox(t.Context())
	if err != nil {
		t.Errorf("failed to init dynamodb container - %v", err)
	}

	if !ddbb.Container.IsRunning() {
		t.Errorf("failed to start dynamodb container")
	}
}

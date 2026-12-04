// Package dynamodb
package dynamodb

import "testing"

func TestInitDynamoDBContainer(t *testing.T) {
	dynamodbContainer, err := InitDynamoDBContainer()
	if err != nil {
		t.Errorf("failed to init dynamodb container - %v", err)
	}

	if !dynamodbContainer.IsRunning() {
		t.Errorf("failed to start dynamodb container")
	}
}

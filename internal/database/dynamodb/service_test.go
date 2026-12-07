// Package dynamodb
package dynamodb

import "testing"

func TestInitDynamoDBContainer(t *testing.T) {
	dynamoDBontainer, err := InitDynamoDBContainer()
	if err != nil {
		t.Errorf("failed to init dynamodb container - %v", err)
	}

	if !dynamoDBontainer.IsRunning() {
		t.Errorf("failed to start dynamodb container")
	}
}

func TestGetDynamoDBClient(t *testing.T) {
	dynamoDBontainer, err := InitDynamoDBContainer()
	if err != nil {
		t.Errorf("failed to init dynamodb container - %v", err)
	}

	_, err = GetDynamoDBClient(dynamoDBontainer)
	if err != nil {
		t.Errorf("failed to get client - %v", err)
	}
}

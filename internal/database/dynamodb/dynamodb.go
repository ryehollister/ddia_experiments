// Package dynamodb
package dynamodb

import (
	"context"

	"github.com/testcontainers/testcontainers-go/modules/dynamodb"
)

func InitDynamoDBContainer() (*dynamodb.DynamoDBContainer, error) {
	ctx := context.Background()

	dynamoDBContainer, err := dynamodb.Run(ctx,
		"amazon/dynamodb-local:latest",
	)

	return dynamoDBContainer, err
}

// Package dynamodb
package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	testcontainers "github.com/testcontainers/testcontainers-go/modules/dynamodb"
)

func InitDynamoDBContainer() (*testcontainers.DynamoDBContainer, error) {
	ctx := context.Background()

	dynamoDBContainer, err := testcontainers.Run(ctx,
		"amazon/dynamodb-local:latest",
	)

	return dynamoDBContainer, err
}

func GetDynamoDBClient(dynamboDBContainer *testcontainers.DynamoDBContainer) (*dynamodb.Client, error) {
	ctx := context.Background()

	endpoint, err := dynamboDBContainer.Endpoint(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	dbClient := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = &endpoint
	})

	return dbClient, nil
}

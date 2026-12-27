// Package ddbbox
package ddbbox

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	testcontainers "github.com/testcontainers/testcontainers-go/modules/dynamodb"
)

func InitDynamoDBContainer(ctx context.Context) (*testcontainers.DynamoDBContainer, error) {
	dynamoDBContainer, err := testcontainers.Run(ctx,
		"amazon/dynamodb-local:latest",
	)

	return dynamoDBContainer, err
}

func CloseDynamoDBContainer(ddbc *testcontainers.DynamoDBContainer) error {
	ctx := context.Background()
	deadline := 10 * time.Second

	return ddbc.Stop(ctx, &deadline)
}

func GetDynamoDBClient(ctx context.Context, ddbc *testcontainers.DynamoDBContainer) (*dynamodb.Client, error) {
	endpoint, err := ddbc.Endpoint(ctx, "")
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

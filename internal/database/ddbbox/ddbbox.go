// Package ddbbox
package ddbbox

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	testcontainers "github.com/testcontainers/testcontainers-go/modules/dynamodb"
)

type DdbBox struct {
	Container *testcontainers.DynamoDBContainer
	Client    *dynamodb.Client
}

func InitDdbBox(ctx context.Context) (*DdbBox, error) {
	ddbc, err := testcontainers.Run(ctx,
		"amazon/dynamodb-local:latest",
	)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	endpoint, err := ddbc.Endpoint(ctx, "http")
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("test-region"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	if err != nil {
		return nil, fmt.Errorf("unexpected error - %v", err)
	}

	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = &endpoint
	})

	ddbb := DdbBox{
		Container: ddbc,
		Client:    client,
	}

	return &ddbb, nil
}

func (ddbb *DdbBox) Stop() error {
	ctx := context.Background()
	deadline := 10 * time.Second

	return ddbb.Container.Stop(ctx, &deadline)
}

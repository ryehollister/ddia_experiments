// Package career
package career

import (
	"context"

	testcontainers "github.com/testcontainers/testcontainers-go/modules/dynamodb"
)

func CreateTable(ctx context.Context, ddbc *testcontainers.DynamoDBContainer) error {
	return nil
}

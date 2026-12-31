// Package career
package career

import (
	"testing"

	"ddia_experiments/internal/database/ddbbox"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func TestUsersTable(t *testing.T) {
	ddb, err := ddbbox.InitDdbBox(t.Context())
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}

	t.Cleanup(func() {
		err := ddb.Stop()
		if err != nil {
			t.Fatalf("failed to cleanup container - %v", err)
		}
	})

	err = CreateTable(t.Context(), ddb)
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}

	_, err = ddb.Client.DescribeTable(t.Context(), &dynamodb.DescribeTableInput{
		TableName: aws.String(TableName),
	})
	if err != nil {
		t.Fatalf("unexpected error - %v", err)
	}
}

// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/ddbbox"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	TableName  = "user_table"
	PrimaryKey = "userID"
)

func CreateTable(ctx context.Context, ddbb *ddbbox.DdbBox) error {
	_, err := ddbb.Client.CreateTable(ctx,
		&dynamodb.CreateTableInput{
			TableName:   aws.String(TableName),
			BillingMode: types.BillingModePayPerRequest,
			AttributeDefinitions: []types.AttributeDefinition{
				{
					AttributeName: aws.String(PrimaryKey),
					AttributeType: types.ScalarAttributeTypeN,
				},
			},
			KeySchema: []types.KeySchemaElement{
				{
					AttributeName: aws.String(PrimaryKey),
					KeyType:       types.KeyTypeHash,
				},
			},
		},
	)

	return err
}

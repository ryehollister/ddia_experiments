// Package career
package career

import (
	"context"
	"fmt"

	"ddia_experiments/internal/database/ddbbox"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func UpsertUser(ctx context.Context, ddbb *ddbbox.DdbBox, user User) error {
	item, err := attributevalue.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}

	_, err = ddbb.Client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("put user %d: %w", user.UserID, err)
	}

	return nil
}

func GetUser(ctx context.Context, ddbb *ddbbox.DdbBox, userID int) (*User, error) {
	key, err := attributevalue.MarshalMap(map[string]int{
		"userID": userID,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal key: %w", err)
	}

	out, err := ddbb.Client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key:       key,
	})
	if err != nil {
		return nil, fmt.Errorf("get user %d: %w", userID, err)
	}

	if len(out.Item) == 0 {
		return nil, fmt.Errorf("user %d: not found", userID)
	}

	var user User
	if err := attributevalue.UnmarshalMap(out.Item, &user); err != nil {
		return nil, fmt.Errorf("marshal key: %w", err)
	}

	return &user, nil
}

func DeleteUser(ctx context.Context, ddbb *ddbbox.DdbBox, userID int) error {
	key, err := attributevalue.MarshalMap(map[string]int{
		"userID": userID,
	})
	if err != nil {
		return fmt.Errorf("marshal key: %w", err)
	}

	_, err = ddbb.Client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key:       key,
	})
	if err != nil {
		return fmt.Errorf("delete user %d: %w", userID, err)
	}

	return nil
}

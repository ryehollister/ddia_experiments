// Package career
package career

import (
	"context"

	"ddia_experiments/internal/database/ddbbox"
)

func CreateTable(ctx context.Context, ddbb *ddbbox.DdbBox) error {
	ddbb.Client.CreateTable(ctx)

	return nil
}

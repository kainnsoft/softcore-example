package orderedit

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type CancelExecutor interface {
	Execute(ctx context.Context, request CancelDataRequest) (CancelDataResult, error)
}

type orderEditCancelExecutor struct {
	databaseClient *mssql.Client
}

func NewOrderEditCancelExecutor(databaseClient *mssql.Client) CancelExecutor {
	return orderEditCancelExecutor{
		databaseClient: databaseClient,
	}
}

func (repo orderEditCancelExecutor) Execute(ctx context.Context, request CancelDataRequest) (CancelDataResult, error) {
	var output CancelDataResult
	args := []any{
		sql.Named("OrderId", request.OrderID),
		sql.Named("Job", request.Job),
		sql.Named("Message", sql.Out{Dest: &output.Message}),
		sql.Named("DateDeadLineEdit", sql.Out{Dest: &output.DateDeadLineEdit}),
		sql.Named("NewDateSupply", sql.Out{Dest: &output.NewDateSupply}),
		sql.Named("NewDateSupplyUntil", sql.Out{Dest: &output.NewDateSupplyUntil}),
	}

	_, err := repo.databaseClient.DB.ExecContext(ctx, orderEditCancelQuery, args...)
	if err != nil {
		return output, fmt.Errorf("orderEditCancelQuery - ExecContext: %w", err)
	}

	return output, nil
}

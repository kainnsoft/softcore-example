package orderedit

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type StartExecutor interface {
	Execute(
		ctx context.Context,
		request StartDataRequest,
	) (StartDataResult, error)
}

type orderEditStartExecutor struct {
	databaseClient *mssql.Client
}

func NewOrderEditStartExecutor(databaseClient *mssql.Client) StartExecutor {
	return orderEditStartExecutor{
		databaseClient: databaseClient,
	}
}

func (repo orderEditStartExecutor) Execute(
	ctx context.Context,
	request StartDataRequest,
) (StartDataResult, error) {
	args := []any{
		sql.Named("OrderId", request.OrderID),
		sql.Named("NewDateSupply", request.NewDateSupply),
		sql.Named("NewDateSupplyUntil", request.NewDateSupplyUntil),
	}

	var resp StartDataResult
	args = append(args, sql.Named("Message", sql.Out{Dest: &resp.Message}))
	args = append(args, sql.Named("DateDeadLineEdit", sql.Out{Dest: &resp.DateDeadLineEdit}))

	_, err := repo.databaseClient.DB.ExecContext(ctx, orderEditStartQuery, args...)

	if err != nil {
		return resp, fmt.Errorf("orderEditStartQuery - DB.ExecContext: %w", err)
	}

	return resp, nil
}

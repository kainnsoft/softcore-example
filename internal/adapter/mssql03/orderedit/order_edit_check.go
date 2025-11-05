package orderedit

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type CheckExecutor interface {
	Execute(
		ctx context.Context,
		request CheckDataRequest,
	) (CheckDataResult, error)
}

type orderEditCheckExecutor struct {
	databaseClient *mssql.Client
}

func NewOrderEditCheckExecutor(databaseClient *mssql.Client) CheckExecutor {
	return orderEditCheckExecutor{
		databaseClient: databaseClient,
	}
}

func (repo orderEditCheckExecutor) Execute(
	ctx context.Context,
	request CheckDataRequest,
) (CheckDataResult, error) {
	output := CheckDataResult{}

	args := []any{
		sql.Named("OrderId", request.OrderID),
		sql.Named("NewDateSupply", sql.Out{Dest: &output.NewDateSupply}),
		sql.Named("NewDateSupplyUntil", sql.Out{Dest: &output.NewDateSupplyUntil}),
		sql.Named("ShopNo", sql.Out{Dest: &output.ShopNo}),
		sql.Named("Latitude", sql.Out{Dest: &output.Latitude}),
		sql.Named("Longitude", sql.Out{Dest: &output.Longitude}),
		sql.Named("Number", sql.Out{Dest: &output.Number}),
		sql.Named("ShopTimeOffset", sql.Out{Dest: &output.ShopTimeOffset}),
		sql.Named("GetType", sql.Out{Dest: &output.GetType}),
		sql.Named("Message", sql.Out{Dest: &output.Message}),
		sql.Named("DateSupply", sql.Out{Dest: &output.DateSupply}),
		sql.Named("DateSupplyUntil", sql.Out{Dest: &output.DateSupplyUntil}),
		sql.Named("DateDeadLineEdit", sql.Out{Dest: &output.DateDeadLineEdit}),
	}

	_, err := repo.databaseClient.DB.ExecContext(ctx, orderEditCheckGetQuery, args...)
	if err != nil {
		return output, fmt.Errorf("orderEditCheckGetQuery - DB.ExecContext: %w", err)
	}

	return output, nil
}

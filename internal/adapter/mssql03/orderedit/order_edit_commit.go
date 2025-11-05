package orderedit

import (
	"context"
	"database/sql"
	"fmt"

	mssqld "github.com/denisenkom/go-mssqldb"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type CommitExecutor interface {
	Execute(ctx context.Context, request CommitDataRequest) (*CommitDataResult, error)
}

type orderEditCommitExecutor struct {
	databaseClient *mssql.Client
}

func NewOrderEditCommitExecutor(databaseClient *mssql.Client) CommitExecutor {
	return orderEditCommitExecutor{
		databaseClient: databaseClient,
	}
}

func (repo orderEditCommitExecutor) Execute(ctx context.Context, request CommitDataRequest) (*CommitDataResult, error) {
	args := []any{
		sql.Named("OrderId", request.OrderID),
		sql.Named("Comment", request.Comment),
		sql.Named("Cutlery", request.Cutlery),
		sql.Named("lines", mssqld.TVP{
			TypeName: orderEditCommitProductTVPType,
			Value:    request.Product,
		}),
	}

	var resp CommitDataResult
	args = append(args, sql.Named("Message", sql.Out{Dest: &resp.Message}))

	_, err := repo.databaseClient.DB.ExecContext(ctx, orderEditCommitQuery, args...)

	if err != nil {
		return nil, fmt.Errorf("orderEditCommitQuery - DB.ExecContext: %w", err)
	}

	return &resp, nil
}

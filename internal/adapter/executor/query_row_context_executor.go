package executor

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type queryRowContextExecutor struct {
	databaseClient *mssql.Client
}

func NewQueryRowContextExecutor(databaseClient *mssql.Client) QueryRowContextExecutor {
	return queryRowContextExecutor{
		databaseClient: databaseClient,
	}
}

func (repo queryRowContextExecutor) Execute(
	ctx context.Context,
	req DataRequest,
	dest ...any,
) error {
	if err := repo.databaseClient.DB.QueryRowContext(ctx, req.SP().Query(),
		req.ToArgs()...).Scan(dest...); err != nil {
		return fmt.Errorf("%s - QueryRowContext: %w", req.SP().Name(), err)
	}

	return nil
}

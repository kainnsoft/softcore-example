package executor

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type queryContextExecutor struct {
	databaseClient *mssql.Client
}

func NewQueryContextExecutor(databaseClient *mssql.Client) QueryContextExecutor {
	return queryContextExecutor{
		databaseClient: databaseClient,
	}
}

func (repo queryContextExecutor) Execute(
	ctx context.Context,
	req DataRequest,
	resp DataResponse,
	scanner Scanner,
) error {
	args := make([]any, 0)

	if req != nil {
		args = append(args, req.ToArgs()...)
	}

	if resp != nil {
		args = append(args, resp.ToArgs()...)
	}

	rows, err := repo.databaseClient.DB.QueryContext(ctx, req.SP().Query(), args...)
	if err != nil {
		return fmt.Errorf("%s - QueryContext: %w", req.SP().Name(), err)
	}

	defer rows.Close()

	if scanner != nil {
		if err = scanner.ScanRows(rows); err != nil {
			return fmt.Errorf("scanner.Scan: %w", err)
		}
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err: %w", err)
	}

	return nil
}

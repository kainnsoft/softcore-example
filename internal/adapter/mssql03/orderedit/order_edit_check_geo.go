package orderedit

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type CheckGeoExecutor interface {
	Execute(ctx context.Context, request CheckGeoDataRequest) error
}

type orderEditCheckGeoExecutor struct {
	databaseClient *mssql.Client
}

func NewOrderEditCheckGeoExecutor(databaseClient *mssql.Client) CheckGeoExecutor {
	return orderEditCheckGeoExecutor{
		databaseClient: databaseClient,
	}
}

func (repo orderEditCheckGeoExecutor) Execute(
	ctx context.Context,
	request CheckGeoDataRequest,
) error {
	getTypeVPName := "GeoGetType"
	getTypeTVPType := "[Orders].[GetType]"
	tvpNameToTypes := mssql03.TvpNameToType{
		getTypeVPName: getTypeTVPType,
	}

	args := mssql03.FromInputParamsToSQLArgsWithTVP(&request, tvpNameToTypes)

	var resp CheckGeoDataResult

	args = append(args, sql.Named("Message", sql.Out{Dest: &resp.Message}))

	_, err := repo.databaseClient.DB.ExecContext(ctx, orderEditCheckGeoGetQuery, args...)
	if err != nil {
		return fmt.Errorf("orderEditCheckGeoGetQuery - DB.ExecContext: %w", err)
	}

	return nil
}

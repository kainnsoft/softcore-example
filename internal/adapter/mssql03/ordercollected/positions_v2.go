package ordercollected

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

const orderCollectedPositionsQueryV2 = `EXECUTE [Orders].[OrderCollected@Get?Positions^V2]
@ResultVer,		
@OrderId,		
@NeedToPay,		
@PickerId		,
@DeviceId		,
@AppVersion		,
@IdAssemblysheetHeader,
@RepeatPay		,
@PartnerAssembly,
@ExtSettings	,
@OrderLines		,
@TovDm			,
@LinesDiff		,
@Packages		,
@ResultBascket	,
@OrderType		OUTPUT,
@PartnerId		OUTPUT,
@Balance0		OUTPUT,
@PhoneCard		OUTPUT,
@Email			OUTPUT,
@ClientCardId	OUTPUT,
@PayResult		OUTPUT,
@PayMsg			OUTPUT,
@VerResult		OUTPUT,
@FrontStatus	OUTPUT,
@PayWay			OUTPUT,
@Pays			OUTPUT,
@OrderSum		OUTPUT,
@CashID  		OUTPUT,
@PickUp  		OUTPUT
`

type orderCollectedPositionsV2 struct {
	databaseClient *mssql.Client
}

type PositionsV2Executor interface {
	Execute(
		ctx context.Context,
		request PositionsRequest,
	) (PositionsV2Result, error)
}

func NewPositionsV2Executor(databaseClient *mssql.Client) PositionsV2Executor {
	return orderCollectedPositionsV2{
		databaseClient: databaseClient,
	}
}

type PositionsV2Result struct {
	OrderType    int32
	PartnerID    sql.NullInt64
	Balance0     sql.NullFloat64
	PhoneCard    sql.NullString
	Email        sql.NullString
	ClientCardID sql.NullInt64
	PayResult    int32
	PayMsg       sql.NullString
	VerResult    int32
	FrontStatus  int32
	PayWay       sql.NullInt64
	Pays         sql.NullString
	OrderSum     float64
	CashID       sql.NullInt64
	PickUp       bool
}

func (repo orderCollectedPositionsV2) Execute(
	ctx context.Context,
	request PositionsRequest,
) (PositionsV2Result, error) {
	tvpNameToTypes := mssql03.TvpNameToType{
		orderLineMTVPName:   orderLineMTVPType,
		tovDMTVPName:        tovDMTVPType,
		linesDiffTVPName:    linesDiffTVPType,
		packagesTVPName:     packagesTVPType,
		resultBacketTVPName: resultBasketTVPType,
	}

	output := PositionsV2Result{}

	args := mssql03.FromInputParamsToSQLArgsWithTVP(&request, tvpNameToTypes)

	args = append(args, mssql03.FromOutputParamsToSQLArgs(&output)...)

	if _, err := repo.databaseClient.DB.ExecContext(ctx, orderCollectedPositionsQueryV2, args...); err != nil {
		return PositionsV2Result{}, fmt.Errorf("orderCollectedPositionsQueryV2 - DB.ExecContext: %w", err)
	}

	return output, nil
}

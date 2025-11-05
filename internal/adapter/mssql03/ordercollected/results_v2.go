package ordercollected

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type orderCollectedResultsV2 struct {
	databaseClient *mssql.Client
}

type ResultsV2Executor interface {
	Execute(
		ctx context.Context,
		request ResultsRequest,
	) (ResultsV2Data, error)
}

func NewResultsV2Executor(databaseClient *mssql.Client) ResultsV2Executor {
	return orderCollectedResultsV2{
		databaseClient: databaseClient,
	}
}

const (
	execResultsV2 = `
	EXEC [Orders].[ OrderCollected@Get?Result^V2]
	@OrderId = @OrderId,
	@NeedToPay = @NeedToPay,
	@PickerId = @PickerId,
	@AppVersion = @AppVersion,
	@RepeatPay = @RepeatPay,
	@FrontStatus = @FrontStatus,
	@ResultPay = @ResultPay,
	@Otp = @Otp,
	@MsgPay = @MsgPay,
	@ResultVer = @ResultVer,
	@CalcOrderDetails = @CalcOrderDetails,
	@VerResult = @VerResult OUTPUT,
	@PayResult = @PayResult OUTPUT,
	@VerMsg = @VerMsg OUTPUT,
	@PayMsg = @PayMsg OUTPUT,
	@_FrontStatus = @_FrontStatus OUTPUT,
	@CashId = @CashId OUTPUT,
	@PickUp = @PickUp OUTPUT,
	@INN = @INN OUTPUT,
	@PayWay = @PayWay OUTPUT
	`
)

type ResultsV2Data struct {
	Response ResultsV2Response
}

type ResultsV2Response struct {
	VerResult   int32
	PayResult   int32
	VerMsg      string
	PayMsg      string
	FrontStatus sql.NullInt64
	CashID      sql.NullInt64
	PickUp      bool
	INN         sql.NullInt64
	PayWay      sql.NullInt64
}

func (resp ResultsV2Response) ToArgs() []any {
	return []any{
		sql.Named("VerResult", sql.Out{Dest: &resp.VerResult}),
		sql.Named("PayResult", sql.Out{Dest: &resp.PayResult}),
		sql.Named("VerMsg", sql.Out{Dest: &resp.VerMsg}),
		sql.Named("PayMsg", sql.Out{Dest: &resp.PayMsg}),
		sql.Named("_FrontStatus", sql.Out{Dest: &resp.FrontStatus}),
		sql.Named("CashId", sql.Out{Dest: &resp.CashID}),
		sql.Named("PickUp", sql.Out{Dest: &resp.PickUp}),
		sql.Named("INN", sql.Out{Dest: &resp.INN}),
		sql.Named("PayWay", sql.Out{Dest: &resp.PayWay}),
	}
}

func (ocr orderCollectedResultsV2) Execute(
	ctx context.Context,
	params ResultsRequest,
) (ResultsV2Data, error) {
	var resp ResultsV2Response

	_, err := ocr.databaseClient.DB.ExecContext(ctx,
		execResultsV2, append(params.Request.ToArgs(), resp.ToArgs()...))
	if err != nil {
		return ResultsV2Data{}, fmt.Errorf("ocr.databaseClient.DB.ExecContext: %w", err)
	}

	return ResultsV2Data{
		Response: resp,
	}, nil
}

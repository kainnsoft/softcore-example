package ordercollected

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	mssqlLib "github.com/denisenkom/go-mssqldb"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

type orderCollectedResults struct {
	databaseClient *mssql.Client
}

type ResultsExecutor interface {
	Execute(
		ctx context.Context,
		request ResultsRequest,
	) (ResultsData, error)
}

func NewResultsExecutor(databaseClient *mssql.Client) ResultsExecutor {
	return orderCollectedResults{
		databaseClient: databaseClient,
	}
}

const (
	tvpPaymentTypeName = "[Orders].[TOrderLinesBascket]"

	execPayments = `
	EXEC [Orders].[OrderCollected@Get?Results]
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
	@PayMsg = @PayMsg OUTPUT
	`
)

type ResultsRequest struct {
	Request ResultsInput
}

type ResultsData struct {
	Response string
}

type ResultsInput struct {
	OrderID          int32
	NeedToPay        int32
	PickerID         int64
	DeviceID         string
	AppVersion       string
	RepeatPay        bool
	FrontStatus      int64
	ResultPay        int32
	Otp              *int32
	MsgPay           string
	VerResult        int64
	CalcOrderDetails []CalcOrderDetail
}

func (res ResultsInput) ToArgs() []any {
	return []any{
		sql.Named("OrderId", res.OrderID),
		sql.Named("NeedToPay", res.NeedToPay),
		sql.Named("PickerId", res.PickerID),
		sql.Named("AppVersion", res.AppVersion),
		sql.Named("RepeatPay", res.RepeatPay),
		sql.Named("FrontStatus", res.FrontStatus),
		sql.Named("ResultPay", res.ResultPay),
		sql.Named("Otp", res.Otp),
		sql.Named("MsgPay", res.MsgPay),
		sql.Named("ResultVer", res.VerResult),
		sql.Named("CalcOrderDetails", mssqlLib.TVP{
			TypeName: tvpPaymentTypeName,
			Value:    res.CalcOrderDetails,
		}),
	}
}

type CalcOrderDetail struct {
	TovID             int64
	Barcode           *string
	KontrID           int64
	DateManufactured  *time.Time
	Quantity          float64
	IsGreenPrice      bool
	Warehouse         int64
	Price             float64
	CalculatedPrice   *float64
	DiscountCh        *float64
	PriceType         int64
	ResultCode        *int64
	DscValue          *float64
	LineID            *int64
	PartnerID         *int64
	MarkingDataMatrix *string
}

type ResultsResponse struct {
	VerResult int32
	PayResult int32
	VerMsg    string
	PayMsg    string
}

// GetResults executes OrderCollected@Get?Results.
func (ocr orderCollectedResults) Execute(
	ctx context.Context,
	params ResultsRequest,
) (ResultsData, error) {
	args := params.Request.ToArgs()

	var resp ResultsResponse

	args = append(args, sql.Named("VerResult", sql.Out{Dest: &resp.VerResult}))
	args = append(args, sql.Named("PayResult", sql.Out{Dest: &resp.PayResult}))
	args = append(args, sql.Named("VerMsg", sql.Out{Dest: &resp.VerMsg}))
	args = append(args, sql.Named("PayMsg", sql.Out{Dest: &resp.PayMsg}))

	rows, err := ocr.databaseClient.DB.QueryxContext(ctx, execPayments, args...)
	if err != nil {
		return ResultsData{}, fmt.Errorf("ocr.databaseClient.DB.ExecContext: %w", err)
	}

	defer rows.Close()

	var lineSelect string

	rows.Next()
	errScan := rows.Scan(&lineSelect)

	if errScan != nil {
		return ResultsData{}, fmt.Errorf("scanning: %w", errScan)
	}

	return ResultsData{
		Response: lineSelect,
	}, nil
}

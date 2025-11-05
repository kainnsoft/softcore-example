package ordercollected

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
)

type orderCollectedDataGet struct {
	queryContextExecutor executor.QueryContextExecutor
}

type GetExecutor interface {
	Execute(ctx context.Context, req Request) (Response, error)
}

func New(queryContextExecutor executor.QueryContextExecutor) GetExecutor {
	return orderCollectedDataGet{
		queryContextExecutor: queryContextExecutor,
	}
}

const (
	orderCollectedDataQuery = `
	EXEC [Orders].[OrderCollectedData@Get]
	@OrderId,
	@Number OUTPUT,
	@OrderType OUTPUT,
	@VerResult OUTPUT,
	@ShopNumber OUTPUT,
	@PartnerId OUTPUT,
	@INN OUTPUT,
	@NeedPay OUTPUT,
	@NeedFiscal OUTPUT,
	@ShopnoPartner OUTPUT,
	@PhoneCard OUTPUT,
	@Email OUTPUT,
	@ClientCardId OUTPUT,
	@OrderSum OUTPUT,
	@FrontStatus OUTPUT,
	@PickerId OUTPUT,
	@DeviceId OUTPUT,
	@AppVersion OUTPUT,
	@Pays OUTPUT
	`

	orderCollectedDataName = "[Orders].[OrderCollectedData@Get]"
)

type Request struct {
	OrderID int32
}

func (req Request) ToArgs() []any {
	return []any{
		sql.Named("OrderId", req.OrderID),
	}
}

func (req Request) SP() executor.SP {
	return executor.NewStoredProcedure(orderCollectedDataName, orderCollectedDataQuery)
}

type ResponseLines []ResponseLine
type Response struct {
	DataGetOutput        Output
	DataGetResponseLines ResponseLines
}
type Output struct {
	Number         sql.NullString
	OrderType      sql.NullInt64
	VerResult      sql.NullInt64
	ShopNumber     sql.NullInt64
	PartnerID      sql.NullString
	Inn            sql.NullString
	IsNeedToPay    sql.NullBool
	IsNeedToFiscal sql.NullBool
	ShopnoPartner  sql.NullInt64
	PhoneCard      sql.NullString
	Email          sql.NullString
	ClientCardID   sql.NullInt64
	OrderSum       sql.NullFloat64
	FrontStatus    sql.NullInt64
	PickerID       sql.NullInt64
	DeviceID       sql.NullString
	AppVersion     sql.NullString
	Pays           sql.NullString
}

func (output *Output) ToArgs() []any {
	return []any{
		sql.Named("Number", sql.Out{Dest: &output.Number}),
		sql.Named("OrderType", sql.Out{Dest: &output.OrderType}),
		sql.Named("VerResult", sql.Out{Dest: &output.VerResult}),
		sql.Named("ShopNumber", sql.Out{Dest: &output.ShopNumber}),
		sql.Named("PartnerId", sql.Out{Dest: &output.PartnerID}),
		sql.Named("INN", sql.Out{Dest: &output.Inn}),
		sql.Named("NeedPay", sql.Out{Dest: &output.IsNeedToPay}),
		sql.Named("NeedFiscal", sql.Out{Dest: &output.IsNeedToFiscal}),
		sql.Named("ShopnoPartner", sql.Out{Dest: &output.ShopnoPartner}),
		sql.Named("PhoneCard", sql.Out{Dest: &output.PhoneCard}),
		sql.Named("Email", sql.Out{Dest: &output.Email}),
		sql.Named("ClientCardId", sql.Out{Dest: &output.ClientCardID}),
		sql.Named("OrderSum", sql.Out{Dest: &output.OrderSum}),
		sql.Named("FrontStatus", sql.Out{Dest: &output.FrontStatus}),
		sql.Named("PickerId", sql.Out{Dest: &output.PickerID}),
		sql.Named("DeviceId", sql.Out{Dest: &output.DeviceID}),
		sql.Named("AppVersion", sql.Out{Dest: &output.AppVersion}),
		sql.Named("Pays", sql.Out{Dest: &output.Pays}),
	}
}

type ResponseLine struct {
	LineID            sql.NullInt64   `db:"LineId"`
	ProductID         sql.NullInt64   `db:"ProductId"`
	Barcode           sql.NullInt64   `db:"Barcode"`
	IsGreenPrice      sql.NullBool    `db:"GreenPrice"`
	Quantity          sql.NullFloat64 `db:"Quantity"`
	Price             sql.NullFloat64 `db:"Price"`
	CommonDiscount    sql.NullInt64   `db:"CommonDiscount"`
	CustomerPrice     sql.NullFloat64 `db:"CustomerPrice"`
	MarkingDataMatrix sql.NullString  `db:"MarkingDataMatrix"`
	Warehouse         sql.NullInt64   `db:"Warehouse"`
	PriceType         sql.NullInt64   `db:"PriceType"`
	ProductDiscount   sql.NullFloat64 `db:"ProductDiscount"`
	ResultCode        sql.NullInt64   `db:"ResultCode"`
	ManufacturerID    sql.NullInt64   `db:"KontrId"`
	ContractType      sql.NullInt64   `db:"ContractType"`
	PrivID            sql.NullInt64   `db:"PrivId"`
}

func (lines *ResponseLines) ScanRows(rows *sql.Rows) error {
	*lines = make([]ResponseLine, 0)

	for rows.Next() {
		var line ResponseLine
		if err := rows.Scan(
			&line.LineID,
			&line.ProductID,
			&line.Barcode,
			&line.IsGreenPrice,
			&line.Quantity,
			&line.Price,
			&line.CommonDiscount,
			&line.CustomerPrice,
			&line.MarkingDataMatrix,
			&line.Warehouse,
			&line.PriceType,
			&line.ProductDiscount,
			&line.ResultCode,
			&line.ManufacturerID,
			&line.ContractType,
			&line.PrivID,
		); err != nil {
			return fmt.Errorf("rows.Scan: %w", err)
		}

		*lines = append(*lines, line)
	}

	return nil
}

func (oc orderCollectedDataGet) Execute(
	ctx context.Context,
	req Request,
) (Response, error) {
	var (
		output        Output
		responseLines ResponseLines
	)

	if err := oc.queryContextExecutor.Execute(ctx, req, &output, &responseLines); err != nil {
		return Response{}, fmt.Errorf("queryContextExecutor.Execute: %w", err)
	}

	return Response{
		DataGetOutput:        output,
		DataGetResponseLines: responseLines,
	}, nil
}

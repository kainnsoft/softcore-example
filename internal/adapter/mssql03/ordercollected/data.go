package ordercollected

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

const (
	orderLineTVPName  = "OrderLines"
	orderLinesTVPType = "[Orders].[Torder_Lines_m_V3]"

	tovDMTVPName = "TovDm"
	tovDMTVPType = "[dbo].[Ttov_dm_ext]"

	linesDiffTVPName = "LinesDiff"
	linesDiffTVPType = "[dbo].[Tlines_diff]"
)

const orderCollectedGetQuery = `EXECUTE [Orders].[OrderCollected@Get?Data^V3]
  @OrderId,
  @NeedToPay,
  @ShopNo,
  @PickerId,
  @DeviceId,
  @AppVersion,
  @IdAssemblysheetHeader,
  @OrderLines,
  @TovDm,
  @LinesDiff,
  @Number OUTPUT,
  @INN OUTPUT,
  @VerResult OUTPUT,
  @ShopnoPartner OUTPUT
`

//nolint:stylecheck,revive // sql params as in db.
type DataRequest struct {
	OrderId               int32
	NeedToPay             int8
	ShopNo                int32
	PickerId              int32
	DeviceId              string
	AppVersion            string
	IdAssemblysheetHeader int32
	OrderLines            []OrderLine // TVP [dbo].[Torder_Lines_m].
	TovDm                 []TovDM     // TVP [dbo].[Ttov_dm_ext].
	LinesDiff             []LinesDiff // TVP [dbo].Tlines_diff.
}

//nolint:stylecheck,revive // sql params as in db.
type OrderLine struct {
	TovId           int32
	Barcode         string
	Quantity        float32
	Greenprice      int8
	Warehouse       int32
	KontrId         int32
	DateManufacture sql.NullString // this value is always null - legacy param.
	PartnerPrice    float32
}

//nolint:stylecheck,revive // sql params as in db.
type TovDM struct {
	IdTov             int32
	Barcode           string
	Greenprice        int8
	MarkingDataMatrix string
}

//nolint:stylecheck,revive // sql params as in db.
type LinesDiff struct {
	IdTov     int32
	Quantity  float32
	Collected float32
	Reason    int32
}

type DataResult struct {
	Output    OutputValues
	PriceData []PriceDataResult
}

type OutputValues struct {
	Number        sql.NullString
	INN           sql.NullString
	VerResult     sql.NullInt64
	ShopnoPartner sql.NullInt64
}

type PriceDataResult struct {
	TovID        sql.NullInt32   `db:"TovId"`
	Barcode      string          `db:"Barcode"`
	Quantity     sql.NullFloat64 `db:"Quantity"`
	GreenPrice   int8            `db:"GreenPrice"`
	Price        sql.NullFloat64 `db:"Price"`
	PriceType    sql.NullInt32   `db:"PriceType"`
	DiscountCh   sql.NullFloat64 `db:"DiscountCh"`
	DscValue     sql.NullFloat64 `db:"DscValue"`
	BasePrice    sql.NullFloat64 `db:"BasePrice"`
	PartnerPrice sql.NullFloat64 `db:"PartnerPrice"`
}

type DataExecutor interface {
	Execute(
		ctx context.Context,
		request DataRequest,
	) (DataResult, error)
}

type dataExecutor struct {
	databaseClient *mssql.Client
}

func NewDataExecutor(databaseClient *mssql.Client) DataExecutor {
	return dataExecutor{
		databaseClient: databaseClient,
	}
}

func (repo dataExecutor) Execute(
	ctx context.Context,
	request DataRequest,
) (DataResult, error) {
	tvpNameToTypes := mssql03.TvpNameToType{
		orderLineTVPName: orderLinesTVPType,
		tovDMTVPName:     tovDMTVPType,
		linesDiffTVPName: linesDiffTVPType,
	}

	output := OutputValues{}

	args := mssql03.FromInputParamsToSQLArgsWithTVP(&request, tvpNameToTypes)

	args = append(args, mssql03.FromOutputParamsToSQLArgs(&output)...)

	prices := []PriceDataResult{}

	rows, err := repo.databaseClient.DB.QueryxContext(ctx, orderCollectedGetQuery, args...)
	if err != nil {
		return DataResult{}, fmt.Errorf("orderCollectedGetQuery - QueryxContext: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var pr PriceDataResult

		if errScan := rows.Scan(
			&pr.TovID,
			&pr.Barcode,
			&pr.Quantity,
			&pr.GreenPrice,
			&pr.Price,
			&pr.PriceType,
			&pr.DiscountCh,
			&pr.DscValue,
			&pr.BasePrice,
			&pr.PartnerPrice); errScan != nil {
			return DataResult{}, fmt.Errorf("scanning: %w", errScan)
		}

		prices = append(prices, pr)
	}

	return DataResult{
		Output:    output,
		PriceData: prices,
	}, nil
}

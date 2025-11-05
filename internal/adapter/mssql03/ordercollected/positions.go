package ordercollected

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

const orderCollectedPositionsQuery = `EXECUTE [Orders].[OrderCollected@Get?Positions]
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
@OrderSum		OUTPUT
`

const (
	orderLineMTVPName = "OrderLines"
	orderLineMTVPType = "[dbo].[Torder_Lines_m]"

	packagesTVPName = "Packages"
	packagesTVPType = "[dbo].[TPackages]"

	resultBacketTVPName = "ResultBascket"
	resultBasketTVPType = "[Orders].[TOrderLinesBascket]"
)

type orderCollectedPositions struct {
	databaseClient *mssql.Client
}

type PositionsExecutor interface {
	Execute(
		ctx context.Context,
		request PositionsRequest,
	) (PositionsResult, error)
}

func NewPositionsExecutor(databaseClient *mssql.Client) PositionsExecutor {
	return orderCollectedPositions{
		databaseClient: databaseClient,
	}
}

//nolint:stylecheck,revive,godot // sql params as in db, comments without dot for reflect.
type OrderLineM struct {
	Id_Tov           int32      // Id_Tov
	Barcode          string     // Barcode
	Quantity         float32    // Quantity
	Greenprice       int8       // Greenprice
	Warehouse        int32      // Warehouse
	Id_Kontr         *int32     // Id_Kontr
	Date_manufacture *time.Time // date_manufacture
}

//nolint:stylecheck,revive, godot// sql params as in db with comments for reflect mapping.
type PositionsRequest struct {
	ResultVer             int32
	OrderId               int32
	NeedToPay             int8
	PickerId              int32
	DeviceId              string
	AppVersion            string
	IdAssemblysheetHeader int32
	RepeatPay             int8
	PartnerAssembly       int8
	ExtSettings           int8
	OrderLines            []OrderLineM
	TovDm                 []TovDM         // [dbo].[Ttov_dm_ext]
	LinesDiff             []LinesDiff     // [dbo].[Tlines_diff]
	Packages              []Package       // [dbo].[TPackages]
	ResultBascket         []ResultBascket // [Orders].[TOrderLinesBascket]
}

//nolint:stylecheck,revive,godot // sql params as in db.
type Package struct {
	IdPackage   string // id_package
	IdGroupCell *int32 // id_group_cell
}

//nolint:stylecheck,revive, godot// sql params as in db.
type ResultBascket struct {
	Id_Tov            int32
	Barcode           string
	Id_Kontr          *int32
	Date_Manufacture  *time.Time
	Quantity          float32
	Green_price       int8
	Warehouse         int32
	Price             *float64
	Calculated_Price  *float64
	Discount_Ch       *float64
	Price_Type        *int32
	Result_Code       *int32
	Dsc_Value         *float64
	LineID            int    // id_line
	Id_Partner        int    // Id_Partner
	MarkingDataMatrix string // marking_data_matrix
}

type PositionsResult struct {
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
}

func (repo orderCollectedPositions) Execute(
	ctx context.Context,
	request PositionsRequest,
) (PositionsResult, error) {
	tvpNameToTypes := mssql03.TvpNameToType{
		orderLineMTVPName:   orderLineMTVPType,
		tovDMTVPName:        tovDMTVPType,
		linesDiffTVPName:    linesDiffTVPType,
		packagesTVPName:     packagesTVPType,
		resultBacketTVPName: resultBasketTVPType,
	}

	output := PositionsResult{}

	args := mssql03.FromInputParamsToSQLArgsWithTVP(&request, tvpNameToTypes)

	args = append(args, mssql03.FromOutputParamsToSQLArgs(&output)...)

	if _, err := repo.databaseClient.DB.ExecContext(ctx, orderCollectedPositionsQuery, args...); err != nil {
		return PositionsResult{}, fmt.Errorf("orderCollectedPositionsQuery - DB.ExecContext: %w", err)
	}

	return output, nil
}

package orderedit

import (
	"database/sql"
	"time"

	"github.com/guregu/null/v5"
)

const orderEditCheckGetQuery = `EXECUTE [Orders].[OrderEdit@Check]
    @OrderId
    ,@NewDateSupply OUTPUT
    ,@NewDateSupplyUntil OUTPUT
    ,@ShopNo OUTPUT
    ,@Latitude OUTPUT
    ,@Longitude OUTPUT
    ,@Number OUTPUT
    ,@ShopTimeOffset OUTPUT
    ,@GetType OUTPUT
    ,@Message OUTPUT
`

type CheckDataRequest struct {
	OrderID int32
}

type CheckDataResult struct {
	NewDateSupply      string
	NewDateSupplyUntil string
	ShopNo             sql.NullInt64
	Latitude           sql.NullFloat64
	Longitude          sql.NullFloat64
	Number             sql.NullString
	ShopTimeOffset     sql.NullInt64
	GetType            sql.NullInt64
	Message            sql.NullString
	DateSupply         string
	DateSupplyUntil    string
	DateDeadLineEdit   string
}

const (
	orderEditCheckGeoGetQuery = `EXECUTE [Orders].[OrderEdit@CheckGeo]
  @OrderId,
  @GeoGetType,
  @DeliveryHoursUntil,
  @DayOrderUntill,
  @NewDateSupplyUntil,
  @Message OUTPUT
`
	orderEditCheckGeoGetTVPType = "[Orders].[GetType]"
)

type GeoGetTypeRequest struct {
	ID int64 `db:"id"`
}

type CheckGeoDataRequest struct {
	OrderID            int32
	GeoGetType         []GeoGetTypeRequest
	DeliveryHoursUntil time.Time
	DayOrderUntill     time.Time
	NewDateSupply      time.Time
	NewDateSupplyUntil time.Time
}

type CheckGeoDataResult struct {
	Message sql.NullString
}

const orderEditStartQuery = `EXECUTE [Orders].[OrderEdit@Start]
  @OrderId,
  @NewDateSupply,
  @NewDateSupplyUntil,
  @Message OUTPUT,
  @DateDeadLineEdit OUTPUT
`

type StartDataRequest struct {
	OrderID            int32
	NewDateSupply      time.Time
	NewDateSupplyUntil time.Time
}

type StartDataResult struct {
	Message          string
	DateDeadLineEdit string
}

const orderEditCancelQuery = `EXECUTE [Orders].[OrderEdit@Cancel]
  @OrderId,
  @Job,
  @Message OUTPUT,
  @DateDeadLineEdit OUTPUT,
  @NewDateSupply OUTPUT,
  @NewDateSupplyUntil OUTPUT
`

type CancelDataRequest struct {
	OrderID int32
	Job     bool
}

type CancelDataResult struct {
	Message            sql.NullString
	DateDeadLineEdit   sql.NullString
	NewDateSupply      sql.NullString
	NewDateSupplyUntil sql.NullString
}

const (
	orderEditCommitQuery = `EXECUTE [Orders].[OrderEdit@Commit]
  		@OrderId,
  		@Comment,
        @lines,
  		@Cutlery,
  		@Message OUTPUT
	`
	orderEditCommitProductTVPType = "[Orders].[TLinesUniversal_v5]"
)

type CommitDataRequest struct {
	OrderID int32
	Comment null.String
	Cutlery null.Int32
	Product []CommitProduct // TVP [Orders].[TLinesUniversal_v5].
}

type CommitProduct struct {
	ProductID       int32    `db:"Id_tov"`
	Quantity        int32    `db:"Quantity"`
	ManufacturerID  *int32   `db:"Id_kontr"`
	BaseSum         float64  `db:"Base_Sum"`
	Amount          *int32   `db:"Amount"`
	Price           float64  `db:"Price"`
	PriceType       int32    `db:"Disc_type"`
	IsGreenPrice    bool     `db:"Green"`
	ContractTypeID  int32    `db:"Id_contract_type"`
	ShopNoPartner   int32    `db:"ShopNo_partner"`
	QuantityOrdered *float64 `db:"Quantity_ordered"`
	AmountOrdered   int8     `db:"Amount_ordered"`
	DiscActionProc  int32    `db:"Disc_action_proc"`
	DiscountSum     *float64 `db:"Disc_summ"`
	AmountDecimal   float64  `db:"Amount_decimal"`
	SumOrdered      float64  `db:"Sum_ordered"`
	OrderNum        int8     `db:"Order_num"`
	ShopNumber      int32    `db:"WareHouse"`
	DscValue        float64  `db:"DscValue"`
	BasePrice       float64  `db:"BasePrice"`
	DateProdSince   int8     `db:"date_prod_since"`
	ShopNoLine      int32    `db:"shopno_line"`
	PrivilegeUsed   int8     `db:"PrivilegeUsed"`
	ActionID        *int32   `db:"ActionId"`
	PrivilegeID     *int32   `db:"PrivilegeId"`
}

type CommitDataResult struct {
	Message sql.NullString
}

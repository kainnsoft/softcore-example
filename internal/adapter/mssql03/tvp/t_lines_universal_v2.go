package tvp

import (
	"time"
)

const TLinesUniversalV2TVPType = "[Orders].[TLinesUniversal_v2]"

type TLinesUniversalV2 struct {
	IDTov           int64
	Quantity        *float64
	IDKontr         *int64
	BaseSum         *float64
	Amount          *int64
	Price           *float64
	DiscType        *int64
	Green           bool
	IDContractType  *int64
	ShopNoPartner   *int64
	QuantityOrdered *float64
	AmountOrdered   *int64
	DiscActionProc  *int64
	DiscSumm        *float64
	AmountDecimal   *float64
	SumOrdered      *float64
	OrderNum        *int64
	WareHouse       *int64
	DscValue        *float64
	BasePrice       *float64
	DateProdSince   *time.Time
}

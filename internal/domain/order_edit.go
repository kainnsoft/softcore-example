package domain

import "github.com/guregu/null/v5"

type OrderEditCommand struct {
	OrderID   string
	OrderEdit bool
}

type OrderEditResponse struct {
	Message           string
	ShouldSupplyAt    int64
	ShouldSupplyUntil int64
	EditDeadline      int64
}

type OrderEditCommitCommand struct {
	OrderID  string
	Comment  null.String
	Cutlery  null.Int32
	Products []OrderEditCommitProduct
}

type OrderEditCommitProduct struct {
	ProductID       string
	ManufacturerID  null.String
	Quantity        int32
	IsGreenPrice    bool
	ShopNumber      int32
	BaseSum         float64
	Amount          null.Int32
	Price           float64
	QuantityOrdered null.Float
	AmountDecimal   float64
	PriceType       null.Int32
	DiscountSum     null.Float
	PrivilegeID     null.Int32
	ActionID        null.Int32
}

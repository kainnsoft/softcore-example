package domain

import "github.com/guregu/null/v5"

type PaymentCommand struct {
	OrderID       string
	PaymentCardID null.String
}

type PaymentResult struct {
	Result     int32
	Message    string
	FailureIDs []int32
}

type Pay struct {
	ID    string
	Type  string
	Value string
}

type FrontolPaymentCommand struct {
	OrderID            string
	IsNeedToPay        bool
	PickerID           string
	AppVersion         string
	Inn                string
	Number             string
	ShopNumber         int64
	PartnerShopNumber  int64
	FrontolStatus      string
	OrderType          int64
	PartnerID          string
	PayMsg             string
	PaymentResult      string
	PaymentType        string
	Pays               []Pay
	PhoneCard          string
	Email              string
	ClientCardID       string
	VerificationResult int32
	Lines              []Lines
	IsRepeatPay        bool
	IsNonPayable       bool
}

type FrontolPaymentResult struct{}

type Lines struct {
	ProductID         string
	ManufacturerID    string
	Quantity          float64
	IsGreenPrice      bool
	Warehouse         int32
	Price             float64
	CustomerPrice     float64
	CommonDiscount    float64
	PriceType         int32
	PrivilegeID       string
	ResultCode        int32 // 0 - операция продажи.
	PartnerID         string
	MarkingDataMatrix string
}

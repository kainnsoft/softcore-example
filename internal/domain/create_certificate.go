package domain

import "github.com/guregu/null/v5"

type CreateCertificateV1Command struct {
	LoyaltyCardNumber string
	PaymentCardID     string
	Email             string
	CreationSource    string
	Bonuses           null.Float
	CountedOffers     []CreateCertificateCountedOffer
}

type CreateCertificateCountedOffer struct {
	ProductID string
	Quantity  int64
	Price     CreateCertificatePrice
}

type CreateCertificatePrice struct {
	Total     float64
	BasePrice float64
}

type CreateCertificateV1Result struct {
	SubOrderID string
}

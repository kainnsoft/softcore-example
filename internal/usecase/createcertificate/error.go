package certificate

import "errors"

var (
	ErrCertificateEmptyCountedOffers = errors.New("еmpty goods list not allowed")
	ErrOrderCouldNotBeCreated        = errors.New("order could not be created")
	ErrCouponTypeNotFound            = errors.New("no coupon types found ")
	ErrCouldNotGenerateCertificate   = errors.New("could not generate certificate")
)

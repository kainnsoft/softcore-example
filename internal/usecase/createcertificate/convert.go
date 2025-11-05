package certificate

import (
	"fmt"
	"strconv"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/mobileservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql01/gencertificates"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql01/getcoupontype"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/createcertificate"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/setcertificate"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/tvp"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
)

const (
	generatedKeyLength int8  = 13
	userName                 = "Управление заказами"
	creationSourceWeb        = "web"
	creationSourceID   int64 = 10
)

func (uc *Usecase) toGenCertificatesRequest(
	good Good) gencertificates.Request {
	return gencertificates.Request{
		Count:        good.Quantity,
		IDTypeCoupon: good.CouponTypeID,
		UserAdd:      userName,
		Len:          generatedKeyLength,
	}
}

func (uc *Usecase) toCreateCertificateRequest(
	cmd *domain.CreateCertificateV1Command, goods []Good) (
	*createcertificate.Request, error) {
	paymentCardID, err := stringToInt64(cmd.PaymentCardID)
	if err != nil {
		return nil, fmt.Errorf("invalid payment_card_id: %w", err)
	}

	creationSource, err := uc.parseCreationSource(cmd.CreationSource)
	if err != nil {
		return nil, err
	}

	orderLines := make([]tvp.TLinesUniversalV2, 0, len(goods))

	for _, good := range goods {
		orderLines = append(orderLines, tvp.TLinesUniversalV2{
			IDTov:    good.ID,
			Quantity: func(v int64) *float64 { f := float64(v); return &f }(good.Quantity),
			Price:    &good.BasePrice,
			BaseSum:  &good.TotalPrice,
		})
	}

	return &createcertificate.Request{
		Number:     null.NewString(cmd.LoyaltyCardNumber, cmd.LoyaltyCardNumber != ""),
		Params:     null.String{}, // null.
		CardRN:     null.NewInt(paymentCardID, paymentCardID != 0),
		Email:      cmd.Email,
		SumBonus:   cmd.Bonuses,
		Source:     null.NewInt(creationSource, creationSource != 0),
		OrderLines: orderLines,
	}, nil
}

func (uc *Usecase) toGetCoupontypeReq(tovs []int64) *getcoupontype.Request {
	req := make(getcoupontype.Request, 0, len(tovs))

	for _, tov := range tovs {
		req = append(req, tvp.TTovsID{TovID: tov})
	}

	return &req
}

func (uc *Usecase) toSetCertificateRequest(orderID int64,
	goods []Good) *setcertificate.Request {
	certs := make([]tvp.TCertificates, 0)

	for _, good := range goods {
		for _, cert := range good.Certificates {
			certs = append(certs, tvp.TCertificates{
				IDTov:        good.ID,
				IDTypeCoupon: good.CouponTypeID,
				Certificate:  strconv.Itoa(int(cert)),
			})
		}
	}

	return &setcertificate.Request{
		OrderID:       orderID,
		Certificates:  null.String{}, // null.
		TCertificates: certs,
	}
}

func (uc *Usecase) toCalculateRequest(orderID int64,
	goods []Good) *mobileservice.CalculateRequest {
	orderLines := make([]mobileservice.CalculateOrderLines, 0, len(goods))
	for _, good := range goods {
		orderLines = append(orderLines, mobileservice.CalculateOrderLines{
			IDTov:    good.ID,
			Quantity: float64(good.Quantity),
		})
	}

	return &mobileservice.CalculateRequest{
		IDOrder:               orderID,
		NeedToPay:             1,
		ShopNo:                1,
		PickerID:              0,
		DeviceID:              "1",
		AppVersion:            "cert",
		IDAssemblySheetHeader: 0,
		OrderLines:            orderLines,
		TovDM:                 nil,
		LinesDiff:             nil,
		Packages:              nil,
		RepeatPay:             null.BoolFrom(false),
		ExtSettings:           0,
	}
}

func (uc *Usecase) parseCreationSource(source string) (int64, error) {
	if source == creationSourceWeb {
		return creationSourceID, nil
	}

	return 0, fmt.Errorf("invalid creation_source: %s", source)
}

func stringToInt64(s string) (int64, error) {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse int: %w", err)
	}

	return i, nil
}

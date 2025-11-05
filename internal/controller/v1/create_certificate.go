package v1

import (
	"context"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	pb "gitlab-vv.devlib/auto/uz/uz-schemes/api/uzmessage/gen/v1"
)

func (ctrl Controller) CreateCertificateV1(
	ctx context.Context,
	request *pb.CreateCertificateV1Request,
) (*pb.CreateCertificateV1Response, error) {
	ctx, span := ctrl.tracer.StartSpan(ctx, "Controller: CreateCertificateV1")
	defer span.End()

	err := request.ValidateAll()
	if err != nil {
		return nil, ctrl.mapErr("request.ValidateAll", domain.NewInvalidArgumentError(err.Error()), span)
	}

	res, err := ctrl.usecases.CreateCertificate.Execute(ctx, ctrl.pbToCreateCertificateV1(request))
	if err != nil {
		return nil, ctrl.mapErr("CreateCertificate.Execute", err, span)
	}

	return &pb.CreateCertificateV1Response{SuborderId: res.SubOrderID}, nil
}

func (ctrl Controller) pbToCreateCertificateV1(req *pb.CreateCertificateV1Request) *domain.CreateCertificateV1Command {
	bonuses := null.FloatFromPtr(req.Bonuses)

	countedOffers := make([]domain.CreateCertificateCountedOffer, len(req.CountedOffer))
	for i, offer := range req.CountedOffer {
		countedOffers[i] = domain.CreateCertificateCountedOffer{
			ProductID: offer.ProductId,
			Quantity:  offer.Quantity,
			Price: domain.CreateCertificatePrice{
				Total:     offer.Price.Total,
				BasePrice: offer.Price.BasePrice,
			},
		}
	}

	return &domain.CreateCertificateV1Command{
		LoyaltyCardNumber: req.LoyaltyCardNumber,
		PaymentCardID:     req.PaymentCardId,
		Email:             req.Email,
		CreationSource:    req.CreationSource.String(),
		Bonuses:           bonuses,
		CountedOffers:     countedOffers,
	}
}

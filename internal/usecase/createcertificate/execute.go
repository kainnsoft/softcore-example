package certificate

import (
	"context"
	"fmt"
	"strconv"

	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
)

func (uc Usecase) Execute(
	ctx context.Context,
	req *domain.CreateCertificateV1Command,
) (*domain.CreateCertificateV1Result, error) {
	goodsCollection, err := uc.prepareGoodsCollection(ctx, req)
	if err != nil {
		return nil, err
	}

	goods := goodsCollection.ToGoods()

	createCertReq, err := uc.toCreateCertificateRequest(req, goods)
	if err != nil {
		return nil, domain.NewInvalidArgumentError(err.Error())
	}

	createCertResp, err := uc.createCertificateExecutor.Execute(ctx, createCertReq)
	if err != nil {
		return nil, domain.NewComplexError(ErrOrderCouldNotBeCreated,
			fmt.Sprintf("createCertificateExecutor.Execute: %v", err))
	}

	if createCertResp.Message != "" {
		return nil, domain.NewComplexError(ErrOrderCouldNotBeCreated,
			fmt.Sprintf("createCertificateExecutor.Execute: %s", createCertResp.Message))
	}

	_, err = uc.setCertificateExecutor.Execute(
		ctx, uc.toSetCertificateRequest(createCertResp.Result, goods))
	if err != nil {
		return nil, fmt.Errorf("setCertificateExecutor.Execute: %w", err)
	}

	_, err = uc.httpClients.Calculate.Execute(ctx, uc.toCalculateRequest(createCertResp.Result, goods))
	if err != nil {
		return nil, fmt.Errorf("uc.httpClients.Calculate.Execute: %w", err)
	}

	return &domain.CreateCertificateV1Result{
		SubOrderID: strconv.Itoa(int(createCertResp.Result)),
	}, nil
}

func (uc *Usecase) prepareGoodsCollection(ctx context.Context,
	req *domain.CreateCertificateV1Command) (*GoodsCollection, error) {
	goodsCollection := NewGoodsCollection()

	for _, offer := range req.CountedOffers {
		productID, err := stringToInt64(offer.ProductID)
		if err != nil {
			return nil, domain.NewInvalidArgumentError(fmt.Sprintf("invalid product_id: %v", err))
		}

		goodsCollection.AddGood(offer.ProductID, Good{
			ID:         productID,
			BasePrice:  offer.Price.BasePrice,
			TotalPrice: offer.Price.Total,
			Quantity:   offer.Quantity,
		})
	}

	tovs, err := goodsCollection.ToIntIDs()
	if err != nil {
		return nil, domain.NewInvalidArgumentError(err.Error())
	}

	getCouponTypeResp, err := uc.getCouponTypeExecutor.Execute(ctx, uc.toGetCoupontypeReq(tovs))
	if err != nil {
		return nil, fmt.Errorf("uc.getCouponTypeExecutor.Execute: %w", err)
	}

	if len(getCouponTypeResp) == 0 {
		return nil, domain.NewComplexError(ErrCouponTypeNotFound,
			"getCouponTypeExecutor.Execute: empty response")
	}

	for _, good := range getCouponTypeResp {
		goodsCollection.AddCouponTypeID(good.TovID, good.CouponTypeID.String())
	}

	goods := goodsCollection.ToGoods()
	for _, good := range goods {
		certs, genCertificatesErr := uc.genCertificatesExecutor.Execute(ctx, uc.toGenCertificatesRequest(good))
		if genCertificatesErr != nil {
			return nil, domain.NewComplexError(ErrCouldNotGenerateCertificate,
				fmt.Sprintf("genCertificatesExecutor.Execute: %v", genCertificatesErr))
		}

		if len(certs) == 0 {
			return nil, domain.NewComplexError(ErrCouldNotGenerateCertificate,
				"genCertificatesExecutor.Execute: empty response")
		}

		goodsCollection.AddCertificates(strconv.Itoa(int(good.ID)), certs)
	}

	return goodsCollection, nil
}

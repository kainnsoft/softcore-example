package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	pb "gitlab-vv.devlib/auto/uz/uz-schemes/api/softcore/gen/v1"
)

func (ctrl Controller) PaymentV1(
	ctx context.Context,
	req *pb.PaymentV1Request,
) (*pb.PaymentV1Response, error) {
	ctx, span := ctrl.tracer.StartSpan(ctx, "Controller: PaymentV1")
	defer span.End()

	err := req.ValidateAll()
	if err != nil {
		return nil, ctrl.mapErr("request.ValidateAll", domain.NewInvalidArgumentError(err.Error()), span)
	}

	res, err := ctrl.usecases.Payment.Execute(ctx, domain.PaymentCommand{
		OrderID:       req.SuborderId,
		PaymentCardID: null.StringFromPtr(req.PaymentCardId),
	})
	if err != nil {
		if errors.Is(err, domain.ErrOrderNotValid) {
			return nil,
				ctrl.mapErr("ctrl.usecases.Payment.Execute", domain.NewInvalidArgumentError(err.Error()), span)
		}

		return nil, fmt.Errorf("ctrl.usecases.Payment.Execute: %w", err)
	}

	return domainToResp(res), nil
}

func domainToResp(res domain.PaymentResult) *pb.PaymentV1Response {
	failureIDs := make([]*pb.FailureIDs, len(res.FailureIDs))
	for i, failureID := range res.FailureIDs {
		failureIDs[i] = &pb.FailureIDs{FailureId: failureID}
	}

	return &pb.PaymentV1Response{
		Result:     res.Result,
		Message:    res.Message,
		FailureIds: failureIDs,
	}
}

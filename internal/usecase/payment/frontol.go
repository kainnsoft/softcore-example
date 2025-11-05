package payment

import (
	"context"
	"fmt"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/frontol"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase/utils"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/uznull"
)

func (puc paymentUseCase) executeFrontol(
	ctx context.Context,
	resultReq ordercollected.ResultsRequest,
) (domain.PaymentResult, error) {
	res, errGetResults := puc.resultsV2Executor.Execute(ctx, resultReq)
	if errGetResults != nil {
		return domain.PaymentResult{}, fmt.Errorf("results: %w", errGetResults)
	}

	if puc.isCallFrontol(resultReq, res) {
		err := puc.httpClients.Frontol.Execute(ctx, frontol.Cmd{
			Params: puc.toFrontolParams(resultReq, res),
		})

		if err != nil {
			return domain.PaymentResult{}, fmt.Errorf("uc.httpClients.Frontol.Execute: %w", err)
		}
	}

	return domain.PaymentResult{}, nil
}

func (puc paymentUseCase) toResultRequest(in domain.PaymentCommand,
	fiscalPutCmd payservice.BasketPayFiscalPutCommand) (ordercollected.ResultsRequest, error) {
	paymentCmd := domain.FrontolPaymentCommand{
		OrderID: in.OrderID, //nolint:govet // business
	}

	pickerID, errToInt := utils.StringToInt64(paymentCmd.PickerID)
	if errToInt != nil {
		return ordercollected.ResultsRequest{}, fmt.Errorf("picker_id: %w", errToInt)
	}

	frStatus, errToInt := utils.StringToInt64(paymentCmd.FrontolStatus)
	if errToInt != nil {
		return ordercollected.ResultsRequest{}, fmt.Errorf("frontol status: %w", errToInt)
	}

	return ordercollected.ResultsRequest{
		Request: ordercollected.ResultsInput{
			OrderID:          fiscalPutCmd.RequestData.OrderID,
			NeedToPay:        1,
			PickerID:         pickerID,
			AppVersion:       paymentCmd.AppVersion,
			RepeatPay:        false,
			FrontStatus:      frStatus,
			ResultPay:        0,
			Otp:              nil,
			MsgPay:           "",
			VerResult:        1,
			CalcOrderDetails: []ordercollected.CalcOrderDetail{},
		},
	}, nil
}

//nolint:gocyclo,cyclop// business logic (I don't know how to split it)
func (puc paymentUseCase) isCallFrontol(req ordercollected.ResultsRequest,
	res ordercollected.ResultsV2Data) bool {
	if req.Request.VerResult != 1 || req.Request.RepeatPay {
		return false
	}

	paymentOk := res.Response.PayResult != -1
	payWay := res.Response.PayWay.Int64

	switch {
	case res.Response.INN.Valid && (payWay == 2 || payWay == 5) && paymentOk:
		return true
	case payWay == 0 && res.Response.PayResult == 1:
		return true
	case !res.Response.INN.Valid && (payWay == 3 || payWay == 4) && paymentOk:
		return true
	}

	return false
}

func (puc paymentUseCase) toFrontolParams(req ordercollected.ResultsRequest,
	res ordercollected.ResultsV2Data) frontol.Params {
	return frontol.Params{
		Status:     null.NewInt(res.Response.FrontStatus.Int64, res.Response.FrontStatus.Valid),
		IDOrder:    null.IntFrom(int64(req.Request.OrderID)),
		CashID:     null.NewInt(res.Response.CashID.Int64, res.Response.CashID.Valid),
		PickUp:     uznull.IntFromBool(res.Response.PickUp),
		PickerID:   null.IntFrom(req.Request.PickerID),
		AppVersion: null.StringFrom(req.Request.AppVersion),
	}
}

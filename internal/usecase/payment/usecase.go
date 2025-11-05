package payment

import (
	"context"
	"fmt"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase/utils"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/unleash"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
)

const (
	online         = "online"
	noPaymentOuter = "no_payment_outer"
	terminal       = "terminal"
	cash           = "cash"
	cashbox        = "cashbox"
	b2b            = "b2b"
	qr             = "qr"
	partner        = "partner"
	sbp            = "sbp"
)

const (
	fsPrepaid  int32 = 3 // fromtol status for prepaid orders.
	fsPostpaid int32 = 5 // frontol status for delivery after payments.
)

const (
	statusCodeGroup4xx int = 4
	statusCodeGroup5xx int = 5
	statusCodeDivider  int = 100
)

type PaymentsExecutor interface {
	Execute(ctx context.Context, cmd domain.PaymentCommand) (domain.PaymentResult, error)
}

type paymentUseCase struct {
	httpClients       *httpclient.Clients
	dataGetExecutor   ordercollected.GetExecutor
	resultsExecutor   ordercollected.ResultsExecutor
	resultsV2Executor ordercollected.ResultsV2Executor
	unleashCli        *unleash.Client
	tracer            oteltracer.Tracing
}

func New(
	httpClients *httpclient.Clients,
	dataGetExecutor ordercollected.GetExecutor,
	resultsExecutor ordercollected.ResultsExecutor,
	resultsV2Executor ordercollected.ResultsV2Executor,
	unleashCli *unleash.Client,
	tracer oteltracer.Tracing,
) PaymentsExecutor {
	return &paymentUseCase{
		httpClients:       httpClients,
		dataGetExecutor:   dataGetExecutor,
		resultsExecutor:   resultsExecutor,
		resultsV2Executor: resultsV2Executor,
		unleashCli:        unleashCli,
		tracer:            tracer,
	}
}

func (puc paymentUseCase) Execute(ctx context.Context,
	command domain.PaymentCommand,
) (domain.PaymentResult, error) {
	isEnabledUpdateUz1302Temp := puc.unleashCli.IsEnabled(unleash.UpdateUz1302Temp)
	if !isEnabledUpdateUz1302Temp {
		return puc.execute(ctx, command)
	}

	request, errToRequest := puc.toRequest(command)
	if errToRequest != nil {
		return domain.PaymentResult{},
			fmt.Errorf("preparing request: %w", errToRequest)
	}

	_, errPay := puc.httpClients.Onpay.BasketFiscal.Execute(ctx, request)
	if errPay != nil {
		return domain.PaymentResult{}, fmt.Errorf("puc.httpClients.Onpay.BasketFiscal.Execute: %w", errPay)
	}

	resultReq, err := puc.toResultRequest(command, request)
	if err != nil {
		return domain.PaymentResult{}, fmt.Errorf("puc.toResultRequest: %w", err)
	}

	// isEnabledUpdateUz1302Temp == true.
	return puc.executeFrontol(ctx, resultReq)
}

func (puc paymentUseCase) toRequest(in domain.PaymentCommand) (payservice.BasketPayFiscalPutCommand, error) {
	command := domain.FrontolPaymentCommand{
		OrderID:      in.OrderID,
		ClientCardID: in.PaymentCardID.String,
	}

	params, err := puc.determinePayserviceParams(command)
	if err != nil {
		return payservice.BasketPayFiscalPutCommand{}, err
	}

	orderIDInt, errConvert := utils.StringToInt32(command.OrderID)
	if errConvert != nil {
		return payservice.BasketPayFiscalPutCommand{},
			fmt.Errorf("converting order id for payservice: %w", errConvert)
	}

	request := payservice.BasketPayFiscalPutCommand{
		Tracer: puc.tracer,
		RequestData: payservice.BasketPayFiscalPutV2Request{
			Number:         command.Number,
			ShopNumber:     command.ShopNumber,
			OrderID:        orderIDInt,
			IsNeedToPay:    true,
			IsNeedToFiscal: params.needFiscal,
			OrderType:      command.OrderType,
			PhoneCard:      command.PhoneCard,
			Email:          command.Email,
			ShopnoPartner:  command.PartnerShopNumber,
		},
	}
	if !params.shouldINNBeEmpty {
		request.RequestData.Inn = null.StringFrom(command.Inn)
	}

	if command.ClientCardID != "" {
		cardID, errConvertCard := utils.StringToInt64(command.ClientCardID)
		if errConvertCard != nil {
			return payservice.BasketPayFiscalPutCommand{}, fmt.Errorf("card_id: %w", errConvertCard)
		}

		request.RequestData.ClientCardID = cardID
	}

	if command.ClientCardID != "" {
		cardID, errConvertCard := utils.StringToInt64(command.ClientCardID)
		if errConvertCard != nil {
			return payservice.BasketPayFiscalPutCommand{}, fmt.Errorf("card_id: %w", errConvertCard)
		}

		request.RequestData.ClientCardID = cardID
	}

	lines := puc.toBasketPayFiscalPutV2OrderLines([]ordercollected.ResponseLine{})

	request.RequestData.ClientPaymentOrderLines = lines

	return request, nil
}

func (puc paymentUseCase) toBasketPayFiscalPutV2OrderLines(
	inLines []ordercollected.ResponseLine,
) []payservice.BasketPayFiscalPutV2OrderLine {
	basketLines := make([]payservice.BasketPayFiscalPutV2OrderLine, 0, len(inLines))

	for _, inLine := range inLines {
		payline := payservice.BasketPayFiscalPutV2OrderLine{
			ProductID:       inLine.ProductID.Int64,
			GreenPrice:      int(utils.BoolToSmallInt(inLine.IsGreenPrice.Bool)),
			Quantity:        inLine.Quantity.Float64,
			Price:           inLine.Price.Float64,
			CommonDiscount:  inLine.CommonDiscount.Int64,
			CustomerPrice:   inLine.CustomerPrice.Float64,
			Warehouse:       inLine.Warehouse.Int64,
			PriceType:       inLine.PriceType.Int64,
			ProductDiscount: inLine.ProductDiscount.Float64,
			ResultCode:      inLine.ResultCode.Int64,
			KontrID:         inLine.ManufacturerID.Int64,
			PriviledgeID:    inLine.PrivID.Int64,
		}

		if inLine.MarkingDataMatrix.String != "" {
			payline.MarkingDataMatrix = &inLine.MarkingDataMatrix.String
		}

		basketLines = append(basketLines, payline)
	}

	return basketLines
}

type payserviceParams struct {
	needFiscal       bool
	frontolStatus    int32
	shouldINNBeEmpty bool
}

// determinePayserviceParams business logic for processing different types of payments.
func (puc paymentUseCase) determinePayserviceParams(req domain.FrontolPaymentCommand) (payserviceParams, error) {
	switch req.PaymentType {
	case sbp, partner, qr:
		return payserviceParams{
			needFiscal:       true,
			frontolStatus:    fsPrepaid,
			shouldINNBeEmpty: false,
		}, nil
	case online:
		return payserviceParams{
			needFiscal:       true,
			frontolStatus:    fsPrepaid,
			shouldINNBeEmpty: false,
		}, nil
	case terminal:
		return payserviceParams{
			needFiscal:       true,
			frontolStatus:    fsPostpaid,
			shouldINNBeEmpty: false,
		}, nil
	case cash:
		return payserviceParams{
			needFiscal:       true,
			frontolStatus:    fsPostpaid,
			shouldINNBeEmpty: false,
		}, nil
	case cashbox: // this is the only case where we skip calling payservice since customer has already paid in a shop.
		return payserviceParams{}, fmt.Errorf("cashbox payments are not supported")
	case b2b:
		return payserviceParams{
			needFiscal:       false,
			frontolStatus:    fsPrepaid,
			shouldINNBeEmpty: false,
		}, nil
	default:
		return payserviceParams{}, fmt.Errorf("unexpected payment_type: %s", req.PaymentType)
	}
}

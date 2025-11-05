package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase/utils"
)

func (puc paymentUseCase) execute(
	ctx context.Context,
	command domain.PaymentCommand,
) (domain.PaymentResult, error) {
	orderID, getResp, err := puc.getOrderData(ctx, command)
	if err != nil {
		return domain.PaymentResult{}, fmt.Errorf("puc.getOrderData: %w", err)
	}

	var (
		statusCode int
		msgPay     string
	)

	basketFiscalResp, err := puc.callBasketFiscal(ctx, orderID, command, getResp)
	if err != nil {
		var basketFiscalPutError *domain.BasketFiscalPutError
		asHTTPError := errors.As(err, &basketFiscalPutError)

		if !errors.Is(err, domain.ErrBasketNotCalled) && !asHTTPError {
			return domain.PaymentResult{}, fmt.Errorf("puc.callBasketFiscal: %w", err)
		}

		if asHTTPError {
			statusCode = basketFiscalPutError.StatusCode / statusCodeDivider

			if basketFiscalResp != nil {
				msgPay = basketFiscalResp.ResponseData.PayResultMessage
			}
		}

		basketFiscalResp = nil
	}

	resultsInput, err := toResultRequest(orderID, basketFiscalResp, &getResp, statusCode, msgPay)
	if err != nil {
		return domain.PaymentResult{}, fmt.Errorf("toResultRequest: %w", err)
	}

	res, errGetResults := puc.resultsExecutor.Execute(ctx, ordercollected.ResultsRequest{
		Request: resultsInput,
	})
	if errGetResults != nil {
		return domain.PaymentResult{}, fmt.Errorf("results: %w", errGetResults)
	}

	outResult, err := gatherOutResult(res, basketFiscalResp, statusCode)
	if err != nil {
		return domain.PaymentResult{}, fmt.Errorf("gatherOutResult: %w", err)
	}

	return outResult, nil
}

func (puc paymentUseCase) getOrderData(
	ctx context.Context,
	cmd domain.PaymentCommand,
) (int32, ordercollected.Response, error) {
	orderID, err := utils.StringToInt32(cmd.OrderID)
	if err != nil {
		return 0, ordercollected.Response{}, fmt.Errorf("invalid order ID: %w", domain.ErrOrderNotValid)
	}

	getResp, err := puc.dataGetExecutor.Execute(ctx, ordercollected.Request{
		OrderID: orderID,
	})
	if err != nil {
		return 0, ordercollected.Response{}, fmt.Errorf("puc.dataGetExecutor.Execute: %w", err)
	}

	return orderID, getResp, nil
}

func (puc paymentUseCase) callBasketFiscal(
	ctx context.Context,
	orderID int32,
	inCommand domain.PaymentCommand,
	getResp ordercollected.Response,
) (*payservice.BasketPayFiscalPutResult, error) {
	if !puc.isBasketFiscalRequired(getResp) {
		return nil, fmt.Errorf("basket is missing: %w", domain.ErrBasketNotCalled)
	}

	request, err := puc.toBasketFiscalRequest(orderID, inCommand, getResp)
	if err != nil {
		return nil, fmt.Errorf("uc.toBasketFiscalRequest: %w", err)
	}

	res, errPay := puc.httpClients.Onpay.BasketFiscal.Execute(ctx, request)
	if errPay != nil {
		if bfResult, ok := puc.isRecoverableBasketFiscalError(errPay); ok {
			return bfResult, fmt.Errorf("puc.isRecoverableBasketFiscalError: %w", errPay)
		}

		return &res, fmt.Errorf("puc.basketFiscalExecutor.Execute: %w", errPay)
	}

	return &res, nil
}

func (puc paymentUseCase) isBasketFiscalRequired(getResp ordercollected.Response) bool {
	return (getResp.DataGetOutput.IsNeedToPay.Bool || getResp.DataGetOutput.IsNeedToFiscal.Bool) &&
		getResp.DataGetOutput.VerResult.Int64 == 1
}

func (puc paymentUseCase) isRecoverableBasketFiscalError(inErr error) (*payservice.BasketPayFiscalPutResult, bool) {
	var bfErr *domain.BasketFiscalPutError
	if !errors.As(inErr, &bfErr) || bfErr == nil {
		return nil, false
	}

	payResult400Msg, errMsg := parseAskedPayFiscalPutResponse(bfErr.PayResultMessage)
	if errMsg != nil {
		return nil, false
	}

	return &payservice.BasketPayFiscalPutResult{
		ResponseData: payservice.BasketPayFiscalPutV2Response{
			PayResultMessage: payResult400Msg.Message,
		},
	}, true
}

func toResultRequest(
	orderID int32,
	basketPayFiscalResp *payservice.BasketPayFiscalPutResult,
	getResp *ordercollected.Response,
	statusCode int,
	msgPay string,
) (ordercollected.ResultsInput, error) {
	needToPay := getNeedToPay(getResp)

	partnerID, err := orderedit.StringToInt64OrNil(getResp.DataGetOutput.PartnerID.String)
	if err != nil {
		if !errors.Is(err, orderedit.ErrStringToInt64PtrNotValid) {
			return ordercollected.ResultsInput{},
				fmt.Errorf("strconv.ParseInt(getResp.Output.PartnerID): %w", err)
		}

		partnerID = nil
	}

	calcOrderDetails := buildCalcOrderDetails(getResp, partnerID)

	resultsInput := ordercollected.ResultsInput{
		OrderID:          orderID,
		NeedToPay:        needToPay,
		PickerID:         getResp.DataGetOutput.PickerID.Int64,
		DeviceID:         getResp.DataGetOutput.DeviceID.String,
		AppVersion:       getResp.DataGetOutput.AppVersion.String,
		RepeatPay:        false,
		FrontStatus:      getResp.DataGetOutput.FrontStatus.Int64,
		VerResult:        getResp.DataGetOutput.VerResult.Int64,
		CalcOrderDetails: calcOrderDetails,
	}

	if basketPayFiscalResp != nil {
		resultsInput.ResultPay = basketPayFiscalResp.ResponseData.PayResult
		resultsInput.Otp = &basketPayFiscalResp.ResponseData.Otp
		resultsInput.MsgPay = basketPayFiscalResp.ResponseData.PayResultMessage

		return resultsInput, nil
	}

	resultsInput.ResultPay = getResultPay(getResp)
	resultsInput.Otp = nil
	resultsInput.MsgPay = ""

	switch statusCode {
	case statusCodeGroup4xx:
		resultsInput.MsgPay = msgPay
		resultsInput.ResultPay = -1
	case statusCodeGroup5xx:
		resultsInput.RepeatPay = true
		resultsInput.FrontStatus = 2
		resultsInput.ResultPay = -1
		resultsInput.VerResult = 1
	}

	return resultsInput, nil
}

func buildCalcOrderDetails(getResp *ordercollected.Response, partnerID *int64) []ordercollected.CalcOrderDetail {
	calcOrderDetails := make([]ordercollected.CalcOrderDetail, 0, len(getResp.DataGetResponseLines))

	for _, line := range getResp.DataGetResponseLines {
		strBarcode := strconv.Itoa(int(line.Barcode.Int64))
		discountCh := float64(line.CommonDiscount.Int64)

		calcOrderDetail := ordercollected.CalcOrderDetail{
			TovID:             line.ProductID.Int64,
			Barcode:           &strBarcode,
			KontrID:           line.ManufacturerID.Int64,
			DateManufactured:  nil,
			Quantity:          line.Quantity.Float64,
			IsGreenPrice:      line.IsGreenPrice.Bool,
			Warehouse:         line.Warehouse.Int64,
			Price:             line.Price.Float64,
			CalculatedPrice:   &line.CustomerPrice.Float64,
			DiscountCh:        &discountCh,
			PriceType:         line.PriceType.Int64,
			ResultCode:        &line.ResultCode.Int64,
			DscValue:          &line.ProductDiscount.Float64,
			LineID:            &line.LineID.Int64,
			PartnerID:         partnerID,
			MarkingDataMatrix: &line.MarkingDataMatrix.String,
		}

		calcOrderDetails = append(calcOrderDetails, calcOrderDetail)
	}

	return calcOrderDetails
}

func gatherOutResult(
	res ordercollected.ResultsData,
	basketFiscalResp *payservice.BasketPayFiscalPutResult,
	statusCode int,
) (domain.PaymentResult, error) {
	outResult, err := convertResultsToDomain(res)
	if err != nil {
		return domain.PaymentResult{}, fmt.Errorf("convertResultsToDomain: %w", err)
	}

	if basketFiscalResp == nil {
		switch statusCode {
		case statusCodeGroup5xx:
			outResult.FailureIDs = []int32{27}
		default:
			outResult.FailureIDs = []int32{}
		}

		return outResult, nil
	}

	failureIDs, err := getFailureIDs(basketFiscalResp.ResponseData.FailureIDs, statusCode)
	if err != nil {
		return domain.PaymentResult{}, fmt.Errorf("getFailureIDs: %w", err)
	}

	outResult.FailureIDs = failureIDs

	return outResult, nil
}

func (puc paymentUseCase) toBasketFiscalRequest(
	orderID int32,
	inCommand domain.PaymentCommand,
	command ordercollected.Response,
) (payservice.BasketPayFiscalPutCommand, error) {
	var (
		clientCardID int64
		err          error
	)

	if inCommand.PaymentCardID.Ptr() != nil {
		clientCardID, err = utils.StringToInt64(inCommand.PaymentCardID.String)
		if err != nil {
			return payservice.BasketPayFiscalPutCommand{}, fmt.Errorf("invalid payment_card_id: %w", err)
		}
	} else {
		clientCardID = command.DataGetOutput.ClientCardID.Int64
	}

	request := payservice.BasketPayFiscalPutCommand{
		Tracer: puc.tracer,
		RequestData: payservice.BasketPayFiscalPutV2Request{
			Number:         command.DataGetOutput.Number.String,
			ShopNumber:     command.DataGetOutput.ShopNumber.Int64,
			OrderID:        orderID,
			IsNeedToPay:    command.DataGetOutput.IsNeedToPay.Bool,
			IsNeedToFiscal: command.DataGetOutput.IsNeedToFiscal.Bool,
			OrderType:      command.DataGetOutput.OrderType.Int64,
			PhoneCard:      command.DataGetOutput.PhoneCard.String,
			Email:          command.DataGetOutput.Email.String,
			ShopnoPartner:  command.DataGetOutput.ShopnoPartner.Int64,
			PartnerID:      null.StringFrom(command.DataGetOutput.PartnerID.String),
			Inn:            null.StringFrom(command.DataGetOutput.Inn.String),
			ClientCardID:   clientCardID,
		},
	}

	lines := puc.toBasketPayFiscalPutV2OrderLines(command.DataGetResponseLines)

	request.RequestData.ClientPaymentOrderLines = lines

	return request, nil
}

func getFailureIDs(input string, statusCode int) ([]int32, error) {
	if input == "" {
		return nil, nil
	}

	if statusCode == statusCodeGroup5xx {
		input = "27"
	}

	parts := strings.Split(input, ",")

	var ids []int32

	for _, idStr := range parts {
		idStr = strings.TrimSpace(idStr)
		if idStr == "" {
			continue
		}

		id, err := strconv.ParseInt(idStr, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("strconv.ParseInt(FailureID): %s, %w", idStr, err)
		}

		ids = append(ids, int32(id))
	}

	return ids, nil
}

func convertResultsToDomain(
	resResult ordercollected.ResultsData,
) (domain.PaymentResult, error) {
	var responseObject domain.PaymentResult

	okResult := removeControlChars(resResult.Response)

	err := json.Unmarshal([]byte(okResult), &responseObject)
	if err != nil {
		return responseObject, fmt.Errorf("resResult json.Unmarshal: %w", err)
	}

	return responseObject, nil
}

func parseAskedPayFiscalPutResponse(
	basketFiscalPutMsg []byte,
) (payservice.BasketPayFiscalPutErrResponse, error) {
	var responseObject payservice.BasketPayFiscalPutErrResponse

	err := json.Unmarshal(basketFiscalPutMsg, &responseObject)
	if err != nil {
		return responseObject, fmt.Errorf("basketFiscalPutMsg json.Unmarshal: %w", err)
	}

	return responseObject, nil
}

func getResultPay(getResp *ordercollected.Response) int32 {
	if !getResp.DataGetOutput.IsNeedToPay.Bool &&
		!getResp.DataGetOutput.IsNeedToFiscal.Bool &&
		getResp.DataGetOutput.VerResult.Int64 == 1 {
		return 1
	}

	return 0
}

func getNeedToPay(getResp *ordercollected.Response) int32 {
	if getResp.DataGetOutput.IsNeedToPay.Bool ||
		getResp.DataGetOutput.IsNeedToFiscal.Bool ||
		getResp.DataGetOutput.VerResult.Int64 == 1 {
		return 1
	}

	return 0
}

func removeControlChars(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")

	return s
}

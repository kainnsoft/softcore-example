package payservice

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
)

const BasketFiscalPutEndpoint = "/v1/basket-pay-fiscal-put"

type basketFiscalExecutor struct {
	client *Client
}

type BasketFiscalExecutor decorator.RequestExecutor[BasketPayFiscalPutCommand, BasketPayFiscalPutResult]

func NewBasketFiscalPutExecutor(client *Client) BasketFiscalExecutor {
	return basketFiscalExecutor{
		client: client,
	}
}

func (bfe basketFiscalExecutor) Execute(
	ctx context.Context,
	cmd BasketPayFiscalPutCommand,
) (BasketPayFiscalPutResult, error) {
	request := RequestCommand{
		methodName:  http.MethodPost,
		endpointURL: BasketFiscalPutEndpoint,
		data:        cmd.RequestData,
		traceID:     cmd.TraceID,
		tracer:      cmd.Tracer,
	}

	requester := NewRequester[BasketPayFiscalPutV2Response](bfe.client)

	res, err := requester.Execute(ctx, request)
	if err != nil {
		var httpErr *HTTPError
		if errors.As(err, &httpErr) {
			basketFiscalPutError := domain.NewBasketFiscalPutError(httpErr.Body, httpErr.StatusCode)

			return BasketPayFiscalPutResult{
				ResponseData: res,
			}, basketFiscalPutError
		}

		return BasketPayFiscalPutResult{
			ResponseData: res,
		}, fmt.Errorf("requester.Execute: %w", err)
	}

	return BasketPayFiscalPutResult{
		ResponseData: res,
	}, nil
}

type BasketPayFiscalPutCommand struct {
	TraceID     string
	Tracer      oteltracer.Tracing
	RequestData BasketPayFiscalPutV2Request
}

type BasketPayFiscalPutResult struct {
	ResponseData BasketPayFiscalPutV2Response
}

type BasketPayFiscalPutV2Request struct {
	Number                  string                          `json:"number"`
	ShopNumber              int64                           `json:"shop_number"`
	OrderID                 int32                           `json:"order_id"`
	IsNeedToPay             bool                            `json:"is_need_to_pay"`
	IsNeedToFiscal          bool                            `json:"is_need_to_fiscal"`
	PartnerID               null.String                     `json:"partner_id"`
	Inn                     null.String                     `json:"inn"`
	OrderType               int64                           `json:"order_type"`
	PhoneCard               string                          `json:"phone_card"`
	Email                   string                          `json:"email"`
	ClientCardID            int64                           `json:"client_card_id"`
	ClientPaymentOrderLines []BasketPayFiscalPutV2OrderLine `json:"order_lines"`
	ShopnoPartner           int64                           `json:"shopno_partner"`
}

type BasketPayFiscalPutV2OrderLine struct {
	ProductID         int64   `json:"product_id"`      // required.
	GreenPrice        int     `json:"green_price"`     // required.
	Quantity          float64 `json:"quantity"`        // required.
	Price             float64 `json:"price"`           // required.
	CommonDiscount    int64   `json:"common_discount"` // required.
	CustomerPrice     float64 `json:"customer_price"`  // required.
	MarkingDataMatrix *string `json:"marking_data_matrix"`
	Warehouse         int64   `json:"warehouse"`
	PriceType         int64   `json:"price_type"`
	ProductDiscount   float64 `json:"product_discount"`
	ResultCode        int64   `json:"result_code"`
	KontrID           int64   `json:"id_kontr"`
	PriviledgeID      int64   `json:"id_priv"`
}

type BasketPayFiscalPutV2Response struct {
	PayResult        int32  `json:"pay_result"`
	PayResultMessage string `json:"pay_result_message"`
	FiscTrxUID       string `json:"fisc_trx_uid"`
	Otp              int32  `json:"otp"`
	FailureIDs       string `json:"failure_ids"`
}

type BasketPayFiscalPutErrResponse struct {
	Code    int32   `json:"code"`
	Message string  `json:"message"`
	Details []int32 `json:"details"`
}

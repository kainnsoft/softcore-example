package payservice

import (
	"context"
	"fmt"
	"net/http"

	"github.com/guregu/null/v5"
	"github.com/shopspring/decimal"
	"gitlab-vv.devlib/auto/uz/decorator"
)

const BasketPriceEndpoint = "/v1/basket-price"

type BasketPriceCommand struct {
	BasketPriceV1Request BasketPriceV1Request
	TraceID              string
}

type BasketPriceV1Request struct {
	IsOnline           int                  `json:"is_online"`
	Lines              []BasketPriceV1Lines `json:"lines"`
	Number             string               `json:"number"`
	Service            string               `json:"service"`
	Shops              []BasketPriceShop    `json:"shops"`
	ShowLinesWithError int                  `json:"show_lines_with_error"`
}

type BasketPriceV1Lines struct {
	Barcode      string      `json:"barcode"`
	GreenPrice   int         `json:"green_price"`
	PartnerID    int         `json:"partner_id"`
	BasePrice    float64     `json:"base_price"`
	Price        string      `json:"price"`
	ProductID    string      `json:"product_id"`
	PartnerPrice null.String `json:"partner_price"`
	Quantity     float64     `json:"quantity"`
}

type BasketPriceShop struct {
	ShopNumber string `json:"shop_number"`
}

type BasketPriceResult struct {
	ResponseData BasketPriceResponse
}

type BasketPriceResponse struct {
	ShowLinesWithError int               `json:"show_lines_with_error"`
	Lines              []BasketPriceLine `json:"lines"`
}

type BasketPriceLine struct {
	Barcode           string          `json:"barcode"`
	CalculatedPrice   string          `json:"calculated_price"`
	ComboID           int             `json:"combo_id"`
	CommonDiscount    string          `json:"common_discount"`
	CustomerPrice     string          `json:"customer_price"`
	Ext1              string          `json:"ext1"`
	Ext2              string          `json:"ext2"`
	Ext3              string          `json:"ext3"`
	GreenPrice        string          `json:"green_price"`
	IDPriv            int             `json:"id_priv"`
	L2DscSum          int             `json:"l2_dsc_sum"`
	L2DscValue        int             `json:"l2_dsc_value"`
	L2IDPriv          int             `json:"l2_id_priv"`
	L2PriceType       int             `json:"l2_price_type"`
	LineID            int             `json:"line_id"`
	MarkingDataMatrix string          `json:"marking_data_matrix"`
	PartnerID         int             `json:"partner_id"`
	Price             decimal.Decimal `json:"price"`
	PriceName         string          `json:"price_name"`
	PriceType         string          `json:"price_type"`
	PrivPrivate       bool            `json:"priv_private"`
	PrivType          int             `json:"priv_type"`
	PrivUsed          int             `json:"priv_used"`
	ProductDiscount   string          `json:"product_discount"`
	ProductID         string          `json:"product_id"`
	Quantity          int             `json:"quantity"`
	ResultCode        string          `json:"result_code"`
	RpWithBonuses     int             `json:"rp_with_bonuses"`
}

type basketPriceExecutor struct {
	client *Client
}

type BasketPriceExecutor decorator.RequestExecutor[BasketPriceCommand, BasketPriceResult]

func NewBasketPriceExecutor(client *Client,
) BasketPriceExecutor {
	return basketPriceExecutor{
		client: client,
	}
}

func (bpe basketPriceExecutor) Execute(ctx context.Context, cmd BasketPriceCommand) (BasketPriceResult, error) {
	requester := NewRequester[BasketPriceResponse](bpe.client)

	resp, err := requester.Execute(ctx, RequestCommand{
		methodName:  http.MethodPost,
		endpointURL: BasketPriceEndpoint,
		data:        cmd.BasketPriceV1Request,
		traceID:     cmd.TraceID,
	})
	if err != nil {
		return BasketPriceResult{}, fmt.Errorf("requester.Execute: %w", err)
	}

	return BasketPriceResult{
		ResponseData: resp,
	}, nil
}

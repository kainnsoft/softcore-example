package payservice

import (
	"context"
	"fmt"
	"net/http"

	"gitlab-vv.devlib/auto/uz/decorator"
)

const BasketCostV2Endpoint = "/spBascketCostGetV2"

type BasketCostCommand struct {
	TraceID     string
	RequestData BasketCostV2RequestData
}

type BasketCostResult struct {
	Response BasketCostResponse
}

type BasketCostV2RequestData struct {
	IDOrder  int `json:"Id_Order"`
	Inn      int `json:"Inn"`
	IsOnline int `json:"isOnline"`
	Lines    []struct {
		BarCode           string `json:"BarCode"`
		BasePrice         int    `json:"Base_Price"`
		DiscountCh        int    `json:"Discount_Ch"`
		DscValue          int    `json:"Dsc_Value"`
		GreenPrice        int    `json:"GreenPrice"`
		IDLine            int    `json:"Id_Line"`
		IDPartner         int    `json:"Id_Partner"`
		IDTov             int    `json:"Id_Tov"`
		MarkingDataMatrix string `json:"MarkingDataMatrix"`
		Price             int    `json:"Price"`
		PriceType         int    `json:"Price_type"`
		Quantity          int    `json:"Quantity"`
	} `json:"Lines"`
	Number  string `json:"Number"`
	Service string `json:"Service"`
	Shops   []struct {
		ShopNo string `json:"ShopNo"`
	} `json:"Shops"`
	ShowLinesWithError int `json:"Show_Lines_With_Error"`
}

type BasketCostResponse struct {
	ResultCode    int             `json:"@ResultCode"`
	ResultMessage string          `json:"@ResultMessage"`
	Lines         []SPBascketLine `json:"Lines"`
}

type SPBascketLine struct {
	IDTov             string `json:"Id_Tov"`
	BarCode           string `json:"BarCode"`
	GreenPrice        string `json:"GreenPrice"`
	Quantity          string `json:"Quantity"`
	Price             string `json:"Price"`
	CalculatedPrice   string `json:"Calculated_Price"`
	CustomerPrice     string `json:"Customer_Price"`
	DiscountCh        string `json:"Discount_Ch"`
	PriceType         string `json:"Price_type"`
	IDPartner         string `json:"Id_Partner"`
	MarkingDataMatrix string `json:"MarkingDataMatrix"`
	ResultCode        string `json:"Result_Code"`
	DscValue          string `json:"Dsc_Value"`
	Ext1              string `json:"ext1"`
	Ext2              string `json:"ext2"`
	Ext3              string `json:"ext3"`
	IDLine            string `json:"Id_Line"`
	PrivUsed          int    `json:"priv_used"`
}

type basketCostExecutor struct {
	client *Client
}

type BasketCostExecutor decorator.RequestExecutor[BasketCostCommand, BasketCostResult]

func NewBasketCostExecutor(client *Client) BasketCostExecutor {
	return basketCostExecutor{
		client: client,
	}
}

func (bce basketCostExecutor) Execute(ctx context.Context, cmd BasketCostCommand) (BasketCostResult, error) {
	request := RequestCommand{
		methodName:  http.MethodPost,
		endpointURL: BasketCostV2Endpoint,
		data:        cmd.RequestData,
		traceID:     cmd.TraceID,
	}

	requester := NewRequester[BasketCostResponse](bce.client)

	resp, err := requester.Execute(ctx, request)
	if err != nil {
		return BasketCostResult{}, fmt.Errorf("requester.Execute: %w", err)
	}

	return BasketCostResult{
		Response: resp,
	}, nil
}

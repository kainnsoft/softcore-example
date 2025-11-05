package ordereditservice

import (
	"context"
	"fmt"
	"net/http"

	"gitlab-vv.devlib/auto/uz/decorator"
)

const geoGetDeliveryWorktimeEndpoint = "/v1/shops/delivery-worktime"

type geoGetDeliveryWorktimeExecutor struct {
	client *Client
}

type GeoGetDeliveryWorktimeExecutor decorator.RequestExecutor[
	GeoGetDeliveryWorktimeCommand, []GeoGetDeliveryWorktimeResponse]

func NewGeoGetDeliveryWorktimeExecutor(client *Client) GeoGetDeliveryWorktimeExecutor {
	return geoGetDeliveryWorktimeExecutor{
		client: client,
	}
}

func (ggdw geoGetDeliveryWorktimeExecutor) Execute(
	ctx context.Context,
	cmd GeoGetDeliveryWorktimeCommand,
) ([]GeoGetDeliveryWorktimeResponse, error) {
	request := RequestCommand{
		methodName:  http.MethodPost,
		endpointURL: geoGetDeliveryWorktimeEndpoint,
		data:        cmd.RequestData,
		traceID:     cmd.TraceID,
	}

	requester := NewRequester[[]GeoGetDeliveryWorktimeResponse](ggdw.client)

	res, err := requester.Execute(ctx, request)
	if err != nil {
		return []GeoGetDeliveryWorktimeResponse{}, fmt.Errorf("requester.Execute: %w", err)
	}

	return res, nil
}

type GeoGetDeliveryWorktimeCommand struct {
	TraceID     string
	RequestData GeoGetDeliveryWorktimeRequestData
}
type GeoGetDeliveryWorktimeRequestData struct {
	ShopNumber  int64  `json:"shop_no"`
	DateService string `json:"date_service"`
	Gettype     int64  `json:"gettype"`
}

type GeoGetDeliveryWorktimeResponse struct {
	ShopNumber         int64  `json:"shop_no"`
	DeliveryHoursFrom  string `json:"delivery_hours_from"` // время формата "ЧЧ:ММ:СС".
	DeliveryHoursUntil string `json:"delivery_hours_until"`
	DayOrderUntil      string `json:"day_order_until"`
}

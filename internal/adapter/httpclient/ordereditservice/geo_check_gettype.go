package ordereditservice

import (
	"context"
	"fmt"
	"net/http"

	"gitlab-vv.devlib/auto/uz/decorator"
)

const geoCheckGettypeEndpoint = "/v1/gettype"

type geoCheckGettypeExecutor struct {
	client *Client
}

type GEOCheckGettypeExecutor decorator.RequestExecutor[GeoCheckGettypeCommand, []GeoCheckGettypeResponse]

func NewGEOCheckGettypeExecutor(client *Client) GEOCheckGettypeExecutor {
	return geoCheckGettypeExecutor{
		client: client,
	}
}

func (gchg geoCheckGettypeExecutor) Execute(
	ctx context.Context,
	cmd GeoCheckGettypeCommand,
) ([]GeoCheckGettypeResponse, error) {
	request := RequestCommand{
		methodName:  http.MethodPost,
		endpointURL: geoCheckGettypeEndpoint,
		data:        cmd.RequestData,
		traceID:     cmd.TraceID,
	}

	requester := NewRequester[[]GeoCheckGettypeResponse](gchg.client)

	res, err := requester.Execute(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("requester.Execute: %w", err)
	}

	return res, nil
}

type GeoCheckGettypeCommand struct {
	TraceID     string
	RequestData GeoCheckGettypeRequestData
}
type GeoCheckGettypeRequestData struct {
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Number         string  `json:"number"`
	Shops          []int64 `json:"shops"`
	OrderStartTime string  `json:"order_start_time"`
	OrderEndTime   string  `json:"order_end_time"`
}

type GeoCheckGettypeResponse struct {
	GetType int64 `json:"gettype"`
}

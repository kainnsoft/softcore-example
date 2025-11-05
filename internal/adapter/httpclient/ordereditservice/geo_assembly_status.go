package ordereditservice

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"gitlab-vv.devlib/auto/uz/decorator"
)

const assemblyStatusEndpoint = "/api/v1/sheet/order/{order_id}/suspend"

type assemblyStatusExecutor struct {
	client *Client
}

type AssemblyStatusExecutor decorator.RequestExecutor[AssemblyStatusCommand, AssemblyStatusResponse]

func NewAssemblyStatusExecutor(client *Client) AssemblyStatusExecutor {
	return assemblyStatusExecutor{
		client: client,
	}
}

func (ggdw assemblyStatusExecutor) Execute(
	ctx context.Context,
	cmd AssemblyStatusCommand,
) (AssemblyStatusResponse, error) {
	urlWithOrderID := strings.Replace(
		assemblyStatusEndpoint,
		"{order_id}",
		strconv.FormatInt(int64(cmd.RequestData.OrderID), 10), 1)

	request := RequestCommand{
		methodName:  http.MethodPut,
		endpointURL: urlWithOrderID,
		data:        cmd.RequestData,
		traceID:     cmd.TraceID,
	}

	requester := NewRequester[AssemblyStatusResponse](ggdw.client)

	res, err := requester.Execute(ctx, request)
	if err != nil {
		return AssemblyStatusResponse{}, fmt.Errorf("requester.Execute: %w", err)
	}

	return res, nil
}

type AssemblyStatusCommand struct {
	TraceID     string
	RequestData AssemblyStatusRequestData
}
type AssemblyStatusRequestData struct {
	OrderID int32 `json:"order_id"`
}

type AssemblyStatusResponse struct {
	Message string `json:"message"`
}

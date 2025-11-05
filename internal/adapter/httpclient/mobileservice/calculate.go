package mobileservice

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/httpclient"
)

const calculateEndpoint = "/api/v1/internal_services/orderpicking/calculate"

type CalculateExecutor decorator.RequestExecutor[*CalculateRequest, *CalculateResponse]

type calculateExecutor struct {
	client      *http.Client
	baseURL     string
	token       string
	bearerToken string
	user        string
}

func NewCalculateExecutor(client *http.Client, baseURL, token, bearerToken, user string) CalculateExecutor {
	return calculateExecutor{
		client:      client,
		baseURL:     baseURL,
		token:       token,
		bearerToken: bearerToken,
		user:        user,
	}
}

func (ex calculateExecutor) Execute(ctx context.Context, req *CalculateRequest) (*CalculateResponse, error) {
	url, err := url.JoinPath(ex.baseURL, calculateEndpoint)
	if err != nil {
		return nil, fmt.Errorf("url.JoinPath: %w", err)
	}

	requester := httpclient.NewRequester[CalculateResponse](ex.client)

	request, err := requester.NewRequestWithContext(ctx, http.MethodPost,
		url, ex.bearerToken, req)
	if err != nil {
		return nil, fmt.Errorf("requester.NewRequestWithContext: %w", err)
	}

	request.Header.Set("X-VKUSVILL-DEVICE", ex.user)
	request.Header.Set("X-VKUSVILL-TOKEN", ex.token)

	resp, err := requester.Execute(request)
	if err != nil {
		return nil, fmt.Errorf("requester.Execute: %w", err)
	}

	return &resp, nil
}

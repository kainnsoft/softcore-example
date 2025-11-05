package payservice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	httpTrace "gitlab-vv.devlib/auto/platform/trace/http"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
)

type RequestCommand struct {
	methodName  string
	endpointURL string
	data        any
	traceID     string
	tracer      oteltracer.Tracing
}

type HTTPError struct {
	URL        string
	Status     string
	StatusCode int
	Body       []byte
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("error calling %s:\nstatus:%s\nresponseData: %s",
		e.URL, e.Status, e.Body)
}

type Client struct {
	userAgent   string
	httpClient  *http.Client
	baseURL     string
	onlinePayID string
}

func NewClient(httpClient *http.Client, appName, url, payID string) *Client {
	return &Client{
		userAgent:   appName,
		httpClient:  httpClient,
		baseURL:     url,
		onlinePayID: payID,
	}
}

type Requester[R any] struct {
	client *Client
}

// NewRequester returns requester for given response type.
func NewRequester[R any](c *Client) *Requester[R] {
	return &Requester[R]{
		client: c,
	}
}

func (requester *Requester[R]) Execute(ctx context.Context, command RequestCommand) (R, error) {
	ctx, span := command.tracer.StartSpan(ctx, "httpClient: Execute")
	defer span.End()

	var resultType R

	url, err := url.JoinPath(requester.client.baseURL, command.endpointURL)
	if err != nil {
		return resultType, fmt.Errorf("join path: %w", err)
	}

	body, errMarhsal := sonic.Marshal(command.data)
	if errMarhsal != nil {
		return resultType, fmt.Errorf("marshal: %w", errMarhsal)
	}

	headers := map[string]string{
		"x-auth-token":  requester.client.onlinePayID,
		"user-agent":    requester.client.userAgent,
		"uber-trace-id": command.traceID,
	}

	responseData, err := do[R](ctx, url, command.methodName, headers, bytes.NewBuffer(body))
	if err != nil {
		var httpErr *HTTPError
		if errors.As(err, &httpErr) {
			return resultType, httpErr
		}

		return resultType, fmt.Errorf("do: %w", err)
	}

	return responseData, nil
}

//nolint:varnamelen // R is commonly used for generic types.
func do[R any](ctx context.Context, fullURL string,
	httpMethod string, headers map[string]string, body io.Reader,
) (R, error) {
	var responseType R

	client := http.Client{}

	req, err := http.NewRequestWithContext(ctx, httpMethod, fullURL, body)
	if err != nil {
		return responseType, fmt.Errorf("http.NewRequestWithContext: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	httpTrace.InjectSpanContextToHeader(ctx, req)

	res, err := client.Do(req)
	if err != nil {
		return responseType, fmt.Errorf("http.Do: %w", err)
	}

	if res == nil {
		return responseType, fmt.Errorf("error: calling %s returned empty response", fullURL)
	}

	responseData, err := io.ReadAll(res.Body)
	if err != nil {
		return responseType, fmt.Errorf("ReadAll: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return responseType, &HTTPError{
			URL:        fullURL,
			Status:     res.Status,
			StatusCode: res.StatusCode,
			Body:       responseData,
		}
	}

	var responseObject R

	err = sonic.Unmarshal(responseData, &responseObject)
	if err != nil {
		return responseType, fmt.Errorf("unmarshal: %w", err)
	}

	return responseObject, nil
}

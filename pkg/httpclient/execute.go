package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/bytedance/sonic"
)

func (requester *Requester[R]) Execute(req *http.Request) (R, error) {
	var responseType R

	res, err := requester.client.Do(req)
	if err != nil {
		return responseType, fmt.Errorf("client.Do: %w", err)
	}

	if res == nil {
		return responseType, fmt.Errorf("error: calling %s returned empty response", req.URL.Path)
	}

	defer res.Body.Close()

	responseData, err := io.ReadAll(res.Body)
	if err != nil {
		return responseType, fmt.Errorf("io.ReadAll: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return responseType, fmt.Errorf("error calling %s:\nstatus:%s\nresponseData: %s",
			req.URL.Path, res.Status, responseData)
	}

	var responseObject R

	err = sonic.Unmarshal(responseData, &responseObject)
	if err != nil {
		return responseType, fmt.Errorf("sonic.Unmarshal: %w", err)
	}

	return responseObject, nil
}

func (requester *Requester[R]) NewRequestWithContext(ctx context.Context, method, url, token string,
	body any) (*http.Request, error) {
	var requestBody *bytes.Buffer

	switch v := body.(type) {
	case string:
		requestBody = bytes.NewBufferString(v)
	case []byte:
		requestBody = bytes.NewBuffer(v)
	default:
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("json.Marshal: %w", err)
		}

		requestBody = bytes.NewBuffer(jsonBody)
	}

	request, err := http.NewRequestWithContext(ctx, method, url, requestBody)
	if err != nil {
		return nil, fmt.Errorf("http.NewRequestWithContext: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	return request, nil
}

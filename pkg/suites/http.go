package suites

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	allure "github.com/ozontech/allure-go/pkg/framework/suite"
)

type HTTPSuite struct {
	allure.Suite

	Server *httptest.Server
}

func (suite *HTTPSuite) AfterAll(_ provider.T) {
	suite.Server.Close()
}

func (suite *HTTPSuite) RegisterServer(handler *http.ServeMux) {
	suite.Server = httptest.NewServer(handler)
}

func (suite *HTTPSuite) RegisterEndpoint(endpoint string, resp any, status int) {
	mux := http.NewServeMux()
	mux.HandleFunc(endpoint, suite.GetHandler(resp, status))

	suite.RegisterServer(mux)
}

func (suite *HTTPSuite) GetHandler(resp any, status int) http.HandlerFunc {
	return http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")

		respBody, _ := json.Marshal(resp)

		writer.WriteHeader(status)
		_, _ = writer.Write(respBody)
	})
}

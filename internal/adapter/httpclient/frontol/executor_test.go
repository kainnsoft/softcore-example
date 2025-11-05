package frontol_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	allure "github.com/ozontech/allure-go/pkg/framework/suite"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/frontol"
	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
)

type Suite struct {
	allure.Suite

	server   *httptest.Server
	executor frontol.Executor
}

func TestFrontol(t *testing.T) {
	allure.RunSuite(t, new(Suite))
}

func (suite *Suite) BeforeAll(_ provider.T) {
	suite.server = httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	suite.executor = frontol.New(config.FrontolClientConfig{
		HTTPConfig: config.Client{
			URL: suite.server.URL,
		},
		SQLServer: "test",
	}, &http.Client{})
}

func (suite *Suite) AfterAll(_ provider.T) {
	suite.server.Close()
}

func (suite *Suite) Test_OK(tp provider.T) {
	tp.Description("test successful change frontol status")

	suite.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	cmd := suite.getCmd(tp)

	err := suite.executor.Execute(context.Background(), cmd)
	tp.Assert().NoError(err)
}

func (suite *Suite) Test_ResponseError(tp provider.T) {
	tp.Description("test handling of server response errors")

	suite.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	})

	cmd := suite.getCmd(tp)

	err := suite.executor.Execute(context.Background(), cmd)
	tp.Assert().Contains(err.Error(), "Bad Request")
}

func (suite *Suite) getCmd(tp provider.T) frontol.Cmd {
	req := new(frontol.Cmd)

	err := gofakeit.Struct(req)
	tp.Assert().NoError(err, "gofakeit.Struct")

	return *req
}

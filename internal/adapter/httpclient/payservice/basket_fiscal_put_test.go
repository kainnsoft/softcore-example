package payservice_test

import (
	"context"
	"net/http"
	"testing"

	allure "github.com/ozontech/allure-go/pkg/framework/suite"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ozontech/allure-go/pkg/framework/provider"
)

type setupBasketFiscalPutV2 struct {
	name    string
	command payservice.BasketPayFiscalPutCommand

	wantErr     bool
	expectedErr error

	beforeRun func(t provider.T)
}

type BasketFiscalPutV2Suite struct {
	suites.HTTPSuite

	ParamSetups []setupBasketFiscalPutV2
}

func TestBasketFiscalPutV2(t *testing.T) {
	t.Parallel()

	allure.RunSuite(t, new(BasketFiscalPutV2Suite))
}

func (suite *BasketFiscalPutV2Suite) BeforeAll(tp provider.T) {
	command := payservice.BasketPayFiscalPutCommand{}
	err := gofakeit.Struct(&command)
	tp.Require().NoError(err)

	suite.ParamSetups = append(suite.ParamSetups, setupBasketFiscalPutV2{
		name:        "bad response and bad http code",
		command:     command,
		wantErr:     true,
		expectedErr: nil,
		beforeRun: func(_ provider.T) {
			badResp := gofakeit.ErrorHTTP()
			status := gofakeit.IntRange(400, 600)

			suite.RegisterEndpoint(payservice.BasketFiscalPutEndpoint, badResp, status)
		},
	})

	err = gofakeit.Struct(&command)
	tp.Require().NoError(err)

	suite.ParamSetups = append(suite.ParamSetups, setupBasketFiscalPutV2{
		name:    "successful response",
		command: command,
		wantErr: false,
		beforeRun: func(tp provider.T) {
			var successfulResp payservice.BasketPayFiscalPutV2Response
			errFake := gofakeit.Struct(&successfulResp)
			tp.Require().NoError(errFake)

			suite.RegisterEndpoint(payservice.BasketFiscalPutEndpoint, successfulResp, http.StatusOK)
		},
	})
}

func (suite *BasketFiscalPutV2Suite) TableTestSetups(test provider.T, setup setupBasketFiscalPutV2) {
	test.Parallel()

	setup.beforeRun(test)

	executor := payservice.NewBasketFiscalPutExecutor(payservice.NewClient(
		&http.Client{},
		"test",
		suite.HTTPSuite.Server.URL,
		"abc",
	))

	res, err := executor.Execute(context.TODO(), setup.command)
	if setup.wantErr {
		test.Require().Error(err)

		if setup.expectedErr != nil {
			test.Require().ErrorIs(err, setup.expectedErr)
		}
	} else {
		test.Require().NoError(err)
		test.Require().NotEmpty(res)
	}
}

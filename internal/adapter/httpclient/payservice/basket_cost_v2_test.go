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

type setupBasketCostV2 struct {
	name    string
	command payservice.BasketCostCommand

	wantErr     bool
	expectedErr error

	beforeRun func(t provider.T)
}

type BasketCostV2Suite struct {
	suites.HTTPSuite

	ParamSetups []setupBasketCostV2
}

func TestBasketCostV2(t *testing.T) {
	t.Parallel()

	allure.RunSuite(t, new(BasketCostV2Suite))
}

func (suite *BasketCostV2Suite) BeforeAll(tp provider.T) {
	command := payservice.BasketCostCommand{}
	err := gofakeit.Struct(&command)
	tp.Require().NoError(err)

	suite.ParamSetups = append(suite.ParamSetups, setupBasketCostV2{
		name:        "bad response and bad http code",
		command:     command,
		wantErr:     true,
		expectedErr: nil,
		beforeRun: func(_ provider.T) {
			badResp := gofakeit.ErrorHTTP()
			status := gofakeit.IntRange(400, 600)

			suite.RegisterEndpoint(payservice.BasketCostV2Endpoint, badResp, status)
		},
	})

	err = gofakeit.Struct(&command)
	tp.Require().NoError(err)

	suite.ParamSetups = append(suite.ParamSetups, setupBasketCostV2{
		name:    "successful response",
		command: command,
		wantErr: false,
		beforeRun: func(tp provider.T) {
			var successfulResp payservice.BasketCostResponse
			errFake := gofakeit.Struct(&successfulResp)
			tp.Require().NoError(errFake)

			suite.RegisterEndpoint(payservice.BasketCostV2Endpoint, successfulResp, http.StatusOK)
		},
	})
}

func (suite *BasketCostV2Suite) TableTestSetups(test provider.T, setup setupBasketCostV2) {
	test.Parallel()

	setup.beforeRun(test)

	executor := payservice.NewBasketCostExecutor(payservice.NewClient(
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

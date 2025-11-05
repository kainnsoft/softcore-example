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

type setupBasketPriceV2 struct {
	name    string
	command payservice.BasketPriceCommand

	wantErr     bool
	expectedErr error

	beforeRun func(t provider.T)
}

type BasketPriceSuite struct {
	suites.HTTPSuite

	ParamSetups []setupBasketPriceV2
}

func TestBasketPrice(t *testing.T) {
	t.Parallel()

	allure.RunSuite(t, new(BasketPriceSuite))
}

func (suite *BasketPriceSuite) BeforeAll(tp provider.T) {
	command := payservice.BasketPriceCommand{}
	err := gofakeit.Struct(&command)
	tp.Require().NoError(err)

	suite.ParamSetups = append(suite.ParamSetups, setupBasketPriceV2{
		name:        "bad resp and bad http code",
		command:     command,
		wantErr:     true,
		expectedErr: nil,
		beforeRun: func(_ provider.T) {
			badResp := gofakeit.ErrorHTTP()
			status := gofakeit.IntRange(400, 600)

			suite.RegisterEndpoint(payservice.BasketPriceEndpoint, badResp, status)
		},
	})

	err = gofakeit.Struct(&command)
	tp.Require().NoError(err)

	suite.ParamSetups = append(suite.ParamSetups, setupBasketPriceV2{
		name:    "ok response",
		command: command,
		wantErr: false,
		beforeRun: func(tp provider.T) {
			var successfulResp payservice.BasketPriceResponse
			errFake := gofakeit.Struct(&successfulResp)
			tp.Require().NoError(errFake)

			suite.RegisterEndpoint(payservice.BasketPriceEndpoint, successfulResp, http.StatusOK)
		},
	})
}

func (suite *BasketPriceSuite) TableTestSetups(test provider.T, setup setupBasketPriceV2) {
	test.Parallel()

	setup.beforeRun(test)

	executor := payservice.NewBasketPriceExecutor(payservice.NewClient(
		&http.Client{},
		"test",
		suite.HTTPSuite.Server.URL,
		"abc",
	))

	_, err := executor.Execute(context.TODO(), setup.command)
	if setup.wantErr {
		test.Require().Error(err)

		if setup.expectedErr != nil {
			test.Require().ErrorIs(err, setup.expectedErr)
		}
	} else {
		test.Require().NoError(err)
	}
}

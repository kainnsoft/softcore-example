package orderedit_test

import (
	"context"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"
)

type OrderEditCheckSuite struct {
	suite.Suite
	executor orderedit.CheckExecutor
	mssql    suites.MsSQLContainersSuite
}

func TestOrderEditCheck(t *testing.T) {
	t.Parallel()

	suite.RunSuite(t, new(OrderEditCheckSuite))
}

func (s *OrderEditCheckSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp, schema, spOrderEditCheck)
}

func (s *OrderEditCheckSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *OrderEditCheckSuite) BeforeEach(_ provider.T) {
	client := s.mssql.GetClient()
	s.executor = orderedit.NewOrderEditCheckExecutor(client)
}

func (s *OrderEditCheckSuite) Test_OK(tp provider.T) {
	req := orderedit.CheckDataRequest{
		OrderID: gofakeit.Int32(),
	}

	res, err := s.executor.Execute(context.TODO(), req)

	tp.Require().NoError(err)
	tp.Require().Equal("", res.Message.String)
	tp.Require().Equal(int64(180), res.ShopTimeOffset.Int64)
}

func (s *OrderEditCheckSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()
	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

const (
	schema = `
IF NOT EXISTS (SELECT 1 FROM sys.schemas WHERE name = 'Orders')
    EXEC('CREATE SCHEMA Orders')
`

	spOrderEditCheck = `
CREATE OR ALTER PROCEDURE [Orders].[OrderEdit@Check]
    @OrderId INT,
    @NewDateSupply DATETIME OUTPUT,
    @NewDateSupplyUntil DATETIME OUTPUT,
    @ShopNo INT OUTPUT,
    @Latitude FLOAT OUTPUT,
    @Longitude FLOAT OUTPUT,
    @Number NVARCHAR(255) OUTPUT,
    @ShopTimeOffset INT OUTPUT,
    @GetType INT OUTPUT,
    @Message NVARCHAR(255) OUTPUT
AS
BEGIN
    SET @NewDateSupply = GETDATE();
    SET @NewDateSupplyUntil = DATEADD(HOUR, 2, GETDATE());
    SET @ShopNo = 1001;
    SET @Latitude = 55.75;
    SET @Longitude = 37.61;
    SET @Number = 'A1';
    SET @ShopTimeOffset = 180;
    SET @GetType = 1;
    SET @Message = '';
END
`
)

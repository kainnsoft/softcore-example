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

type OrderEditCancelSuite struct {
	suite.Suite
	executor orderedit.CancelExecutor
	mssql    suites.MsSQLContainersSuite
}

func TestOrderEditCancel(t *testing.T) {
	t.Parallel()

	suite.RunSuite(t, new(OrderEditCancelSuite))
}

func (s *OrderEditCancelSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp, schema, spOrderEditCancel)
}

func (s *OrderEditCancelSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *OrderEditCancelSuite) BeforeEach(_ provider.T) {
	client := s.mssql.GetClient()
	s.executor = orderedit.NewOrderEditCancelExecutor(client)
}

func (s *OrderEditCancelSuite) Test_OK(tp provider.T) {
	req := orderedit.CancelDataRequest{
		OrderID: gofakeit.Int32(),
		Job:     false,
	}

	res, err := s.executor.Execute(context.TODO(), req)

	tp.Require().NoError(err)
	tp.Require().NotEmpty(res.Message.String)
	tp.Require().Equal("Cancel OK", res.Message.String)
	tp.Require().NotZero(res.DateDeadLineEdit.String)
	tp.Require().NotZero(res.NewDateSupply.String)
	tp.Require().NotZero(res.NewDateSupplyUntil.String)
}

func (s *OrderEditCancelSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()
	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

const (
	spOrderEditCancel = `
CREATE OR ALTER PROCEDURE [Orders].[OrderEdit@Cancel]
    @OrderId INT,
    @Job NVARCHAR(255),
    @Message NVARCHAR(255) OUTPUT,
    @DateDeadLineEdit DATETIME OUTPUT,
    @NewDateSupply DATETIME OUTPUT,
    @NewDateSupplyUntil DATETIME OUTPUT
AS
BEGIN
    SET @Message = 'Cancel OK';
    SET @DateDeadLineEdit = GETDATE();
    SET @NewDateSupply = DATEADD(HOUR, 1, GETDATE());
    SET @NewDateSupplyUntil = DATEADD(HOUR, 2, GETDATE());
END
`
)

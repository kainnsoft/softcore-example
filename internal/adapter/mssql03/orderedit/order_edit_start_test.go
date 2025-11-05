package orderedit_test

import (
	"context"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"
)

type OrderEditStartSuite struct {
	suite.Suite
	executor orderedit.StartExecutor
	mssql    suites.MsSQLContainersSuite
}

func TestOrderEditStart(t *testing.T) {
	t.Parallel()
	suite.RunSuite(t, new(OrderEditStartSuite))
}

func (s *OrderEditStartSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp, schema, spOrderEditStart)
}

func (s *OrderEditStartSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *OrderEditStartSuite) BeforeEach(_ provider.T) {
	client := s.mssql.GetClient()
	s.executor = orderedit.NewOrderEditStartExecutor(client)
}

func (s *OrderEditStartSuite) Test_OK(tp provider.T) {
	now := time.Now()

	req := orderedit.StartDataRequest{
		OrderID:            gofakeit.Int32(),
		NewDateSupply:      now,
		NewDateSupplyUntil: now.Add(2 * time.Hour),
	}

	res, err := s.executor.Execute(context.TODO(), req)

	tp.Require().NoError(err)
	tp.Require().Equal("", res.Message)
}

func (s *OrderEditStartSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()
	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

const spOrderEditStart = `
CREATE OR ALTER PROCEDURE [Orders].[OrderEdit@Start]
  @OrderId INT,
  @NewDateSupply DATETIME,
  @NewDateSupplyUntil DATETIME,
  @Message NVARCHAR(255) OUTPUT,
  @DateDeadLineEdit DATETIME OUTPUT
AS
BEGIN
  SET @Message = ''
  SET @DateDeadLineEdit = DATEADD(HOUR, 1, GETDATE())
END
`

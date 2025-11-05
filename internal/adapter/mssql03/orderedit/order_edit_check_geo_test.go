//go:debug x509negativeserial=1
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

type OrderEditCheckGeoSuite struct {
	suite.Suite
	executor orderedit.CheckGeoExecutor
	mssql    suites.MsSQLContainersSuite
}

func TestOrderEditCheckGeo(t *testing.T) {
	t.Parallel()
	suite.RunSuite(t, new(OrderEditCheckGeoSuite))
}

func (s *OrderEditCheckGeoSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp, schema, tvpGeoGetType, spOrderEditCheckGeo)
}

func (s *OrderEditCheckGeoSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *OrderEditCheckGeoSuite) BeforeEach(_ provider.T) {
	client := s.mssql.GetClient()
	s.executor = orderedit.NewOrderEditCheckGeoExecutor(client)
}

func (s *OrderEditCheckGeoSuite) Test_OK(tp provider.T) {
	now := time.Now()

	geoGetType := []orderedit.GeoGetTypeRequest{{ID: int64(67)}}

	req := orderedit.CheckGeoDataRequest{
		OrderID:            gofakeit.Int32(),
		GeoGetType:         geoGetType,
		DeliveryHoursUntil: now.Add(2 * time.Hour),
		DayOrderUntill:     now,
		NewDateSupply:      now,
		NewDateSupplyUntil: now.Add(1 * time.Hour),
	}

	err := s.executor.Execute(context.TODO(), req)

	tp.Require().NoError(err)
}

func (s *OrderEditCheckGeoSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()
	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

const (
	tvpGeoGetType = `create type [Orders].[GetType] as table
(
    id int not null
)
`

	spOrderEditCheckGeo = `
CREATE OR ALTER PROCEDURE [Orders].[OrderEdit@CheckGeo]
    @OrderId INT,
    @GeoGetType [Orders].[GetType] READONLY,
    @DeliveryHoursUntil time,
    @DayOrderUntill time,
    @NewDateSupplyUntil DATETIME,
    @Message NVARCHAR(255) OUTPUT
AS
BEGIN
    SET @Message = ''
END
`
)

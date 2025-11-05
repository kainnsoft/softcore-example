package ordercollected_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"github.com/stretchr/testify/mock"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	mocks "gitlab-vv.devlib/auto/uz/softcore/mocks/adapter/executor"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"
)

type DataGetSuite struct {
	suite.Suite
	executor             ordercollected.GetExecutor
	mssql                suites.MsSQLContainersSuite
	queryContextExecutor *mocks.QueryContextExecutor
}

func TestDataGet(t *testing.T) {
	t.Parallel()
	suite.RunSuite(t, new(DataGetSuite))
}

func (s *DataGetSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp, schema, spOrderCollectedData)
}

func (s *DataGetSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *DataGetSuite) BeforeEach(test provider.T) {
	s.queryContextExecutor = mocks.NewQueryContextExecutor(test)
	s.executor = ordercollected.New(s.queryContextExecutor)
}

func (s *DataGetSuite) Test_OK(tp provider.T) {
	req := ordercollected.Request{
		OrderID: gofakeit.Int32(),
	}

	s.queryContextExecutor.Mock.On("Execute", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			argVal := args.Get(2)
			output, ok := argVal.(*ordercollected.Output)
			if !ok {
				tp.Fatal("args.Get(2) is not *ordercollected.Output")
			}

			argVal = args.Get(3)
			response, ok := argVal.(*ordercollected.ResponseLines)
			if !ok {
				tp.Fatal("args.Get(3) is not *ordercollected.ResponseLines")
			}

			output.Number = sql.NullString{String: "A1", Valid: true}
			*response = append(*response, ordercollected.ResponseLine{})
			*response = append(*response, ordercollected.ResponseLine{})
		}).
		Return(nil)

	res, err := s.executor.Execute(context.TODO(), req)

	tp.Require().NoError(err)
	tp.Require().Equal("A1", res.DataGetOutput.Number.String)
	tp.Require().Equal(int64(2), int64(len(res.DataGetResponseLines)))
}

func (s *DataGetSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()
	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

const (
	spOrderCollectedData = `
CREATE OR ALTER PROCEDURE [Orders].[OrderCollectedData@Get]
    @OrderId INT,
    @Number NVARCHAR(255) OUTPUT,
    @OrderType INT OUTPUT,
    @VerResult INT OUTPUT,
    @ShopNumber INT OUTPUT,
    @PartnerId NVARCHAR(255) OUTPUT,
    @INN NVARCHAR(255) OUTPUT,
    @NeedPay BIT OUTPUT,
    @NeedFiscal BIT OUTPUT,
    @ShopnoPartner INT OUTPUT,
    @PhoneCard NVARCHAR(255) OUTPUT,
    @Email NVARCHAR(255) OUTPUT,
    @ClientCardId INT OUTPUT,
    @OrderSum FLOAT OUTPUT,
    @FrontStatus INT OUTPUT,
    @PickerId INT OUTPUT,
    @DeviceId NVARCHAR(255) OUTPUT,
    @AppVersion NVARCHAR(255) OUTPUT,
    @Pays NVARCHAR(255) OUTPUT
AS
BEGIN
    SET @Number = 'A1';
    SET @OrderType = 1;
    SET @VerResult = 1;
    SET @ShopNumber = 101;
    SET @PartnerId = 'PID123';
    SET @INN = '1234567890';
    SET @NeedPay = 1;
    SET @NeedFiscal = 1;
    SET @ShopnoPartner = 501;
    SET @PhoneCard = '89991234567';
    SET @Email = 'test@example.com';
    SET @ClientCardId = 999;
    SET @OrderSum = 1234.56;
    SET @FrontStatus = 3;
    SET @PickerId = 123;
    SET @DeviceId = 'DEVICE123';
    SET @AppVersion = '1.0.0';
    SET @Pays = 'CARD';

    SELECT 1 AS LineId, 1001 AS ProductId, 1234567890123 AS Barcode, 1 AS GreenPrice,
           2.5 AS Quantity, 100.00 AS Price, 10 AS CommonDiscount, 90.00 AS CustomerPrice,
           'DATAMATRIX' AS MarkingDataMatrix, 1 AS Warehouse, 2 AS PriceType, 10.00 AS ProductDiscount,
           0 AS ResultCode, 101 AS KontrId, 1 AS ContractType, 123 AS PrivId
    UNION ALL
    SELECT 2, 1002, 1234567890124, 0, 1.0, 200.00, 5, 195.00, NULL, 2, 1, 5.00, 0, 102, 2, 124;
END
`
)

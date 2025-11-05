package ordercollected_test

import (
	"context"
	"testing"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"
)

type OrderCollectedPositionsSuite struct {
	suite.Suite

	executor ordercollected.PositionsExecutor

	mssql suites.MsSQLContainersSuite
}

func TestOrderCollectedPositions(t *testing.T) {
	t.Parallel()

	suite.RunSuite(t, new(OrderCollectedPositionsSuite))
}

func (s *OrderCollectedPositionsSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp,
		schema,
		tvpOrderLinesBascket, tvpTypeTDiff, tvpTypeTtov, tvpOrderLinesM, tvpTPackages, sqlOrderCollected)
}

func (s *OrderCollectedPositionsSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *OrderCollectedPositionsSuite) BeforeEach(_ provider.T) {
	client := s.mssql.GetClient()

	executor := ordercollected.NewPositionsExecutor(client)
	s.executor = executor
}

func (s *OrderCollectedPositionsSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()

	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

func (s *OrderCollectedPositionsSuite) Test_OK(tp provider.T) {
	res, err := s.executor.Execute(context.TODO(), ordercollected.PositionsRequest{
		ResultVer:             1,
		OrderId:               12345,
		NeedToPay:             1,
		PickerId:              5678,
		DeviceId:              "DeviceId",
		AppVersion:            "AppVersion",
		IdAssemblysheetHeader: 555,
		RepeatPay:             0,
		PartnerAssembly:       0,
		ExtSettings:           0,
		OrderLines: []ordercollected.OrderLineM{{
			Id_Tov:  77,
			Barcode: "Barcode", Quantity: 1,
			Greenprice: 0, Warehouse: 0, Id_Kontr: nil, Date_manufacture: nil,
		}},
		TovDm:         []ordercollected.TovDM{},
		LinesDiff:     []ordercollected.LinesDiff{},
		Packages:      []ordercollected.Package{},
		ResultBascket: []ordercollected.ResultBascket{},
	})

	tp.Require().NoError(err)
	tp.Require().NotNil(res)
}

const sqlOrderCollected = `CREATE OR ALTER PROCEDURE [Orders].[OrderCollected@Get?Positions]
@ResultVer					INT					= 1,		/*Результат верификации*/
@OrderId						INT					= null,		/* идентификатор заказа */
@NeedToPay					INT					= 0,		/* признак, готов ли заказ для дальнейшего движения (0) */
@PickerId						INT					= 0,		/* идентификатор сборщика */
@DeviceId						VARCHAR(100)		= '',		/*идентификатор устройства */
@AppVersion					VARCHAR(100)		= '',		/* версия приложения на устройстве */
@IdAssemblysheetHeader		INT					= 0,		/*Код сборочного листа*/
@RepeatPay					BIT					= 0,		/*Повторная оплата*/
@PartnerAssembly				BIT					= 0,		/*для сбермаркета=1*/
@ExtSettings					BIT					= 1,		--Применять ли настройки маркетплейсов к внешнему заказу (по умолчанию 1 -да)
@OrderLines					[dbo].[Torder_Lines_m]	READONLY,
@TovDm						[dbo].[Ttov_dm_ext]		READONLY,
@LinesDiff					[dbo].[Tlines_diff]		READONLY,
@Packages						[dbo].[TPackages]		READONLY,
@ResultBascket				[Orders].[TOrderLinesBascket] READONLY,
@OrderType					INT					= 0		OUTPUT,
@PartnerId					INT					= null	OUTPUT,
@Balance0						DECIMAL(15,2)		= NULL	OUTPUT,
@PhoneCard					VARCHAR(10)			= NULL	OUTPUT,
@Email						VARCHAR(100)		= NULL	OUTPUT,
@ClientCardId					INT					= NULL	OUTPUT,
@PayResult					INT					= 0		OUTPUT,-- Результат платежа
@PayMsg						VARCHAR(max)		= ''	OUTPUT, --Сообщение о результате платежа
@VerResult					INT					= 1		OUTPUT, -- Результат верификации
@FrontStatus					INT					= 0		OUTPUT, --Фронтольный статус
@PayWay						TINYINT				= NULL	OUTPUT, --Способ оплаты
@Pays							NVARCHAR(max)		= ''	OUTPUT, --Неденежные суммы
@OrderSum                     DECIMAL(12,2)       = 0     OUTPUT  -- Сумма заказанных позиций
	AS
	BEGIN
		SET NOCOUNT ON;
		
	SELECT 
			@OrderType, 
			1, 
			@Balance0, 
			@PhoneCard,
			@Email,
			@ClientCardId,
			@PayResult,
			@PayMsg,
			@VerResult,
			@FrontStatus,
			@PayWay,
			@Pays,
			@OrderSum
	END
`

const tvpOrderLinesM = `CREATE TYPE [dbo].[Torder_Lines_m] AS TABLE
(
[Id_Tov] [int] NOT NULL,
[Barcode] [nvarchar] (50) COLLATE Cyrillic_General_CI_AS NULL,
[Quantity] [decimal] (10, 3) NOT NULL,
[Greenprice] [tinyint] NULL,
[Warehouse] [int] NULL,
[Id_Kontr] [INT] NULL,
[date_manufacture] [DATETIME] NULL
)`

const tvpTPackages = `CREATE TYPE [dbo].[TPackages] AS TABLE
(
[id_package] [varchar] (50) COLLATE Cyrillic_General_CI_AS NOT NULL,
[id_group_cell] [int] NULL
)
`

const tvpOrderLinesBascket = `CREATE TYPE [Orders].[TOrderLinesBascket] AS TABLE
(
[Id_Tov] [int] NOT NULL,
[Barcode] [nvarchar] (50) COLLATE Cyrillic_General_CI_AS NULL,
[Id_Kontr] [INT] NULL,
[Date_Manufacture] [DATETIME] NULL,
[Quantity] [decimal] (10, 3) NOT NULL,
[Green_price] [tinyint] NULL,
[Warehouse] [int] NULL,
[Price] [DECIMAL](10, 2) NULL,
[Calculated_Price] [DECIMAL](10, 2) NULL,
[Discount_Ch] [DECIMAL](15, 2) NULL,
[Price_Type] [INT] NULL,
[Result_Code] [INT] NULL,
[Dsc_Value] [DECIMAL](15, 2) NULL,
[id_line] [bigint] NOT NULL,
[Id_Partner] [INT] NULL,
[marking_data_matrix] [NVARCHAR](max) COLLATE Cyrillic_General_CI_AS NULL
)
`

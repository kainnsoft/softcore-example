//go:debug x509negativeserial=1
package ordercollected_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"
)

type OrderCollectedDataSuite struct {
	suite.Suite

	executor ordercollected.DataExecutor

	mssql suites.MsSQLContainersSuite
}

func TestOrderCollectedData(t *testing.T) {
	t.Parallel()

	suite.RunSuite(t, new(OrderCollectedDataSuite))
}

func (s *OrderCollectedDataSuite) BeforeAll(tp provider.T) {
	s.mssql.BeforeAll(tp)
	s.migrate(tp, schema, tvpTypeLines, tvpTypeTtov, tvpTypeTDiff)
}

func (s *OrderCollectedDataSuite) AfterAll(tp provider.T) {
	s.mssql.AfterAll(tp)
}

func (s *OrderCollectedDataSuite) BeforeEach(_ provider.T) {
	client := s.mssql.GetClient()

	executor := ordercollected.NewDataExecutor(client)
	s.executor = executor
}

func (s *OrderCollectedDataSuite) Test_OK(tp provider.T) {
	productID := gofakeit.Int32()
	barcode := gofakeit.UUID()
	s.newcollectedSPWithResult(tp, productID, barcode)

	res, err := s.executor.Execute(context.TODO(), ordercollected.DataRequest{
		OrderId:               0,
		NeedToPay:             0,
		ShopNo:                0,
		PickerId:              0,
		DeviceId:              "",
		AppVersion:            "",
		IdAssemblysheetHeader: 0,
		OrderLines: []ordercollected.OrderLine{{
			TovId:           0,
			Barcode:         barcode,
			Quantity:        0,
			Greenprice:      0,
			Warehouse:       0,
			KontrId:         0,
			DateManufacture: sql.NullString{},
			PartnerPrice:    0,
		}},
		TovDm:     []ordercollected.TovDM{},
		LinesDiff: []ordercollected.LinesDiff{},
	})

	tp.Require().NoError(err)
	tp.Require().NotNil(res)
	tp.Require().Len(res.PriceData, 1)
	tp.Require().Equal(productID, res.PriceData[0].TovID.Int32)
}

// newcollectedSPWithResult creates new SP with given result as output.
func (s *OrderCollectedDataSuite) newcollectedSPWithResult(tp provider.T, tovID int32, barcore string) {
	sql := fmt.Sprintf(spTemplate, tovID, barcore, 0, 0, 0, 0, 0, 0, 0, 0)
	s.migrate(tp, sql)
}

func (s *OrderCollectedDataSuite) migrate(tp provider.T, queries ...string) {
	client := s.mssql.GetClient()

	for _, query := range queries {
		_, err := client.DB.Exec(query)
		tp.Require().NoError(err, "no error executing migration script")
	}
}

const (
	schema    = `CREATE SCHEMA Orders;`
	schemadbo = `CREATE SCHEMA dbo;`

	tvpTypeLines = `
	CREATE TYPE [Orders].[Torder_Lines_m_V3] AS TABLE
	(
		[TovId]             [INT] NOT NULL,                                     -- Идентификатор товара
		[Barcode]           [NVARCHAR](50) COLLATE Cyrillic_General_CI_AS NULL, -- Штрихкод
		[Quantity]          [DECIMAL](10,3) NOT NULL,                           -- Количество товара
		[Greenprice]        [TINYINT] NULL,                                     -- Признак ЗЦ
		[Warehouse]         [INT] NULL,                                         -- Торговая точка
		[KontrId]           [INT] NULL,                                         -- Идентификатор производителя
		[DateManufacture]   [DATETIME] NULL,                                    -- Дата изготовления
		[PartnerPrice]      [DECIMAL](10,3) NULL                                -- Цена партнера
	)
`
	tvpTypeTtov = `CREATE TYPE [dbo].[Ttov_dm_ext] AS TABLE
	(
	[id_tov] [int] NOT NULL,
	[barcode] [nvarchar] (50) COLLATE Cyrillic_General_CI_AS NULL,
	[greenprice] [tinyint] NULL,
	[markingDataMatrix] [nvarchar] (max) COLLATE Cyrillic_General_CI_AS NULL
	);
`

	tvpTypeTDiff = `CREATE TYPE [dbo].[Tlines_diff] AS TABLE
	(
	[id_tov] [int] NOT NULL,
	[quantity] [decimal] (10, 3) NOT NULL,
	[collected] [decimal] (10, 3) NULL,
	[reason] [int] NULL
	);
	`

	spTemplate = `
	CREATE  OR ALTER PROCEDURE [Orders].[OrderCollected@Get?Data^V3]
    @OrderId               INT                = NULL,           -- идентификатор заказа 
    @NeedToPay             INT                = 0,              -- признак, готов ли заказ (1) или  получить расчет (0)
    @ShopNo                INT                = 0,              -- идентификатор магазина 
    @PickerId              INT                = 0,              -- идентификатор сборщика 
    @DeviceId              VARCHAR(100)       = '',             -- идентификатор устройства 
    @AppVersion            VARCHAR(100)       = '',             -- версия приложения на устройстве 
    @IdAssemblysheetHeader INT                = 0,              -- код сборочного листа 
    @OrderLines            [Orders].[Torder_Lines_m_V3] READONLY,    -- строки заказа 
    @TovDm                 [dbo].Ttov_dm_ext    READONLY,       -- честный знак
    @LinesDiff             [dbo].Tlines_diff    READONLY,       -- расхождения по строкам
    @Number                CHAR(7)            = NULL OUTPUT,    -- номер карты 
    @INN                   VARCHAR(12)        = NULL OUTPUT,    -- ИНН 
    @VerResult             INT                = NULL OUTPUT,    -- результат проверки данных 
    @ShopnoPartner         INT                = NULL OUTPUT     -- идентификатор магазина партнера 
	AS
	BEGIN
		SET NOCOUNT ON;
		
	SELECT 
	        %d                AS [TovId],    -- ид товара
            '%s'              AS [Barcode],   -- штрихкод
			%d               AS [Quantity],    -- количество
			%d  AS [GreenPrice],  -- целеный ценник
			%d                  AS [Price],       -- цена 
			%d             AS [PriceType],   -- тип скидки
			%d            AS [DiscountCh],  -- скидка
			%d              AS [DscValue],    -- стоимость скидки
			%d             AS [BasePrice],   -- базовая цена
			%d           AS [PartnerPrice] -- цена партнера
	END;
`
)

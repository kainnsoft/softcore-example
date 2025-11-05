package usecase

import (
	"context"
	"fmt"
	"strconv"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/frontol"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/unleash"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/uznull"
)

type assemblyPrepareExecutor interface {
	Execute(ctx context.Context, cmd domain.AssemblyPrepareCommand) (domain.AssemblyPrepareResult, error)
}

type assemblyPrepare struct {
	orderCollectedData        ordercollected.DataExecutor
	orderCollectedPositions   ordercollected.PositionsExecutor
	orderCollectedPositionsV2 ordercollected.PositionsV2Executor

	httpClients *httpclient.Clients
	unleashCli  *unleash.Client
}

func (assp assemblyPrepare) Execute(ctx context.Context,
	command domain.AssemblyPrepareCommand,
) (domain.AssemblyPrepareResult, error) {
	orderCollectedData, err := assp.executeOrderCollected(ctx, command)
	if err != nil {
		return domain.AssemblyPrepareResult{}, err
	}

	traceID, _ := TraceAndSpanFromContext(ctx)

	request := assp.toBasketPrice(strconv.Itoa(int(command.GeneralData.ShopNumber)), orderCollectedData)

	response, errPayservice := assp.httpClients.Onpay.BasketPrice.Execute(ctx,
		payservice.BasketPriceCommand{
			BasketPriceV1Request: request,
			TraceID:              traceID,
		})
	if errPayservice != nil {
		return domain.AssemblyPrepareResult{}, fmt.Errorf("assp.httpClients.Onpay.BasketPrice.Execute: %w", errPayservice)
	}

	positionsRequest, err := assp.toPositionsData(command, orderCollectedData, response)
	if err != nil {
		return domain.AssemblyPrepareResult{}, fmt.Errorf("preparing positionsData: %w", err)
	}

	if assp.unleashCli.IsEnabled(unleash.UpdateUz1302Temp) {
		return assp.callV2(ctx, positionsRequest)
	}

	_, errPositions := assp.orderCollectedPositions.Execute(ctx, positionsRequest)
	if errPositions != nil {
		return domain.AssemblyPrepareResult{}, fmt.Errorf("orderCollectedPositions.Execute: %w", errPositions)
	}

	return domain.AssemblyPrepareResult{}, nil
}

func (assp assemblyPrepare) callV2(
	ctx context.Context,
	req ordercollected.PositionsRequest) (domain.AssemblyPrepareResult, error) {
	res, errPositions := assp.orderCollectedPositionsV2.Execute(ctx, req)
	if errPositions != nil {
		return domain.AssemblyPrepareResult{}, fmt.Errorf("assp.orderCollectedPositionsV2.Execute: %w", errPositions)
	}

	if assp.isCallFrontol(req, res) {
		if err := assp.httpClients.Frontol.Execute(ctx, frontol.Cmd{
			Params: assp.toFrontolParams(req, res),
		}); err != nil {
			return domain.AssemblyPrepareResult{}, fmt.Errorf("assp.httpClients.Frontol.Execute: %w", err)
		}
	}

	return domain.AssemblyPrepareResult{}, nil
}

func (assp assemblyPrepare) isCallFrontol(req ordercollected.PositionsRequest,
	res ordercollected.PositionsV2Result) bool {
	if res.VerResult == 1 && req.NeedToPay == 1 && (req.RepeatPay != 1 || res.OrderType == 14) {
		return true
	}

	return false
}

func (assp assemblyPrepare) toFrontolParams(req ordercollected.PositionsRequest,
	res ordercollected.PositionsV2Result) frontol.Params {
	return frontol.Params{
		Status:     null.IntFrom(int64(res.FrontStatus)),
		IDOrder:    null.IntFrom(int64(req.OrderId)),
		CashID:     null.NewInt(res.CashID.Int64, res.CashID.Valid),
		PickUp:     uznull.IntFromBool(res.PickUp),
		PickerID:   null.IntFrom(int64(req.PickerId)),
		DeviceID:   null.StringFrom(req.DeviceId),
		AppVersion: null.StringFrom(req.AppVersion),
	}
}

func (assp assemblyPrepare) executeOrderCollected(ctx context.Context, command domain.AssemblyPrepareCommand,
) (ordercollected.DataResult, error) {
	data, errConvert := assp.toSQLData(command)
	if errConvert != nil {
		return ordercollected.DataResult{}, fmt.Errorf("preparing collected request: %w", errConvert)
	}

	orderCollectedData, err := assp.orderCollectedData.Execute(ctx, data)
	if err != nil {
		return ordercollected.DataResult{}, fmt.Errorf("orderCollectedData.Execute: %w", err)
	}

	return orderCollectedData, nil
}

func (assp assemblyPrepare) toSQLData(cmd domain.AssemblyPrepareCommand) (ordercollected.DataRequest, error) {
	suborderID, err := stringToInt32(cmd.GeneralData.SuborderID)
	if err != nil {
		return ordercollected.DataRequest{}, fmt.Errorf("parsing suborder_id: %w", err)
	}

	pickerID, err := stringToInt32(cmd.GeneralData.PickerID)
	if err != nil {
		return ordercollected.DataRequest{}, fmt.Errorf("parsing picker_id: %w", err)
	}

	sheetID, err := stringToInt32(cmd.GeneralData.SheetID)
	if err != nil {
		return ordercollected.DataRequest{}, fmt.Errorf("parsing sheet_id: %w", err)
	}

	res := ordercollected.DataRequest{
		OrderId:               suborderID,
		NeedToPay:             boolToSmallInt(cmd.GeneralData.IsNeedToPay),
		ShopNo:                cmd.GeneralData.ShopNumber,
		PickerId:              pickerID,
		DeviceId:              cmd.GeneralData.DeviceID,
		AppVersion:            cmd.GeneralData.AppVersion,
		IdAssemblysheetHeader: sheetID,
		OrderLines:            []ordercollected.OrderLine{},
		TovDm:                 []ordercollected.TovDM{},
		LinesDiff:             []ordercollected.LinesDiff{},
	}

	ols, err := assp.toOrderLines(cmd.OrderLines)
	if err != nil {
		return ordercollected.DataRequest{}, fmt.Errorf("preparing order lines: %w", err)
	}

	tovDMs, err := assp.toTovDM(cmd.HonestTrademark)
	if err != nil {
		return ordercollected.DataRequest{}, fmt.Errorf("preparing tov dm: %w", err)
	}

	linesDiff, err := assp.toLinesDiff(cmd.CollectedLinesDiff)
	if err != nil {
		return ordercollected.DataRequest{}, fmt.Errorf("preparing linesDiff: %w", err)
	}

	res.OrderLines = ols
	res.TovDm = tovDMs
	res.LinesDiff = linesDiff

	return res, nil
}

func (assp assemblyPrepare) toOrderLines(orderLines []domain.OrderLine) ([]ordercollected.OrderLine, error) {
	lines := make([]ordercollected.OrderLine, 0, len(orderLines))

	for _, ol := range orderLines {
		manufacturerID, err := stringToInt32(ol.ManufacturerID)
		if err != nil {
			return nil, fmt.Errorf("manufacturerID: %w", err)
		}

		productID, err := stringToInt32(ol.ProductID)
		if err != nil {
			return nil, fmt.Errorf("orderline product_id: %w", err)
		}

		lines = append(lines, ordercollected.OrderLine{
			TovId:        productID,
			Barcode:      ol.Barcode,
			Quantity:     float32(ol.Quantity),
			Greenprice:   boolToSmallInt(ol.IsGreenPrice),
			Warehouse:    ol.Warehouse,
			KontrId:      manufacturerID,
			PartnerPrice: float32(ol.PartnerPrice),
		})
	}

	return lines, nil
}

func (assp assemblyPrepare) toOrderLinesM(orderLines []domain.OrderLine) ([]ordercollected.OrderLineM, error) {
	lines := make([]ordercollected.OrderLineM, 0, len(orderLines))

	for _, ol := range orderLines {
		manufacturerID, err := stringToInt32(ol.ManufacturerID)
		if err != nil {
			return nil, fmt.Errorf("manufacturerID: %w", err)
		}

		productID, err := stringToInt32(ol.ProductID)
		if err != nil {
			return nil, fmt.Errorf("productID: %w", err)
		}

		lines = append(lines, ordercollected.OrderLineM{
			Id_Tov:     productID,
			Barcode:    ol.Barcode,
			Quantity:   float32(ol.Quantity),
			Greenprice: boolToSmallInt(ol.IsGreenPrice),
			Warehouse:  ol.Warehouse,
			Id_Kontr:   &manufacturerID,
		})
	}

	return lines, nil
}

func (assp assemblyPrepare) toTovDM(trademarks []domain.HonestTrademark) ([]ordercollected.TovDM, error) {
	res := make([]ordercollected.TovDM, 0, len(trademarks))

	for _, trademarkInfo := range trademarks {
		productID, err := stringToInt32(trademarkInfo.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product_id: %w", err)
		}

		res = append(res, ordercollected.TovDM{
			IdTov:             productID,
			Barcode:           trademarkInfo.Barcode,
			Greenprice:        boolToSmallInt(trademarkInfo.IsGreenPrice),
			MarkingDataMatrix: trademarkInfo.MarkingDataMatrix,
		})
	}

	return res, nil
}

func (assp assemblyPrepare) toLinesDiff(linesDiffs []domain.CollectedLinesDiff) ([]ordercollected.LinesDiff, error) {
	res := make([]ordercollected.LinesDiff, 0, len(linesDiffs))

	for _, ld := range linesDiffs {
		productID, err := stringToInt32(ld.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product_id: %w", err)
		}

		res = append(res, ordercollected.LinesDiff{
			IdTov:     productID,
			Quantity:  float32(ld.Quantity),
			Collected: float32(ld.Collected),
			Reason:    ld.Reason,
		})
	}

	return res, nil
}

func (assp assemblyPrepare) toBasketPrice(
	shopNumber string,
	collectedData ordercollected.DataResult,
) payservice.BasketPriceV1Request {
	lines := make([]payservice.BasketPriceV1Lines, 0, len(collectedData.PriceData))

	for _, pd := range collectedData.PriceData {
		basketPriceLine := payservice.BasketPriceV1Lines{
			Barcode:    pd.Barcode,
			GreenPrice: int(pd.GreenPrice),
			PartnerID:  0,
			BasePrice:  pd.BasePrice.Float64,
			Price:      strconv.FormatFloat(pd.Price.Float64, 'f', -1, 64),
			ProductID:  strconv.Itoa(int(pd.TovID.Int32)),
			Quantity:   pd.Quantity.Float64,
		}
		if pd.PartnerPrice.Float64 != 0 {
			basketPriceLine.PartnerPrice = null.StringFrom(strconv.FormatFloat(pd.PartnerPrice.Float64, 'f', -1, 64))
		}

		lines = append(lines, basketPriceLine)
	}

	res := payservice.BasketPriceV1Request{
		IsOnline: 1,
		Lines:    lines,
		Number:   collectedData.Output.Number.String,
		Service:  "0",
		Shops: []payservice.BasketPriceShop{{
			ShopNumber: shopNumber,
		}},
		ShowLinesWithError: 0,
	}

	return res
}

//nolint:funlen // promise to refactor later.
func (assp assemblyPrepare) toPositionsData(
	cmd domain.AssemblyPrepareCommand,
	assemblyVerificationData ordercollected.DataResult,
	basketPriceResult payservice.BasketPriceResult,
) (ordercollected.PositionsRequest, error) {
	suborderID, err := stringToInt32(cmd.GeneralData.SuborderID)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("parsing suborder_id: %w", err)
	}

	pickerID, err := stringToInt32(cmd.GeneralData.PickerID)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("parsing picker_id: %w", err)
	}

	sheetID, err := stringToInt32(cmd.GeneralData.SheetID)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("parsing sheet_id: %w", err)
	}

	res := ordercollected.PositionsRequest{
		ResultVer:             int32(assemblyVerificationData.Output.VerResult.Int64), //nolint:gosec//mssql uses only i32.
		OrderId:               suborderID,
		NeedToPay:             boolToSmallInt(cmd.GeneralData.IsNeedToPay),
		PickerId:              pickerID,
		DeviceId:              cmd.GeneralData.DeviceID,
		AppVersion:            cmd.GeneralData.AppVersion,
		IdAssemblysheetHeader: sheetID,
		RepeatPay:             boolToSmallInt(cmd.GeneralData.IsRepeatPay),
		PartnerAssembly:       boolToSmallInt(cmd.GeneralData.IsPartnerAssembly),
		ExtSettings:           0,
		OrderLines:            []ordercollected.OrderLineM{},
		TovDm:                 []ordercollected.TovDM{},
		LinesDiff:             []ordercollected.LinesDiff{},
		Packages:              []ordercollected.Package{},
		ResultBascket:         []ordercollected.ResultBascket{},
	}

	ols, err := assp.toOrderLinesM(cmd.OrderLines)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("preparing order lines: %w", err)
	}

	tovDMs, err := assp.toTovDM(cmd.HonestTrademark)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("preparing tov dm: %w", err)
	}

	linesDiff, err := assp.toLinesDiff(cmd.CollectedLinesDiff)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("preparing linesDiff: %w", err)
	}

	packages, err := assp.toPackages(cmd.Packages)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("preparing packages: %w", err)
	}

	basket, err := assp.toBasket(basketPriceResult)
	if err != nil {
		return ordercollected.PositionsRequest{}, fmt.Errorf("preparing basket: %w", err)
	}

	res.OrderLines = ols
	res.TovDm = tovDMs
	res.LinesDiff = linesDiff
	res.Packages = packages
	res.ResultBascket = basket

	return res, nil
}

func (assp assemblyPrepare) toBasket(basketPrice payservice.BasketPriceResult) ([]ordercollected.ResultBascket, error) {
	basketLines := basketPrice.ResponseData.Lines
	res := make([]ordercollected.ResultBascket, 0, len(basketLines))

	for _, line := range basketLines {
		productID, err := stringToInt32(line.ProductID)
		if err != nil {
			return nil, err
		}

		price := line.Price.InexactFloat64()

		res = append(res, ordercollected.ResultBascket{
			Id_Tov:            productID,
			Barcode:           line.Barcode,
			Id_Kontr:          new(int32),
			Date_Manufacture:  nil,
			Quantity:          float32(line.Quantity),
			Green_price:       boolToSmallInt(line.GreenPrice == "1"),
			Warehouse:         0,
			Price:             &price,
			Calculated_Price:  nil,
			Discount_Ch:       nil,
			Price_Type:        nil,
			Result_Code:       nil,
			Dsc_Value:         nil,
			LineID:            line.LineID,
			Id_Partner:        line.PartnerID,
			MarkingDataMatrix: line.MarkingDataMatrix,
		})
	}

	return res, nil
}

func (assp assemblyPrepare) toPackages(packages []domain.Package) ([]ordercollected.Package, error) {
	dbPackages := make([]ordercollected.Package, 0, len(packages))

	for _, pkg := range packages {
		dbPkg := ordercollected.Package{
			IdPackage: pkg.PackageID,
		}

		if pkg.GroupCellID != "" {
			cellID, err := stringToInt32(pkg.GroupCellID)
			if err != nil {
				return nil, fmt.Errorf("converting cell_id: %w", err)
			}

			dbPkg.IdGroupCell = &cellID
		}

		dbPackages = append(dbPackages, dbPkg)
	}

	return dbPackages, nil
}

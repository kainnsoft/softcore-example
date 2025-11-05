package v1

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	pb "gitlab-vv.devlib/auto/uz/uz-schemes/api/softcore/gen/v1"
)

func (ctrl Controller) AssemblyPrepareV1(ctx context.Context,
	req *pb.AssemblyPrepareV1Request,
) (*pb.AssemblyPrepareV1Response, error) {
	command := ctrl.pbToAssemblyPrepare(req)

	_, err := ctrl.usecases.AssemblyPrepare.Execute(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("usecases.AssemblyPrepare.Execute: %w", err)
	}

	resp := ctrl.assemblyPrepareToPB()

	return resp, nil
}

func (ctrl Controller) pbToAssemblyPrepare(
	req *pb.AssemblyPrepareV1Request,
) domain.AssemblyPrepareCommand {
	orderLines := make([]domain.OrderLine, 0, len(req.GetOrderLines()))
	for _, orderLine := range req.GetOrderLines() {
		orderLines = append(orderLines, domain.OrderLine{
			ProductID:      orderLine.GetProductId(),
			Barcode:        orderLine.GetBarcode(),
			ManufacturerID: orderLine.GetManufacturerId(),
			Quantity:       orderLine.GetQuantity(),
			IsGreenPrice:   orderLine.GetIsGreenPrice(),
			Warehouse:      orderLine.GetWarehouse(),
		})
	}

	honestTrademarks := make([]domain.HonestTrademark, 0, len(req.GetTovDm()))
	for _, honestTrademark := range req.GetTovDm() {
		honestTrademarks = append(honestTrademarks, domain.HonestTrademark{
			ProductID:         honestTrademark.GetProductId(),
			Barcode:           honestTrademark.GetBarcode(),
			IsGreenPrice:      honestTrademark.GetIsGreenPrice(),
			MarkingDataMatrix: honestTrademark.GetMarkingDataMatrix(),
		})
	}

	linesDiff := make([]domain.CollectedLinesDiff, 0, len(req.GetLinesDiff()))
	for _, ld := range req.GetLinesDiff() {
		linesDiff = append(linesDiff, domain.CollectedLinesDiff{
			ProductID: ld.GetProductId(),
			Quantity:  ld.GetQuantity(),
			Collected: ld.GetCollected(),
			Reason:    ld.GetReason(),
		})
	}

	packages := make([]domain.Package, 0, len(req.GetPackages()))
	for _, pkg := range req.GetPackages() {
		packages = append(packages, domain.Package{
			PackageID:   pkg.GetPackageId(),
			GroupCellID: pkg.GetGroupCellId(),
		})
	}

	return domain.AssemblyPrepareCommand{
		GeneralData: domain.GeneralData{
			SuborderID:        req.GetSuborderId(),
			IsNeedToPay:       req.GetIsNeedToPay(),
			ShopNumber:        req.GetShopNumber(),
			PickerID:          req.GetPickerId(),
			DeviceID:          req.GetDeviceId(),
			AppVersion:        req.GetAppVersion(),
			SheetID:           req.GetSheetId(),
			IsRepeatPay:       req.GetIsRepeatPay(),
			IsPartnerAssembly: req.GetIsPartnerAssembly(),
		},
		OrderLines:         orderLines,
		HonestTrademark:    honestTrademarks,
		CollectedLinesDiff: linesDiff,
		Packages:           packages,
	}
}

func (ctrl Controller) assemblyPrepareToPB() *pb.AssemblyPrepareV1Response {
	return &pb.AssemblyPrepareV1Response{}
}

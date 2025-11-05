package orderedit

import (
	"context"
	"fmt"
	"time"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/ordereditservice"
	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
)

func (uc UseCase) geoCheckGettypeExecute(
	ctx context.Context,
	traceID string,
	checkRes orderedit_repo.CheckDataResult,
) ([]ordereditservice.GeoCheckGettypeResponse, error) {
	geoCheckGettypeRequestData, err := uc.gatherGeoCheckGettypeRequestData(checkRes)
	if err != nil {
		return nil, fmt.Errorf("gatherGeoCheckGettypeRequestData: %w", err)
	}

	availableGettypes, err := uc.httpClients.OrderEdit.GeoCheckGettype.Execute(ctx,
		ordereditservice.GeoCheckGettypeCommand{
			TraceID:     traceID,
			RequestData: geoCheckGettypeRequestData,
		})
	if err != nil {
		return nil, fmt.Errorf("uc.httpClients.OrderEdit.GeoCheckGettype.Execute: %w", err)
	}

	return availableGettypes, nil
}

func (uc UseCase) gatherGeoCheckGettypeRequestData(checkRes orderedit_repo.CheckDataResult,
) (ordereditservice.GeoCheckGettypeRequestData, error) {
	orderStartTime, err := uc.getOrderStartTime(checkRes.NewDateSupply, checkRes.ShopTimeOffset.Int64)
	if err != nil {
		return ordereditservice.GeoCheckGettypeRequestData{}, fmt.Errorf("uc.getOrderStartTime: %w", err)
	}

	parsedNewDateSupplyUntil, err := uc.parseDateTimeFromRus(checkRes.NewDateSupplyUntil)
	if err != nil {
		return ordereditservice.GeoCheckGettypeRequestData{}, fmt.Errorf("parse NewDateSupplyUntil: %w", err)
	}

	orderEndTime := parsedNewDateSupplyUntil.Add(time.Duration(checkRes.ShopTimeOffset.Int64) * time.Minute).
		Format(dateTimeLayout)

	return ordereditservice.GeoCheckGettypeRequestData{
		Latitude:       checkRes.Latitude.Float64,
		Longitude:      checkRes.Longitude.Float64,
		Number:         checkRes.Number.String,
		Shops:          []int64{checkRes.ShopNo.Int64},
		OrderStartTime: orderStartTime,
		OrderEndTime:   orderEndTime,
	}, nil
}

func (uc UseCase) getOrderStartTime(newDateSupply string, shopTimeOffset int64) (string, error) {
	parsedNewDateSupply, err := uc.parseDateTimeFromRus(newDateSupply)
	if err != nil {
		return "", fmt.Errorf("parse NewDateSupply: %w", err)
	}

	now := time.Now()

	if parsedNewDateSupply.Before(now) {
		return now.Add(time.Duration(shopTimeOffset) * time.Minute).Format(dateTimeLayout), nil
	}

	return parsedNewDateSupply.Add(time.Duration(shopTimeOffset) * time.Minute).Format(dateTimeLayout), nil
}

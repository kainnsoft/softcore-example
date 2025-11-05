package orderedit

import (
	"context"
	"fmt"
	"time"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/ordereditservice"
	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
)

func (uc UseCase) geoCheckExecute(
	ctx context.Context,
	inOrderID int32,
	availableGettypes []ordereditservice.GeoCheckGettypeResponse,
	deliveryWorktimeRes []ordereditservice.GeoGetDeliveryWorktimeResponse,
	parsedNewDateSupply time.Time,
	parsedNewDateSupplyUntil time.Time,
) error {
	geoGetTypeTVP := make([]orderedit_repo.GeoGetTypeRequest, 0, len(availableGettypes))
	for _, v := range availableGettypes {
		geoGetTypeTVP = append(geoGetTypeTVP, orderedit_repo.GeoGetTypeRequest{ID: v.GetType})
	}

	var (
		deliveryHoursUntilTime time.Time
		dayOrderUntilTime      time.Time
		err                    error
	)

	if len(deliveryWorktimeRes) > 0 {
		deliveryHoursUntilTime, err = time.Parse(timeLayout, deliveryWorktimeRes[0].DeliveryHoursUntil)
		if err != nil {
			return fmt.Errorf("parse v.DeliveryHoursUntil: %w", err)
		}

		dayOrderUntilTime, err = time.Parse(timeLayout, deliveryWorktimeRes[0].DayOrderUntil)
		if err != nil {
			return fmt.Errorf("parse v.DayOrderUntil: %w", err)
		}
	}

	err = uc.OrderEditCheckGeoExecutor.Execute(ctx, orderedit_repo.CheckGeoDataRequest{
		OrderID:            inOrderID,
		GeoGetType:         geoGetTypeTVP,
		DeliveryHoursUntil: deliveryHoursUntilTime,
		DayOrderUntill:     dayOrderUntilTime,
		NewDateSupply:      parsedNewDateSupply,
		NewDateSupplyUntil: parsedNewDateSupplyUntil,
	})
	if err != nil {
		return fmt.Errorf("uc.OrderEditCheckGeoExecutor.Execute: %w", err)
	}

	return nil
}

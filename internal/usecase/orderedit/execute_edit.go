package orderedit

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/ordereditservice"
	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
)

const statusModeEnabled = "Mode enabled"

//nolint:funlen,gocyclo,cyclop // business
func (uc UseCase) editExecute(ctx context.Context,
	command domain.OrderEditCommand,
) (domain.OrderEditResponse, error) {
	traceID, _ := TraceAndSpanFromContext(ctx)

	inOrderID, err := stringToInt32(command.OrderID)
	if err != nil {
		return domain.OrderEditResponse{},
			domain.NewInvalidArgumentError(fmt.Sprintf("parsing order_id: %v", err))
	}

	// 1. Вызываем ХП для проверки статуса заказа и параметров для ГЕО.
	checkRes, err := uc.OrderEditCheckExecutor.Execute(ctx, orderedit_repo.CheckDataRequest{
		OrderID: inOrderID,
	})
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.OrderEditCheckExecutor.Execute: %w", err)
	}

	if checkRes.Message.String != statusModeEnabled && checkRes.Message.String != "" {
		return domain.OrderEditResponse{},
			domain.NewNotFoundError(fmt.Sprintf("sp message: %v", checkRes.Message.String))
	}

	parsedDateSupply, err := uc.parseDateTimeFromRus(checkRes.DateSupply)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse DateSupply: %w", err)
	}

	parsedDateSupplyUntil, err := uc.parseDateTimeFromRus(checkRes.DateSupplyUntil)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse DateSupplyUntil: %w", err)
	}

	parsedDateDeadLineEdit, err := uc.parseDateTimeFromRus(checkRes.DateDeadLineEdit)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse DateDeadLineEdit: %w", err)
	}

	if checkRes.Message.String == statusModeEnabled {
		return domain.OrderEditResponse{
			Message:           checkRes.Message.String,
			ShouldSupplyAt:    toEmptyUnix(parsedDateSupply),
			ShouldSupplyUntil: toEmptyUnix(parsedDateSupplyUntil),
			EditDeadline:      toEmptyUnix(parsedDateDeadLineEdit),
		}, nil
	}

	// 2. Проверка доступных служб доставок В ГЕО.
	availableGetTypes, err := uc.geoCheckGettypeExecute(ctx, traceID, checkRes)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("geoCheckGettypeExecute: %w", err)
	}

	// 3. Взываем эндпоинт для получения времени работы магазина.
	dateService := getLocalDate(checkRes.ShopTimeOffset.Int64)

	deliveryWorktimeRes, err := uc.httpClients.OrderEdit.GeoGetDeliveryWorktime.Execute(
		ctx,
		ordereditservice.GeoGetDeliveryWorktimeCommand{
			TraceID: traceID,
			RequestData: ordereditservice.GeoGetDeliveryWorktimeRequestData{
				ShopNumber:  checkRes.ShopNo.Int64,
				DateService: dateService,
				Gettype:     checkRes.GetType.Int64,
			},
		})
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.httpClients.OrderEdit.GeoGetDeliveryWorktime.Execute: %w", err)
	}

	parsedNewDateSupply, err := uc.parseDateTimeFromRus(checkRes.NewDateSupply)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse NewDateSupply: %w", err)
	}

	parsedNewDateSupplyUntil, err := uc.parseDateTimeFromRus(checkRes.NewDateSupplyUntil)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse NewDateSupplyUntil: %w", err)
	}

	// 4. Вызываем ХП для проверок времени работы, службы доставки.
	err = uc.geoCheckExecute(
		ctx,
		inOrderID,
		availableGetTypes,
		deliveryWorktimeRes,
		parsedNewDateSupply,
		parsedNewDateSupplyUntil,
	)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.checkGeo.Execute: %w", err)
	}

	// 5. Вызываем эндпоинт для проверки статуса заказа в сборке.
	assemblyStatusRes, err := uc.httpClients.OrderEdit.AssemblyStatus.Execute(ctx,
		ordereditservice.AssemblyStatusCommand{
			TraceID: traceID,
			RequestData: ordereditservice.AssemblyStatusRequestData{
				OrderID: inOrderID,
			},
		})
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.httpClients.OrderEdit.AssemblyStatus.Execute: %w", err)
	}

	if assemblyStatusRes.Message != "OK" {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.httpClients.OrderEdit.AssemblyStatus.Execute: %w", err)
	}

	// 6. Вызываем ХП OrderEdit@Start.
	startRes, err := uc.OrderEditStartExecutor.Execute(ctx, orderedit_repo.StartDataRequest{
		OrderID:            inOrderID,
		NewDateSupply:      parsedNewDateSupply,
		NewDateSupplyUntil: parsedNewDateSupplyUntil,
	})
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.StartExecutor.Execute: %w", err)
	}

	dateDeadLineEdit, err := uc.parseDateTimeFromRus(startRes.DateDeadLineEdit)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse DateDeadLineEdit: %w", err)
	}

	return domain.OrderEditResponse{
		Message:           "",
		ShouldSupplyAt:    toEmptyUnix(parsedNewDateSupply),
		ShouldSupplyUntil: toEmptyUnix(parsedNewDateSupplyUntil),
		EditDeadline:      toEmptyUnix(dateDeadLineEdit),
	}, nil
}

package orderedit

import (
	"context"
	"fmt"

	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
)

func (uc UseCase) cancelExecute(ctx context.Context,
	command domain.OrderEditCommand,
) (domain.OrderEditResponse, error) {
	inOrderID, err := stringToInt32(command.OrderID)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parsing order_id: %w", err)
	}

	output, err := uc.OrderEditCancelExecutor.Execute(ctx, orderedit_repo.CancelDataRequest{
		OrderID: inOrderID,
	})
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.OrderEditCancelExecutor.Execute: %w", err)
	}

	resp, err := uc.fromCancelRepoToDomain(output)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("uc.fromCancelRepoToDomain: %w", err)
	}

	return resp, nil
}

func (uc UseCase) fromCancelRepoToDomain(repoData orderedit_repo.CancelDataResult) (domain.OrderEditResponse, error) {
	parsedNewDateSupply, err := uc.parseDateTimeFromRus(repoData.NewDateSupply.String)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse NewDateSupply: %w", err)
	}

	parsedNewDateSupplyUntil, err := uc.parseDateTimeFromRus(repoData.NewDateSupplyUntil.String)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse NewDateSupplyUntil: %w", err)
	}

	dateDeadLineEdit, err := uc.parseDateTimeFromRus(repoData.DateDeadLineEdit.String)
	if err != nil {
		return domain.OrderEditResponse{}, fmt.Errorf("parse DateDeadLineEdit: %w", err)
	}

	return domain.OrderEditResponse{
		ShouldSupplyAt:    toEmptyUnix(parsedNewDateSupply),
		ShouldSupplyUntil: toEmptyUnix(parsedNewDateSupplyUntil),
		EditDeadline:      toEmptyUnix(dateDeadLineEdit),
	}, nil
}

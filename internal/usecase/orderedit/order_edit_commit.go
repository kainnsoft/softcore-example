package orderedit

import (
	"context"
	"errors"
	"fmt"

	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
)

type CommitExecutor interface {
	Execute(ctx context.Context, cmd domain.OrderEditCommitCommand) error
}

func (uc CommitUseCase) Execute(ctx context.Context,
	command domain.OrderEditCommitCommand,
) error {
	params, err := uc.domainToSQL(command)
	if err != nil {
		return fmt.Errorf("domainToSQL: %w", err)
	}

	resp, err := uc.OrderEditCommitExecutor.Execute(ctx, params)
	if err != nil {
		return fmt.Errorf("oeuc.CommitExecutor.Execute: %w", err)
	}

	if resp.Message.String != "" {
		return domain.NewNotFoundError(fmt.Sprintf("sp message: %v", resp.Message.String))
	}

	return nil
}

func (uc CommitUseCase) domainToSQL(req domain.OrderEditCommitCommand) (orderedit_repo.CommitDataRequest, error) {
	orderID, err := stringToInt32(req.OrderID)
	if err != nil {
		return orderedit_repo.CommitDataRequest{},
			domain.NewInvalidArgumentError(fmt.Sprintf("parsing order_id: %v", err))
	}

	products := make([]orderedit_repo.CommitProduct, 0, len(req.Products))

	for _, reqProduct := range req.Products {
		productID, errP := stringToInt32(reqProduct.ProductID)
		if errP != nil {
			return orderedit_repo.CommitDataRequest{},
				domain.NewInvalidArgumentError(fmt.Sprintf("parsing product_id: %v", errP))
		}

		manufacturerID, errM := stringToInt32Ptr(reqProduct.ManufacturerID)
		if errM != nil {
			if !errors.Is(errM, ErrStringToInt32PtrNotValid) {
				return orderedit_repo.CommitDataRequest{},
					domain.NewInvalidArgumentError(fmt.Sprintf("parsing manufacturer_id: %v", errM))
			}
		}

		product := orderedit_repo.CommitProduct{
			ProductID:       productID,
			ManufacturerID:  manufacturerID,
			Quantity:        reqProduct.Quantity,
			IsGreenPrice:    reqProduct.IsGreenPrice,
			ShopNumber:      reqProduct.ShopNumber,
			BaseSum:         reqProduct.BaseSum,
			Amount:          &reqProduct.Amount.Int32,
			Price:           reqProduct.Price,
			QuantityOrdered: reqProduct.QuantityOrdered.Ptr(),
			AmountDecimal:   reqProduct.AmountDecimal,
			PriceType:       reqProduct.PriceType.Int32,
			DiscountSum:     reqProduct.DiscountSum.Ptr(),
			PrivilegeID:     reqProduct.PrivilegeID.Ptr(),
			ActionID:        reqProduct.ActionID.Ptr(),
		}

		products = append(products, product)
	}

	return orderedit_repo.CommitDataRequest{
		OrderID: orderID,
		Comment: req.Comment,
		Cutlery: req.Cutlery,
		Product: products,
	}, nil
}

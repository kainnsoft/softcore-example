package v1

import (
	"context"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	pb "gitlab-vv.devlib/auto/uz/uz-schemes/api/softcore/gen/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (ctrl Controller) OrderEditV1(
	ctx context.Context,
	req *pb.OrderEditV1Request,
) (*pb.OrderEditV1Response, error) {
	ctx, span := ctrl.tracer.StartSpan(ctx, "Controller: OrderEditV1")
	defer span.End()

	err := req.ValidateAll()
	if err != nil {
		return nil, ctrl.mapErr("req.ValidateAll", domain.NewInvalidArgumentError(err.Error()), span)
	}

	resp, err := ctrl.usecases.OrderEdit.Execute(ctx, domain.OrderEditCommand{
		OrderID:   req.SuborderId,
		OrderEdit: req.GetOrderEdit().GetValue(),
	})
	if err != nil {
		return nil, ctrl.mapErr("ctrl.usecases.OrderEdit.Execute", err, span)
	}

	return domainToContr(resp), nil
}

func domainToContr(resp domain.OrderEditResponse) *pb.OrderEditV1Response {
	return &pb.OrderEditV1Response{
		Message:           resp.Message,
		ShouldSupplyAt:    resp.ShouldSupplyAt,
		ShouldSupplyUntil: resp.ShouldSupplyUntil,
		EditDeadline:      resp.EditDeadline,
	}
}

func (ctrl Controller) OrderEditCommitV1(
	ctx context.Context,
	req *pb.OrderEditCommitV1Request,
) (*emptypb.Empty, error) {
	ctx, span := ctrl.tracer.StartSpan(ctx, "Controller: OrderEditCommitV1")
	defer span.End()

	err := req.ValidateAll()
	if err != nil {
		return nil, ctrl.mapErr("request.ValidateAll", domain.NewInvalidArgumentError(err.Error()), span)
	}

	err = ctrl.usecases.OrderEditCommit.Execute(ctx, ctrl.pbToDomain(req))
	if err != nil {
		return nil, ctrl.mapErr("ctrl.usecases.OrderEditCommit.Execute", err, span)
	}

	return &emptypb.Empty{}, nil
}

func (ctrl Controller) pbToDomain(
	req *pb.OrderEditCommitV1Request,
) domain.OrderEditCommitCommand {
	comment := null.StringFromPtr(req.Comment)
	cutlery := null.Int32FromPtr(req.Cutlery)

	products := make([]domain.OrderEditCommitProduct, 0, len(req.Products))

	for _, reqProduct := range req.Products {
		manufacturerID := null.StringFromPtr(reqProduct.ManufacturerId)
		amount := null.Int32FromPtr(reqProduct.Amount)
		priceType := null.Int32FromPtr(reqProduct.PriceType)
		privilegeID := null.Int32FromPtr(reqProduct.PrivilegeId)
		actionID := null.Int32FromPtr(reqProduct.ActionId)
		quantityOrdered := null.FloatFromPtr(reqProduct.QuantityOrdered)
		discountSum := null.FloatFromPtr(reqProduct.DiscountSum)

		product := domain.OrderEditCommitProduct{
			ProductID:       reqProduct.ProductId,
			ManufacturerID:  manufacturerID,
			Quantity:        reqProduct.Quantity,
			IsGreenPrice:    reqProduct.GetIsGreenPrice().GetValue(),
			ShopNumber:      reqProduct.ShopNumber,
			BaseSum:         reqProduct.BaseSum,
			Amount:          amount,
			Price:           reqProduct.Price,
			QuantityOrdered: quantityOrdered,
			AmountDecimal:   reqProduct.AmountDecimal,
			PriceType:       priceType,
			DiscountSum:     discountSum,
			PrivilegeID:     privilegeID,
			ActionID:        actionID,
		}

		products = append(products, product)
	}

	return domain.OrderEditCommitCommand{
		OrderID:  req.SuborderId,
		Comment:  comment,
		Cutlery:  cutlery,
		Products: products,
	}
}

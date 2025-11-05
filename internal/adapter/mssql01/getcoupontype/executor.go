package getcoupontype

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
)

type Executor interface {
	Execute(
		ctx context.Context,
		req *Request,
	) (Response, error)
}

type getCouponTypeExecutor struct {
	queryContextExecutor executor.QueryContextExecutor
}

func New(queryContextExecutor executor.QueryContextExecutor) Executor {
	return getCouponTypeExecutor{
		queryContextExecutor: queryContextExecutor,
	}
}

// Получение списка соответствия товаров типам сертификатов.
func (ex getCouponTypeExecutor) Execute(
	ctx context.Context,
	req *Request,
) (Response, error) {
	var resp Response

	if err := ex.queryContextExecutor.Execute(ctx, req, nil, &resp); err != nil {
		return resp, fmt.Errorf("queryContextExecutor.Execute: %w", err)
	}

	return resp, nil
}

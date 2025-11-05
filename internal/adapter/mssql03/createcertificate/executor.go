package createcertificate

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
)

type Executor interface {
	Execute(
		ctx context.Context,
		req *Request,
	) (executor.BasicResponse, error)
}

type createCertificateExecutor struct {
	queryContextExecutor executor.QueryContextExecutor
}

func New(queryContextExecutor executor.QueryContextExecutor) Executor {
	return createCertificateExecutor{
		queryContextExecutor: queryContextExecutor,
	}
}

// Создание заказа на сертификат.
func (ex createCertificateExecutor) Execute(
	ctx context.Context,
	req *Request,
) (executor.BasicResponse, error) {
	var resp executor.BasicResponse

	if err := ex.queryContextExecutor.Execute(ctx, req, &resp, nil); err != nil {
		return resp, fmt.Errorf("queryContextExecutor.Execute: %w", err)
	}

	return resp, nil
}

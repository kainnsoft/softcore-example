package setcertificate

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

type setCertificateExecutor struct {
	queryRowContextExecutor executor.QueryRowContextExecutor
}

func New(queryRowContextExecutor executor.QueryRowContextExecutor) Executor {
	return setCertificateExecutor{
		queryRowContextExecutor: queryRowContextExecutor,
	}
}

// Запись сертификатов.
func (ex setCertificateExecutor) Execute(
	ctx context.Context,
	req *Request,
) (Response, error) {
	var res int64

	if err := ex.queryRowContextExecutor.Execute(ctx, req, &res); err != nil {
		return Response{}, fmt.Errorf("queryRowContextExecutor.Execute: %w", err)
	}

	return Response{
		Result: res,
	}, nil
}

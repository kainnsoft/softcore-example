package gencertificates

import (
	"context"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
)

type Executor interface {
	Execute(
		ctx context.Context,
		req Request,
	) (Response, error)
}

type genCertificatesExecutor struct {
	queryContextExecutor executor.QueryContextExecutor
}

func New(queryContextExecutor executor.QueryContextExecutor) Executor {
	return genCertificatesExecutor{
		queryContextExecutor: queryContextExecutor,
	}
}

// Генерация сертификатов.
func (ex genCertificatesExecutor) Execute(
	ctx context.Context,
	req Request,
) (Response, error) {
	var resp Response

	if err := ex.queryContextExecutor.Execute(ctx, req, nil, &resp); err != nil {
		return resp, fmt.Errorf("queryContextExecutor.Execute: %w", err)
	}

	return resp, nil
}

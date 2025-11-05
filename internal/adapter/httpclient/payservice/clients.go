package payservice

import (
	"net/http"

	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/pogoda"
	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
	"gitlab-vv.devlib/fullstack/translog"
)

type Clients struct {
	BasketCost   BasketCostExecutor
	BasketFiscal BasketFiscalExecutor
	BasketPrice  BasketPriceExecutor
}

func New(
	cfg config.Config,
	client *http.Client,
	tracer oteltracer.Tracing,
	logger translog.Logging,
	meter *pogoda.Meter,
	masker decorator.Masker,
) *Clients {
	payServiceClient := NewClient(
		client,
		cfg.AppName,
		cfg.OnlinePayClient.URL,
		cfg.OnlinePayClient.HeaderOnlinePayID,
	)

	return &Clients{
		BasketCost: decorator.ApplyRequestDecorators(
			NewBasketCostExecutor(payServiceClient),
			logger, tracer, meter, masker,
		),
		BasketFiscal: decorator.ApplyRequestDecorators(
			NewBasketFiscalPutExecutor(payServiceClient),
			logger, tracer, meter, masker,
		),
		BasketPrice: decorator.ApplyRequestDecorators(
			NewBasketPriceExecutor(payServiceClient),
			logger, tracer, meter, masker,
		),
	}
}

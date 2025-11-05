package httpclient

import (
	"net/http"

	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/pogoda"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/frontol"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/mobileservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/ordereditservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
	"gitlab-vv.devlib/fullstack/translog"
)

type Clients struct {
	Calculate mobileservice.CalculateExecutor
	Frontol   frontol.Executor
	Onpay     *payservice.Clients
	OrderEdit *ordereditservice.Clients
}

func New(
	cfg config.Config,
	client *http.Client,
	tracer oteltracer.Tracing,
	logger translog.Logging,
	meter *pogoda.Meter,
) *Clients {
	masker := decorator.NewMasker(decorator.WithFields(decorator.DefaultFields()...))

	return &Clients{
		Calculate: decorator.ApplyRequestDecorators(
			mobileservice.NewCalculateExecutor(client, cfg.MobileClient.URL,
				cfg.MobileClient.Token, cfg.MobileClient.BearerToken, cfg.MobileClient.User),
			logger, tracer, meter, masker,
		),
		Frontol: decorator.ApplyCommandDecorators(
			frontol.New(cfg.FrontolClient, client),
			logger, tracer, meter, masker,
		),
		Onpay: payservice.New(
			cfg, client, tracer, logger, meter, masker,
		),
		OrderEdit: ordereditservice.New(
			cfg, client, tracer, logger, meter, masker,
		),
	}
}

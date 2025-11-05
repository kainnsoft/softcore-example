package ordereditservice

import (
	"net/http"

	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/pogoda"
	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
	"gitlab-vv.devlib/fullstack/translog"
)

type Clients struct {
	AssemblyStatus         AssemblyStatusExecutor
	GeoGetDeliveryWorktime GeoGetDeliveryWorktimeExecutor
	GeoCheckGettype        GEOCheckGettypeExecutor
}

func New(
	cfg config.Config,
	client *http.Client,
	tracer oteltracer.Tracing,
	logger translog.Logging,
	meter *pogoda.Meter,
	masker decorator.Masker,
) *Clients {
	orderEditGeoService := NewClient(
		client,
		cfg.AppName,
		cfg.OrderEditClients.OrderEditGeoClient.URL,
		cfg.OrderEditClients.OrderEditGeoClient.Token,
	)

	orderEditAssemblyStatusService := NewClient(
		client,
		cfg.AppName,
		cfg.OrderEditClients.OrderEditAssemblyStatusClient.URL,
		cfg.OrderEditClients.OrderEditAssemblyStatusClient.Token,
	)

	return &Clients{
		AssemblyStatus: decorator.ApplyRequestDecorators(
			NewAssemblyStatusExecutor(orderEditAssemblyStatusService),
			logger, tracer, meter, masker,
		),
		GeoGetDeliveryWorktime: decorator.ApplyRequestDecorators(
			NewGeoGetDeliveryWorktimeExecutor(orderEditGeoService),
			logger, tracer, meter, masker,
		),
		GeoCheckGettype: decorator.ApplyRequestDecorators(
			NewGEOCheckGettypeExecutor(orderEditGeoService),
			logger, tracer, meter, masker,
		),
	}
}

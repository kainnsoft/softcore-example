package builder

import (
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"gitlab-vv.devlib/auto/uz/chereappmerka/app"
	"gitlab-vv.devlib/auto/uz/chereappmerka/app/workers/grpcserver"
	"gitlab-vv.devlib/auto/uz/chereappmerka/interceptor"
	"gitlab-vv.devlib/auto/uz/pogoda"
	apiv1 "gitlab-vv.devlib/auto/uz/softcore/internal/controller/v1"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
	"gitlab-vv.devlib/fullstack/translog"
	"google.golang.org/grpc"
)

func provideGRPCWorker(
	srvImplementation apiv1.Controller,
	tracer oteltracer.Tracing,
	logger *translog.Logger,
	port int,
) app.Worker {
	worker := grpcserver.New(
		port,
		func(srv *grpc.Server) {
			srvImplementation.RegisterServer(srv)
		},
		logger,
		grpcserver.ChainInterceptor(
			interceptor.NewUnaryTracerInterceptor(tracer),
			interceptor.UnaryLoggingInterceptor(appLogger{underlying: logger}, tracer),
			interceptor.RecoverInterceptor(logger, tracer),
		),
	)

	return worker
}

func provideRouter(reg *prometheus.Registry) *chi.Mux {
	handlerEngine := chi.NewRouter()

	handlerEngine.Handle("/metrics", pogoda.NewMetricsHandler(reg))

	return handlerEngine
}

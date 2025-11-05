package builder

import (
	"context"
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"gitlab-vv.devlib/auto/uz/chereappmerka/app"
	"gitlab-vv.devlib/auto/uz/chereappmerka/app/workers/health"
	"gitlab-vv.devlib/auto/uz/chereappmerka/app/workers/httpserver"
	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/pogoda"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient"
	apiv1 "gitlab-vv.devlib/auto/uz/softcore/internal/controller/v1"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase"
	commonconfig "gitlab-vv.devlib/auto/uz/softcore/pkg/config"
)

//nolint:funlen // builder
func Build(ctx context.Context) (*app.App, error) {
	cfg, err := commonconfig.FromEnv()
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	logger, err := provideLogger(&cfg)
	if err != nil {
		return nil, err
	}

	tracer, err := provideTracer(ctx, &cfg.Tracing, cfg.AppName)
	if err != nil {
		return nil, err
	}

	registry := health.NewRegistry(logger)

	reg := prometheus.NewRegistry()

	internalMeter := pogoda.NewMeter(pogoda.MeasuringOpts{
		Namespace: cfg.AppName,
		AppName:   "internal",
		Registry:  reg,
	}, logger)

	healthCfg := health.Config{
		GRPCPort:        cfg.Health.GRPCPort,
		ShutdownTimeout: cfg.Health.ShutdownTimeout,
		Timeout:         cfg.Health.Timeout,
		Interval:        cfg.Health.Interval,
	}

	router := provideRouter(reg)

	httpServerWorker := httpserver.New(
		router,
		logger,
		httpserver.Port(cfg.Server.HTTP.Port),
		httpserver.WriteTimeout(cfg.Server.HTTP.WriteTimeout),
		httpserver.ReadTimeout(cfg.Server.HTTP.ReadTimeout),
		httpserver.ShutdownTimeout(cfg.Server.HTTP.ShutdownTimeout),
	)

	logger.Info("Built HTTP Server Worker")

	mssqlClient03, err := buildDBClient(ctx, &cfg.MSSQL03, registry)
	if err != nil {
		return nil, err
	}

	mssqlClient01, err := buildDBClient(ctx, &cfg.MSSQL01, registry)
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{
		Timeout: cfg.MobileClient.HTTPClientTimeout,
	}

	httpClients := httpclient.New(cfg, httpClient, tracer, logger, internalMeter)

	unleashCli, err := provideUnleash(ctx, &cfg.Unleash, cfg.AppName)
	if err != nil {
		return nil, err
	}

	masker := decorator.NewMasker(decorator.WithFields(decorator.DefaultFields()...))

	usecase := usecase.InitializeUsecases(
		usecase.InitializeRepository(mssqlClient03, mssqlClient01, logger, tracer, internalMeter, masker),
		httpClients, tracer, unleashCli)

	ctrl := apiv1.New(usecase, tracer)

	grpcWorker := provideGRPCWorker(ctrl, tracer, logger, cfg.Server.GRPC.Port)

	// Build app after all registry checkers are added.
	baseApp, err := app.NewApp(logger, app.WithHealthServer(
		registry,
		healthCfg,
		tracer,
		logger,
	))
	if err != nil {
		return nil, fmt.Errorf("building base app: %w", err)
	}

	baseApp.AddWorker(grpcWorker)

	baseApp.AddWorker(httpServerWorker)

	logger.Info("Successfully built the app")

	return baseApp, nil
}

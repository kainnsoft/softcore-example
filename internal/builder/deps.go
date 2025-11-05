package builder

import (
	"context"
	"fmt"
	"os"

	"gitlab-vv.devlib/auto/uz/chereappmerka/app/workers/health"
	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/unleash"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
	"gitlab-vv.devlib/fullstack/translog"
)

// appLogger is a wrapper for translog.Logger to implement interceptor.Logging interface.
type appLogger struct {
	underlying *translog.Logger
}

func (l appLogger) GetExcludedMethods() []string {
	return l.underlying.GetExcludedMethods()
}

func (l appLogger) WithTracing(traceID, spanID string) translog.Logging {
	return l.underlying.WithTracing(traceID, spanID)
}

func provideLogger(cfg *config.Config) (*translog.Logger, error) {
	logger, err := translog.NewLogger(
		cfg.LogLevel,
		os.Stdout,
		translog.WithExcludedMethod(health.GRPCHealthCheckName),
	)
	if err != nil {
		return nil, fmt.Errorf("building logger: %w", err)
	}

	logger, ok := logger.WithAppName(cfg.AppName).WithEnv(os.Getenv("ENV")).(*translog.Logger)
	if !ok {
		return nil, fmt.Errorf("type assertion: %w", err)
	}

	return logger, nil
}

func provideTracer(ctx context.Context, cfg *config.TracingConfig, appName string) (oteltracer.Tracing, error) {
	tracer, err := oteltracer.NewTracerProvider(ctx, &oteltracer.Config{
		ServiceName: appName,
		Endpoint:    cfg.URL,
		Rate:        cfg.Rate,
		TLS:         cfg.TLS,
	})
	if err != nil {
		return nil, fmt.Errorf("building tracer: %w", err)
	}

	return tracer, nil
}

func buildDBClient(ctx context.Context,
	cfg *config.MSSQLConfig,
	registry *health.Registry,
) (*mssql.Client, error) {
	client, err := mssql.NewClient(ctx, mssql.Config{
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		Database: cfg.Database,
	})
	if err != nil {
		return nil, fmt.Errorf("mssql NewClient: %w", err)
	}

	registry.Add(
		health.WithDB(client, cfg.Database,
			fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		),
	)

	return client, nil
}

func provideUnleash(ctx context.Context, cfg *config.UnleashConfig, appName string) (*unleash.Client, error) {
	unleashCli, err := unleash.New(ctx,
		unleash.WithAppName(appName),
		unleash.WithURL(cfg.URL),
		unleash.WithToken(cfg.Token),
		unleash.WithReadyTimeout(cfg.ReadyTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("building unleash client: %w", err)
	}

	return unleashCli, nil
}

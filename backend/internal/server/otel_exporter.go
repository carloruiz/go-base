package server

import (
	"context"
	"net/http"
	"time"

	"github.com/carloruiz/compliance/internal/config"
	"github.com/cockroachdb/errors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"google.golang.org/grpc/credentials"
)

// OtelShutdownFunc is a function that shuts down otel resources.
type OtelShutdownFunc func(context.Context) error

// InitOtel initializes the global MeterProvider and LoggerProvider.
// Always uses Prometheus exporter for local metric scraping.
// If OtelEndpoint is configured, also adds OTLP exporters for remote shipping.
// Returns a shutdown function that should be called on application exit.
func InitOtel(ctx context.Context, cfg config.Config) (OtelShutdownFunc, error) {
	var shutdowns []func(context.Context) error

	// Initialize metrics
	meterProvider, err := initMetrics(ctx, cfg)
	if err != nil {
		return nil, err
	}
	otel.SetMeterProvider(meterProvider)
	shutdowns = append(shutdowns, meterProvider.Shutdown)

	// Initialize logs (only if OTLP endpoint is configured)
	if cfg.OtelEndpoint != "" {
		logProvider, err := initLogs(ctx, cfg)
		if err != nil {
			return nil, err
		}
		global.SetLoggerProvider(logProvider)
		shutdowns = append(shutdowns, logProvider.Shutdown)
	}

	return func(ctx context.Context) error {
		var errs []error
		for _, shutdown := range shutdowns {
			if err := shutdown(ctx); err != nil {
				errs = append(errs, err)
			}
		}
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		return nil
	}, nil
}

func initMetrics(ctx context.Context, cfg config.Config) (*sdkmetric.MeterProvider, error) {
	var opts []sdkmetric.Option

	// Always add Prometheus exporter for local scraping
	promExporter, err := prometheus.New()
	if err != nil {
		return nil, errors.Wrap(err, "failed to create prometheus exporter")
	}
	opts = append(opts, sdkmetric.WithReader(promExporter))

	// Add OTLP exporter if endpoint is configured
	if cfg.OtelEndpoint != "" {
		otlpOpts := []otlpmetricgrpc.Option{
			otlpmetricgrpc.WithEndpoint(cfg.OtelEndpoint),
			otlpmetricgrpc.WithTLSCredentials(credentials.NewClientTLSFromCert(nil, "")),
		}
		if cfg.DatadogAPIKey != "" {
			otlpOpts = append(otlpOpts, otlpmetricgrpc.WithHeaders(map[string]string{
				"dd-api-key": cfg.DatadogAPIKey,
			}))
		}

		otlpExporter, err := otlpmetricgrpc.New(ctx, otlpOpts...)
		if err != nil {
			return nil, errors.Wrap(err, "failed to create otlp metrics exporter")
		}
		opts = append(opts, sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(otlpExporter, sdkmetric.WithInterval(10*time.Second)),
		))
	}

	return sdkmetric.NewMeterProvider(opts...), nil
}

func initLogs(ctx context.Context, cfg config.Config) (*sdklog.LoggerProvider, error) {
	otlpOpts := []otlploggrpc.Option{
		otlploggrpc.WithEndpoint(cfg.OtelEndpoint),
		otlploggrpc.WithTLSCredentials(credentials.NewClientTLSFromCert(nil, "")),
	}
	if cfg.DatadogAPIKey != "" {
		otlpOpts = append(otlpOpts, otlploggrpc.WithHeaders(map[string]string{
			"dd-api-key": cfg.DatadogAPIKey,
		}))
	}

	exporter, err := otlploggrpc.New(ctx, otlpOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create otlp log exporter")
	}

	return sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	), nil
}

// MetricsHandler returns an http.Handler for the Prometheus metrics endpoint.
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

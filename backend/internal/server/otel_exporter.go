package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/carloruiz/compliance/internal/config"
	"github.com/cockroachdb/errors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

// otelErrorHandler filters out noisy errors from the OTLP exporter.
type otelErrorHandler struct{}

func (otelErrorHandler) Handle(err error) {
	if strings.Contains(err.Error(), "Payload is empty") {
		return
	}
	// Log other errors using standard log (otel errors happen before our logger may be ready)
	log.Printf("otel error: %v", err)
}

// OtelShutdownFunc is a function that shuts down otel resources.
type OtelShutdownFunc func(context.Context) error

// extractPackageName extracts the last segment from a package path.
// For example, "github.com/carloruiz/compliance/server" returns "server".
func extractPackageName(scopeName string) string {
	if idx := strings.LastIndex(scopeName, "/"); idx != -1 {
		return scopeName[idx+1:]
	}
	return scopeName
}

// newResource creates a resource with common attributes for all telemetry.
func newResource(cfg config.Config) (*resource.Resource, error) {
	hostname, _ := os.Hostname()
	return resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.MetricsPrefix),
			semconv.DeploymentEnvironmentName(string(cfg.Env)),
			semconv.HostName(hostname),
		),
	)
}

// InitOtel initializes the global MeterProvider and LoggerProvider.
// Always uses Prometheus exporter for local metric scraping.
// If OtelEndpoint is configured, also adds OTLP exporters for remote shipping.
// Returns a shutdown function that should be called on application exit.
func InitOtel(ctx context.Context, cfg config.Config) (OtelShutdownFunc, error) {
	// Suppress noisy "empty payload" errors from OTLP exporter
	otel.SetErrorHandler(otelErrorHandler{})

	res, err := newResource(cfg)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create otel resource")
	}

	var shutdowns []func(context.Context) error

	// Initialize metrics
	meterProvider, err := initMetrics(ctx, cfg, res)
	if err != nil {
		return nil, err
	}
	otel.SetMeterProvider(meterProvider)
	shutdowns = append(shutdowns, meterProvider.Shutdown)

	// Initialize logs (only if OTLP endpoint is configured)
	if cfg.OtelEndpoint != "" {
		logProvider, err := initLogs(ctx, cfg, res)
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

func initMetrics(ctx context.Context, cfg config.Config, res *resource.Resource) (*sdkmetric.MeterProvider, error) {
	var opts []sdkmetric.Option

	// Add resource attributes (hostname, service name, etc.)
	opts = append(opts, sdkmetric.WithResource(res))

	// Add view to prefix all metrics if configured
	if cfg.MetricsPrefix != "" {
		opts = append(opts, sdkmetric.WithView(func(i sdkmetric.Instrument) (sdkmetric.Stream, bool) {
			pkgName := extractPackageName(i.Scope.Name)
			s := sdkmetric.Stream{
				Name:        cfg.MetricsPrefix + "." + pkgName + "." + i.Name,
				Description: i.Description,
				Unit:        i.Unit,
			}
			return s, true
		}))
	}

	// Always add Prometheus exporter for local scraping
	promExporter, err := prometheus.New()
	if err != nil {
		return nil, errors.Wrap(err, "failed to create prometheus exporter")
	}
	opts = append(opts, sdkmetric.WithReader(promExporter))

	// Add OTLP exporter if endpoint is configured
	if cfg.OtelEndpoint != "" {
		otlpOpts := []otlpmetrichttp.Option{
			otlpmetrichttp.WithEndpoint(cfg.OtelEndpoint),
			otlpmetrichttp.WithTemporalitySelector(deltaTemporalitySelector),
		}
		if cfg.DatadogAPIKey != "" {
			otlpOpts = append(otlpOpts, otlpmetrichttp.WithHeaders(map[string]string{
				"dd-api-key": cfg.DatadogAPIKey,
			}))
		}

		otlpExporter, err := otlpmetrichttp.New(ctx, otlpOpts...)
		if err != nil {
			return nil, errors.Wrap(err, "failed to create otlp metrics exporter")
		}
		opts = append(opts, sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(otlpExporter, sdkmetric.WithInterval(10*time.Second)),
		))
	}

	return sdkmetric.NewMeterProvider(opts...), nil
}

// deltaTemporalitySelector returns delta temporality for all instrument kinds.
// Datadog requires delta temporality for OTLP metrics.
func deltaTemporalitySelector(kind sdkmetric.InstrumentKind) metricdata.Temporality {
	return metricdata.DeltaTemporality
}

func initLogs(ctx context.Context, cfg config.Config, res *resource.Resource) (*sdklog.LoggerProvider, error) {
	otlpOpts := []otlploghttp.Option{
		otlploghttp.WithEndpoint(cfg.OtelEndpoint),
		otlploghttp.WithHTTPClient(&http.Client{Transport: &loggingTransport{http.DefaultTransport}}),
	}
	if cfg.DatadogAPIKey != "" {
		otlpOpts = append(otlpOpts, otlploghttp.WithHeaders(map[string]string{
			"dd-api-key": cfg.DatadogAPIKey,
		}))
	}

	exporter, err := otlploghttp.New(ctx, otlpOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create otlp log exporter")
	}

	return sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	), nil
}

// loggingTransport wraps an http.RoundTripper to log responses (for debugging).
type loggingTransport struct {
	base http.RoundTripper
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		log.Printf("[DEBUG] OTLP log request to %s failed: %v", req.URL, err)
		return resp, err
	}
	log.Printf("[DEBUG] OTLP log request to %s: %s", req.URL, resp.Status)
	return resp, nil
}

// MetricsHandler returns an http.Handler for the Prometheus metrics endpoint.
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

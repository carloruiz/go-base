package server

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var (
	meter           = otel.Meter("github.com/carloruiz/compliance/server")
	requestCounter  metric.Int64Counter
	requestDuration metric.Float64Histogram
)

func init() {
	requestCounter, _ = meter.Int64Counter(
		"http_server_requests_total",
		metric.WithDescription("Total number of HTTP requests"),
	)
	requestDuration, _ = meter.Float64Histogram(
		"http_server_request_duration_ms",
		metric.WithDescription("HTTP request duration in milliseconds"),
	)
}

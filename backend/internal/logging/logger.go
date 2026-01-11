package logging

import (
	"sync"

	"go.opentelemetry.io/contrib/bridges/otelzap"
	"go.opentelemetry.io/otel/log/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger *zap.Logger
	once         sync.Once
)

// Init initializes the global logger with the provided zap logger.
// This should be called once at application startup.
// If called multiple times, only the first call takes effect.
func Init(logger *zap.Logger) {
	once.Do(func() {
		globalLogger = logger
	})
}

// NewLogger creates a new zap logger that writes JSON to stdout.
// If an OTLP LoggerProvider is configured, logs are also sent to OTLP.
func NewLogger() *zap.Logger {
	// JSON stdout core
	prodConfig := zap.NewProductionConfig()
	prodConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	stdoutLogger, _ := prodConfig.Build()
	cores := []zapcore.Core{stdoutLogger.Core()}

	// Add OTLP core if LoggerProvider is configured
	loggerProvider := global.GetLoggerProvider()
	if loggerProvider != nil {
		otelCore := otelzap.NewCore("github.com/carloruiz/compliance", otelzap.WithLoggerProvider(loggerProvider))
		cores = append(cores, otelCore)
	}

	return zap.New(zapcore.NewTee(cores...))
}

// logger returns the global logger, initializing a default production logger if needed.
func logger() *zap.Logger {
	if globalLogger == nil {
		l, _ := zap.NewProduction()
		globalLogger = l
	}
	return globalLogger
}

// Sync flushes any buffered log entries.
func Sync() error {
	return logger().Sync()
}

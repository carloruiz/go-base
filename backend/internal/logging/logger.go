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

// NewLogger creates a logger based on the provided options.
// If jsonLogging is true, returns a production logger; otherwise returns a local development logger.
func NewLogger(jsonLogging bool) *zap.Logger {
	if jsonLogging {
		return NewProductionLogger()
	}
	return NewLocalLogger()
}

// NewLocalLogger creates a simple development logger with human-readable console output.
// Use this for local development when OTEL is not configured.
func NewLocalLogger() *zap.Logger {
	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	cfg.EncoderConfig.ConsoleSeparator = " "
	cfg.EncoderConfig.EncodeCaller = callerWithSeparator
	logger, _ := cfg.Build(zap.AddCallerSkip(1))
	return logger
}

// callerWithSeparator encodes the caller and appends " |" for visual separation before the message.
func callerWithSeparator(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(caller.TrimmedPath() + " |")
}

// NewProductionLogger creates a zap logger that writes JSON to stdout.
// If an OTLP LoggerProvider is configured, logs are also sent to OTLP.
func NewProductionLogger() *zap.Logger {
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

	return zap.New(zapcore.NewTee(cores...), zap.AddCaller(), zap.AddCallerSkip(1))
}

// logger returns the global logger, initializing a default production logger if needed.
func logger() *zap.Logger {
	if globalLogger == nil {
		l, _ := zap.NewProduction(zap.AddCallerSkip(1))
		globalLogger = l
	}
	return globalLogger
}

// Sync flushes any buffered log entries.
func Sync() error {
	return logger().Sync()
}

package logging

import (
	"context"
	"fmt"
)

// Debugf logs a formatted debug message with fields from context.
func Debugf(ctx context.Context, format string, args ...any) {
	logger().With(Fields(ctx)...).Debug(fmt.Sprintf(format, args...))
}

// Infof logs a formatted info message with fields from context.
func Infof(ctx context.Context, format string, args ...any) {
	logger().With(Fields(ctx)...).Info(fmt.Sprintf(format, args...))
}

// Warnf logs a formatted warning message with fields from context.
func Warnf(ctx context.Context, format string, args ...any) {
	logger().With(Fields(ctx)...).Warn(fmt.Sprintf(format, args...))
}

// Errorf logs a formatted error message with fields from context.
func Errorf(ctx context.Context, format string, args ...any) {
	logger().With(Fields(ctx)...).Error(fmt.Sprintf(format, args...))
}

// Fatalf logs a formatted fatal message with fields from context and exits with code 1.
func Fatalf(ctx context.Context, format string, args ...any) {
	logger().With(Fields(ctx)...).Fatal(fmt.Sprintf(format, args...))
}

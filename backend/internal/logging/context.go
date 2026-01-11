package logging

import (
	"context"

	"go.uber.org/zap"
)

type ctxKey struct{}

// Fields returns the zap fields stored in the context.
// Returns nil if no fields are present.
func Fields(ctx context.Context) []zap.Field {
	fields, _ := ctx.Value(ctxKey{}).([]zap.Field)
	return fields
}

// WithFields returns a new context with the given zap fields appended.
// Existing fields in the context are copied, not modified.
// If a field with the same key already exists, the new field takes precedence.
func WithFields(ctx context.Context, fields ...zap.Field) context.Context {
	existing := Fields(ctx)

	// Build a set of new keys for quick lookup
	newKeys := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		newKeys[f.Key] = struct{}{}
	}

	// Copy existing fields, excluding any that will be overwritten
	newFields := make([]zap.Field, 0, len(existing)+len(fields))
	for _, f := range existing {
		if _, overwritten := newKeys[f.Key]; !overwritten {
			newFields = append(newFields, f)
		}
	}

	newFields = append(newFields, fields...)
	return context.WithValue(ctx, ctxKey{}, newFields)
}

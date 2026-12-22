package ctxmeta

import "context"

type traceIDKey struct{}

// WithTraceID stores a trace ID in context for loggers and downstream helpers.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey{}, traceID)
}

// TraceIDFrom returns a non-empty trace ID from context.
func TraceIDFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(traceIDKey{}).(string)
	return v, ok && v != ""
}

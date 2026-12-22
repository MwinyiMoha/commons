package ctxmeta

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTraceIDContextRoundTrip(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-123")
	traceID, ok := TraceIDFrom(ctx)
	require.True(t, ok)
	require.Equal(t, "trace-123", traceID)
}

func TestTraceIDFromEmpty(t *testing.T) {
	_, ok := TraceIDFrom(context.Background())
	require.False(t, ok)

	_, ok = TraceIDFrom(WithTraceID(context.Background(), ""))
	require.False(t, ok)
}

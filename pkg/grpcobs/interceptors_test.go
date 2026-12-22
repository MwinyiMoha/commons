package grpcobs

import (
	"context"
	"errors"
	"sort"
	"testing"

	"github.com/mwinyimoha/commons/pkg/ctxmeta"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc"
)

func TestTraceIDUnaryInterceptorStoresTraceID(t *testing.T) {
	provider := sdktrace.NewTracerProvider()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
		otel.SetTracerProvider(previous)
	})

	interceptor := TraceIDUnaryInterceptor(Config{InstrumentationName: "test/grpcobs"})

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}, func(ctx context.Context, req any) (any, error) {
		traceID, ok := ctxmeta.TraceIDFrom(ctx)
		require.True(t, ok)
		require.NotEmpty(t, traceID)
		return "ok", nil
	})

	require.NoError(t, err)
}

func TestPlatformMetricsUnaryInterceptorPassesThroughErrors(t *testing.T) {
	expectedErr := errors.New("boom")
	interceptor := PlatformMetricsUnaryInterceptor(Config{InstrumentationName: "test/grpcobs", MetricPrefix: "test"})

	resp, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}, func(ctx context.Context, req any) (any, error) {
		return nil, expectedErr
	})

	require.Nil(t, resp)
	require.ErrorIs(t, err, expectedErr)
}

func TestPlatformMetricsUnaryInterceptorUsesSharedMetricNames(t *testing.T) {
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(provider)
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
		otel.SetMeterProvider(previous)
	})

	interceptor := PlatformMetricsUnaryInterceptor(Config{
		InstrumentationName: "test/grpcobs",
		MetricPrefix:        "notification-service",
	})

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}, func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})
	require.NoError(t, err)

	_, err = interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}, func(ctx context.Context, req any) (any, error) {
		return nil, errors.New("boom")
	})
	require.Error(t, err)

	var metrics metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(context.Background(), &metrics))

	names := make([]string, 0)
	for _, scope := range metrics.ScopeMetrics {
		for _, metric := range scope.Metrics {
			names = append(names, metric.Name)
		}
	}
	sort.Strings(names)

	require.Equal(t, []string{
		"app.grpc.server.duration_ms",
		"app.grpc.server.errors_total",
		"app.grpc.server.requests_total",
	}, names)
	require.NotContains(t, names, "notification-service.grpc.server.requests_total")
}

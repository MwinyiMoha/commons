package grpcobs

import (
	"context"
	"time"

	"github.com/mwinyimoha/commons/pkg/ctxmeta"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

const defaultInstrumentationName = "github.com/mwinyimoha/commons/pkg/grpcobs"

// Config controls shared gRPC observability interceptors.
type Config struct {
	InstrumentationName string
	// MetricPrefix is deprecated for platform gRPC server metrics.
	//
	// Platform metrics intentionally use the shared app.grpc.server.*
	// namespace so services can be grouped by the OpenTelemetry resource
	// attribute service.name instead of embedding service names in metric names.
	MetricPrefix string
}

func (c Config) instrumentationName() string {
	if c.InstrumentationName != "" {
		return c.InstrumentationName
	}
	return defaultInstrumentationName
}

func (c Config) metricPrefix() string {
	return "app"
}

func TraceIDUnaryInterceptor(cfg Config) grpc.UnaryServerInterceptor {
	tracer := otel.Tracer(cfg.instrumentationName())
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx, span := tracer.Start(ctx, info.FullMethod)
		defer span.End()

		if sc := span.SpanContext(); sc.IsValid() {
			ctx = ctxmeta.WithTraceID(ctx, sc.TraceID().String())
		}

		resp, err := handler(ctx, req)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return resp, err
	}
}

func PlatformMetricsUnaryInterceptor(cfg Config) grpc.UnaryServerInterceptor {
	meter := otel.Meter(cfg.instrumentationName())
	prefix := cfg.metricPrefix()
	requests, _ := meter.Int64Counter(prefix+".grpc.server.requests_total", metric.WithDescription("Total gRPC unary requests handled by the service."))
	errorsCounter, _ := meter.Int64Counter(prefix+".grpc.server.errors_total", metric.WithDescription("Total gRPC unary requests that returned an error."))
	duration, _ := meter.Float64Histogram(prefix+".grpc.server.duration_ms", metric.WithDescription("gRPC unary request duration in milliseconds."), metric.WithUnit("ms"))

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		durationMS := float64(time.Since(start).Microseconds()) / 1000.0

		attrs := metric.WithAttributes(
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.method", info.FullMethod),
			attribute.String("rpc.grpc.status_code", status.Code(err).String()),
		)
		requests.Add(ctx, 1, attrs)
		duration.Record(ctx, durationMS, attrs)
		if err != nil {
			errorsCounter.Add(ctx, 1, attrs)
		}
		return resp, err
	}
}

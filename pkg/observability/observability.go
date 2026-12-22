package observability

import (
	"context"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

// Config contains shared app OpenTelemetry runtime settings.
type Config struct {
	ServiceName          string
	ServiceVersion       string
	Environment          string
	AppID                string
	ExporterOTLPEndpoint string
	TracesEndpoint       string
	MetricsEndpoint      string
	ExporterOTLPInsecure bool
	ExportTimeout        time.Duration
	MetricExportInterval time.Duration
}

type Providers struct {
	TracerProvider *trace.TracerProvider
	MeterProvider  *metric.MeterProvider
}

func Setup(ctx context.Context, cfg Config) (*Providers, error) {
	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.DeploymentEnvironmentName(cfg.Environment),
			attribute.String("app.id", cfg.AppID),
		),
	)
	if err != nil {
		return nil, err
	}

	tracerProvider, err := newTracerProvider(ctx, cfg, res)
	if err != nil {
		return nil, err
	}
	meterProvider, err := newMeterProvider(ctx, cfg, res)
	if err != nil {
		_ = tracerProvider.Shutdown(ctx)
		return nil, err
	}

	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	return &Providers{TracerProvider: tracerProvider, MeterProvider: meterProvider}, nil
}

func (p *Providers) Shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}
	var err error
	if p.MeterProvider != nil {
		err = p.MeterProvider.Shutdown(ctx)
	}
	if p.TracerProvider != nil {
		if tracerErr := p.TracerProvider.Shutdown(ctx); err == nil {
			err = tracerErr
		}
	}
	return err
}

func newTracerProvider(ctx context.Context, cfg Config, res *resource.Resource) (*trace.TracerProvider, error) {
	opts := []trace.TracerProviderOption{trace.WithResource(res)}
	if endpoint := tracesEndpoint(cfg); endpoint != "" {
		exporterOpts := []otlptracegrpc.Option{otlptracegrpc.WithEndpointURL(endpoint), otlptracegrpc.WithTimeout(timeoutOrDefault(cfg.ExportTimeout))}
		if cfg.ExporterOTLPInsecure || strings.HasPrefix(endpoint, "http://") {
			exporterOpts = append(exporterOpts, otlptracegrpc.WithInsecure())
		}
		exporter, err := otlptracegrpc.New(ctx, exporterOpts...)
		if err != nil {
			return nil, err
		}
		opts = append(opts, trace.WithBatcher(exporter))
	}
	return trace.NewTracerProvider(opts...), nil
}

func newMeterProvider(ctx context.Context, cfg Config, res *resource.Resource) (*metric.MeterProvider, error) {
	opts := []metric.Option{metric.WithResource(res)}
	if endpoint := metricsEndpoint(cfg); endpoint != "" {
		exporterOpts := []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpointURL(endpoint), otlpmetricgrpc.WithTimeout(timeoutOrDefault(cfg.ExportTimeout))}
		if cfg.ExporterOTLPInsecure || strings.HasPrefix(endpoint, "http://") {
			exporterOpts = append(exporterOpts, otlpmetricgrpc.WithInsecure())
		}
		exporter, err := otlpmetricgrpc.New(ctx, exporterOpts...)
		if err != nil {
			return nil, err
		}
		opts = append(opts, metric.WithReader(metric.NewPeriodicReader(exporter, metric.WithInterval(intervalOrDefault(cfg.MetricExportInterval)), metric.WithTimeout(timeoutOrDefault(cfg.ExportTimeout)))))
	}
	return metric.NewMeterProvider(opts...), nil
}

func tracesEndpoint(cfg Config) string {
	if cfg.TracesEndpoint != "" {
		return cfg.TracesEndpoint
	}
	return cfg.ExporterOTLPEndpoint
}

func metricsEndpoint(cfg Config) string {
	if cfg.MetricsEndpoint != "" {
		return cfg.MetricsEndpoint
	}
	return cfg.ExporterOTLPEndpoint
}

func timeoutOrDefault(timeout time.Duration) time.Duration {
	if timeout > 0 {
		return timeout
	}
	return 10 * time.Second
}

func intervalOrDefault(interval time.Duration) time.Duration {
	if interval > 0 {
		return interval
	}
	return time.Minute
}

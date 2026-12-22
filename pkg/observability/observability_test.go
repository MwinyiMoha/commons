package observability

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSetupWithoutExporterEndpoints(t *testing.T) {
	providers, err := Setup(context.Background(), Config{
		ServiceName:          "test-service",
		ServiceVersion:       "0.1.0",
		Environment:          "test",
		AppID:                "app-test",
		ExportTimeout:        time.Second,
		MetricExportInterval: time.Second,
	})

	require.NoError(t, err)
	require.NotNil(t, providers)
	require.NotNil(t, providers.TracerProvider)
	require.NotNil(t, providers.MeterProvider)
	require.NoError(t, providers.Shutdown(context.Background()))
}

func TestEndpointFallbacks(t *testing.T) {
	cfg := Config{ExporterOTLPEndpoint: "http://collector:4317"}
	require.Equal(t, "http://collector:4317", tracesEndpoint(cfg))
	require.Equal(t, "http://collector:4317", metricsEndpoint(cfg))

	cfg.TracesEndpoint = "http://traces:4317"
	cfg.MetricsEndpoint = "http://metrics:4317"
	require.Equal(t, "http://traces:4317", tracesEndpoint(cfg))
	require.Equal(t, "http://metrics:4317", metricsEndpoint(cfg))
}

package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func newTestLogger(t *testing.T, level string) (*Logger, *bytes.Buffer) {
	t.Helper()

	buf := &bytes.Buffer{}
	logger, err := NewWithWriters(level, buf, buf)
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}
	return logger, buf
}

func decodeSingleLogEntry(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var logEntry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("failed to parse log output: %v", err)
	}
	return logEntry
}

func TestNewValidLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error", "dpanic", "panic", "fatal"}

	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			logger, err := NewWithWriters(level, &bytes.Buffer{}, &bytes.Buffer{})
			if err != nil {
				t.Fatalf("New(%q) returned error: %v", level, err)
			}
			if logger == nil {
				t.Fatalf("New(%q) returned nil logger", level)
			}
			_ = logger.Sync()
		})
	}
}

func TestNewWithLevelInvalidLevel(t *testing.T) {
	_, err := NewWithLevel("invalid")
	if err == nil {
		t.Fatal("NewWithLevel(\"invalid\") should return error")
	}
}

func TestNewDefaultLevel(t *testing.T) {
	logger, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	if logger == nil {
		t.Fatalf("New() returned nil logger")
	}
	_ = logger.Sync()
}

func TestLoggerInfo(t *testing.T) {
	logger, buf := newTestLogger(t, "info")

	logger.Info("test message", String("key", "value"))

	logEntry := decodeSingleLogEntry(t, buf)

	if logEntry["msg"] != "test message" {
		t.Errorf("msg = %q, want %q", logEntry["msg"], "test message")
	}
	if logEntry["level"] != "info" {
		t.Errorf("level = %q, want %q", logEntry["level"], "info")
	}
	if logEntry["key"] != "value" {
		t.Errorf("key = %q, want %q", logEntry["key"], "value")
	}
}

func TestLoggerDebug(t *testing.T) {
	logger, buf := newTestLogger(t, "debug")

	logger.Debug("debug message")

	logEntry := decodeSingleLogEntry(t, buf)

	if logEntry["level"] != "debug" {
		t.Errorf("level = %q, want %q", logEntry["level"], "debug")
	}
}

func TestLoggerWarn(t *testing.T) {
	logger, buf := newTestLogger(t, "warn")

	logger.Warn("warning message")

	logEntry := decodeSingleLogEntry(t, buf)

	if logEntry["level"] != "warn" {
		t.Errorf("level = %q, want %q", logEntry["level"], "warn")
	}
}

func TestLoggerError(t *testing.T) {
	logger, buf := newTestLogger(t, "error")

	logger.Error("error message", ErrorField(context.DeadlineExceeded))

	logEntry := decodeSingleLogEntry(t, buf)

	if logEntry["level"] != "error" {
		t.Errorf("level = %q, want %q", logEntry["level"], "error")
	}
	if logEntry["error"] != "context deadline exceeded" {
		t.Errorf("error = %q, want %q", logEntry["error"], "context deadline exceeded")
	}
}

func TestLoggerWith(t *testing.T) {
	logger, buf := newTestLogger(t, "info")

	childLogger := logger.With(String("service", "test-service"))
	childLogger.Info("test message")

	logEntry := decodeSingleLogEntry(t, buf)

	if logEntry["service"] != "test-service" {
		t.Errorf("service = %q, want %q", logEntry["service"], "test-service")
	}
}

func TestWithLoggerFromContext(t *testing.T) {
	logger, buf := newTestLogger(t, "info")

	ctx := WithLogger(context.Background(), logger)

	retrieved := FromContext(ctx)
	if retrieved == nil {
		t.Fatal("FromContext returned nil")
	}

	retrieved.Info("from context")

	if buf.Len() == 0 {
		t.Error("expected log output from context logger")
	}
}

func TestFromContextNoLogger(t *testing.T) {
	ctx := context.Background()

	retrieved := FromContext(ctx)
	if retrieved != nil {
		t.Error("FromContext should return nil when no logger in context")
	}
}

func TestWithTraceIDTraceIDFromContext(t *testing.T) {
	traceID := "abc-123-xyz"
	ctx := WithTraceID(context.Background(), traceID)

	retrieved := TraceIDFromContext(ctx)
	if retrieved != traceID {
		t.Errorf("TraceIDFromContext = %q, want %q", retrieved, traceID)
	}
}

func TestTraceIDFromContextNoTraceID(t *testing.T) {
	ctx := context.Background()

	retrieved := TraceIDFromContext(ctx)
	if retrieved != "" {
		t.Errorf("TraceIDFromContext should return empty string, got %q", retrieved)
	}
}

func TestLoggerFromContextWithTraceID(t *testing.T) {
	logger, buf := newTestLogger(t, "info")

	ctx := WithLogger(context.Background(), logger)
	ctx = WithTraceID(ctx, "trace-123")

	enrichedLogger := LoggerFromContext(ctx)
	if enrichedLogger == nil {
		t.Fatal("LoggerFromContext returned nil")
	}

	enrichedLogger.Info("traced message")

	logEntry := decodeSingleLogEntry(t, buf)

	if logEntry["trace_id"] != "trace-123" {
		t.Errorf("trace_id = %q, want %q", logEntry["trace_id"], "trace-123")
	}
}

func TestLoggerFromContextWithoutTraceID(t *testing.T) {
	logger, buf := newTestLogger(t, "info")

	ctx := WithLogger(context.Background(), logger)

	retrieved := LoggerFromContext(ctx)
	if retrieved == nil {
		t.Fatal("LoggerFromContext returned nil")
	}

	retrieved.Info("no trace message")

	logEntry := decodeSingleLogEntry(t, buf)

	if _, exists := logEntry["trace_id"]; exists {
		t.Error("trace_id should not be present when not set in context")
	}
}

func TestLoggerFromContextNoLogger(t *testing.T) {
	ctx := context.Background()

	retrieved := LoggerFromContext(ctx)
	if retrieved != nil {
		t.Error("LoggerFromContext should return nil when no logger in context")
	}
}

func TestFieldConstructors(t *testing.T) {
	logger, buf := newTestLogger(t, "info")
	logger.Info(
		"field constructors",
		String("service", "billing"),
		Bool("healthy", true),
		Int("retries", 2),
		Any("attrs", map[string]string{"k": "v"}),
		ErrorField(errors.New("boom")),
	)

	logEntry := decodeSingleLogEntry(t, buf)
	if logEntry["service"] != "billing" {
		t.Errorf("service = %v, want billing", logEntry["service"])
	}
	if logEntry["healthy"] != true {
		t.Errorf("healthy = %v, want true", logEntry["healthy"])
	}
	if logEntry["retries"] != float64(2) {
		t.Errorf("retries = %v, want 2", logEntry["retries"])
	}
	if logEntry["error"] != "boom" {
		t.Errorf("error = %v, want boom", logEntry["error"])
	}
}

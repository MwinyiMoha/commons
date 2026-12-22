package logging

import (
	"io"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Field is a package-owned structured log field.
type Field struct {
	zapField zap.Field
}

// String builds a string field.
func String(key, value string) Field {
	return Field{zapField: zap.String(key, value)}
}

// Bool builds a bool field.
func Bool(key string, value bool) Field {
	return Field{zapField: zap.Bool(key, value)}
}

// Int builds an int field.
func Int(key string, value int) Field {
	return Field{zapField: zap.Int(key, value)}
}

// Any builds a generic field.
func Any(key string, value any) Field {
	return Field{zapField: zap.Any(key, value)}
}

// ErrorField builds an error field.
func ErrorField(err error) Field {
	return Field{zapField: zap.Error(err)}
}

// Logger wraps zap.Logger for structured JSON logging.
type Logger struct {
	zap *zap.Logger
}

// NewWithLevel creates a new Logger configured for production JSON output at the specified level.
// Valid levels: debug, info, warn, error, dpanic, panic, fatal
func NewWithLevel(level string) (*Logger, error) {
	return NewWithWriters(level, os.Stdout, os.Stderr)
}

// New creates a new Logger with the default production JSON output at info level.
func New() (*Logger, error) {
	return NewWithWriters("info", os.Stdout, os.Stderr)
}

// NewWithWriters creates a Logger and allows overriding outputs.
// This is useful for tests and custom sinks.
func NewWithWriters(level string, output, errOutput io.Writer) (*Logger, error) {
	lvl, err := zapcore.ParseLevel(level)
	if err != nil {
		return nil, err
	}

	if output == nil {
		output = io.Discard
	}
	if errOutput == nil {
		errOutput = io.Discard
	}

	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "timestamp"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(output),
		lvl,
	)

	zapLogger := zap.New(core, zap.AddCallerSkip(1), zap.ErrorOutput(zapcore.AddSync(errOutput)))

	return &Logger{zap: zapLogger}, nil
}

// With returns a new Logger with the given fields added to all log entries.
func (l *Logger) With(fields ...Field) *Logger {
	return &Logger{zap: l.zap.With(toZapFields(fields)...)}
}

// Debug logs a message at debug level.
func (l *Logger) Debug(msg string, fields ...Field) {
	l.zap.Debug(msg, toZapFields(fields)...)
}

// Info logs a message at info level.
func (l *Logger) Info(msg string, fields ...Field) {
	l.zap.Info(msg, toZapFields(fields)...)
}

// Warn logs a message at warn level.
func (l *Logger) Warn(msg string, fields ...Field) {
	l.zap.Warn(msg, toZapFields(fields)...)
}

// Error logs a message at error level.
func (l *Logger) Error(msg string, fields ...Field) {
	l.zap.Error(msg, toZapFields(fields)...)
}

// DPanic logs a message at dpanic level.
// In development, the logger panics after logging. In production, it logs at error level.
func (l *Logger) DPanic(msg string, fields ...Field) {
	l.zap.DPanic(msg, toZapFields(fields)...)
}

// Panic logs a message at panic level and then panics.
func (l *Logger) Panic(msg string, fields ...Field) {
	l.zap.Panic(msg, toZapFields(fields)...)
}

// Fatal logs a message at fatal level and then calls os.Exit(1).
func (l *Logger) Fatal(msg string, fields ...Field) {
	l.zap.Fatal(msg, toZapFields(fields)...)
}

// Sync flushes any buffered log entries.
func (l *Logger) Sync() error {
	return l.zap.Sync()
}

func toZapFields(fields []Field) []zap.Field {
	if len(fields) == 0 {
		return nil
	}

	zapFields := make([]zap.Field, 0, len(fields))
	for _, field := range fields {
		zapFields = append(zapFields, field.zapField)
	}
	return zapFields
}

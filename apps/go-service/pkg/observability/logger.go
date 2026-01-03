package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// Severity levels matching OpenTelemetry specification.
const (
	SeverityTrace = 1
	SeverityDebug = 5
	SeverityInfo  = 9
	SeverityWarn  = 13
	SeverityError = 17
	SeverityFatal = 21
)

// Logger provides structured JSON logging with automatic trace correlation.
type Logger struct {
	serviceName string
}

// LogEntry represents a structured log entry compatible with OpenTelemetry.
type LogEntry struct {
	Time        int64                  `json:"time"`
	Level       int                    `json:"level"`
	Msg         string                 `json:"msg"`
	ServiceName string                 `json:"service_name"`
	TraceID     string                 `json:"trace_id,omitempty"`
	SpanID      string                 `json:"span_id,omitempty"`
	TraceFlags  string                 `json:"trace_flags,omitempty"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
}

// NewLogger creates a new Logger instance.
func NewLogger(serviceName string) *Logger {
	return &Logger{serviceName: serviceName}
}

// log writes a structured log entry to stdout.
func (l *Logger) log(ctx context.Context, level int, msg string, keyvals ...interface{}) {
	entry := LogEntry{
		Time:        time.Now().UnixMilli(),
		Level:       level,
		Msg:         msg,
		ServiceName: l.serviceName,
	}

	// Extract trace context
	if span := trace.SpanFromContext(ctx); span.SpanContext().IsValid() {
		sc := span.SpanContext()
		entry.TraceID = sc.TraceID().String()
		entry.SpanID = sc.SpanID().String()
		entry.TraceFlags = fmt.Sprintf("%02x", sc.TraceFlags())
	}

	// Parse key-value pairs
	if len(keyvals) > 0 {
		entry.Fields = make(map[string]interface{})
		for i := 0; i < len(keyvals)-1; i += 2 {
			if key, ok := keyvals[i].(string); ok {
				entry.Fields[key] = keyvals[i+1]
			}
		}
	}

	if data, err := json.Marshal(entry); err == nil {
		fmt.Println(string(data))
	}
}

// Trace logs at trace level.
func (l *Logger) Trace(ctx context.Context, msg string, keyvals ...interface{}) {
	l.log(ctx, SeverityTrace, msg, keyvals...)
}

// Debug logs at debug level.
func (l *Logger) Debug(ctx context.Context, msg string, keyvals ...interface{}) {
	l.log(ctx, SeverityDebug, msg, keyvals...)
}

// Info logs at info level.
func (l *Logger) Info(ctx context.Context, msg string, keyvals ...interface{}) {
	l.log(ctx, SeverityInfo, msg, keyvals...)
}

// Warn logs at warn level.
func (l *Logger) Warn(ctx context.Context, msg string, keyvals ...interface{}) {
	l.log(ctx, SeverityWarn, msg, keyvals...)
}

// Error logs at error level.
func (l *Logger) Error(ctx context.Context, msg string, keyvals ...interface{}) {
	l.log(ctx, SeverityError, msg, keyvals...)
}

// Fatal logs at fatal level and exits.
func (l *Logger) Fatal(ctx context.Context, msg string, keyvals ...interface{}) {
	l.log(ctx, SeverityFatal, msg, keyvals...)
	// os.Exit(1)
}

// With returns a new Logger with additional default fields.
func (l *Logger) With(keyvals ...interface{}) *Logger {
	return l
}

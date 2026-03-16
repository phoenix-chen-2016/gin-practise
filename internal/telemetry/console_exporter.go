package telemetry

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/go-logfmt/logfmt"
	otellog "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

type consoleExporter struct {
	writer io.Writer
}

func newConsoleExporter() *consoleExporter {
	return &consoleExporter{writer: os.Stdout}
}

func (e *consoleExporter) Export(_ context.Context, records []sdklog.Record) error {
	for _, r := range records {
		enc := logfmt.NewEncoder(e.writer)

		_ = enc.EncodeKeyval("time", r.Timestamp().Format("2006-01-02T15:04:05.000Z07:00"))
		_ = enc.EncodeKeyval("level", r.Severity().String())
		_ = enc.EncodeKeyval("msg", r.Body().AsString())

		if traceID := r.TraceID(); traceID.IsValid() {
			_ = enc.EncodeKeyval("trace_id", traceID.String())
		}
		if spanID := r.SpanID(); spanID.IsValid() {
			_ = enc.EncodeKeyval("span_id", spanID.String())
		}

		r.WalkAttributes(func(kv otellog.KeyValue) bool {
			_ = enc.EncodeKeyval(string(kv.Key), valueToString(kv.Value))
			return true
		})

		_ = enc.EndRecord()
	}
	return nil
}

func (e *consoleExporter) Shutdown(_ context.Context) error   { return nil }
func (e *consoleExporter) ForceFlush(_ context.Context) error { return nil }

func valueToString(v otellog.Value) string {
	switch v.Kind() {
	case otellog.KindString:
		return v.AsString()
	case otellog.KindInt64:
		return fmt.Sprintf("%d", v.AsInt64())
	case otellog.KindFloat64:
		return fmt.Sprintf("%g", v.AsFloat64())
	case otellog.KindBool:
		return fmt.Sprintf("%t", v.AsBool())
	case otellog.KindBytes:
		return fmt.Sprintf("%x", v.AsBytes())
	default:
		return fmt.Sprintf("%v", v)
	}
}

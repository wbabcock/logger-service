//go:build windows

package logger

import (
	"fmt"
	"log/slog"
	"strings"

	"golang.org/x/sys/windows/svc/eventlog"
)

type eventLogWriter struct {
	writer *eventlog.Log
}

func openSystemWriter(serviceName string) (systemWriter, error) {
	writer, err := eventlog.Open(serviceName)
	if err != nil {
		return nil, nil
	}
	return &eventLogWriter{writer: writer}, nil
}

func (w *eventLogWriter) Write(p []byte) (int, error) {
	err := w.writer.Info(1, string(p))
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *eventLogWriter) WriteRecord(record slog.Record) error {
	msg := formatRecord(record)

	switch {
	case record.Level >= slog.LevelError:
		return w.writer.Error(1, msg)
	case record.Level >= slog.LevelWarn:
		return w.writer.Warning(1, msg)
	default:
		return w.writer.Info(1, msg)
	}
}

func (w *eventLogWriter) Close() error {
	return w.writer.Close()
}

func formatRecord(record slog.Record) string {

	var builder strings.Builder
	builder.WriteString(record.Message)
	record.Attrs(func(attr slog.Attr) bool {
		attr.Value = attr.Value.Resolve()
		if attr.Equal(slog.Attr{}) {
			return true
		}
		builder.WriteString(" ")
		switch attr.Value.Kind() {
		case slog.KindString:
			builder.WriteString(
				fmt.Sprintf("%s=%q", attr.Key, attr.Value.String()),
			)
		default:
			builder.WriteString(
				fmt.Sprintf("%s=%v", attr.Key, attr.Value.Any()),
			)
		}
		return true
	})
	return builder.String()

}

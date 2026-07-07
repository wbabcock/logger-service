//go:build windows

package logger

import (
	"log/slog"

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
	switch {
	case record.Level >= slog.LevelError:
		return w.writer.Error(1, record.Message)
	case record.Level >= slog.LevelWarn:
		return w.writer.Warning(1, record.Message)
	default:
		return w.writer.Info(1, record.Message)
	}
}

func (w *eventLogWriter) Close() error {
	return w.writer.Close()
}

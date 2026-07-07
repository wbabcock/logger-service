//go:build linux

package logger

import (
	"fmt"
	"log/slog"
	"log/syslog"
)

type syslogWriter struct {
	writer *syslog.Writer
}

func openSystemWriter(serviceName string) (systemWriter, error) {
	writer, err := syslog.New(syslog.LOG_INFO|syslog.LOG_USER, serviceName)
	if err != nil {
		return nil, nil
	}
	return &syslogWriter{writer: writer}, nil
}

func (w *syslogWriter) Write(p []byte) (int, error) {
	err := w.writer.Info(string(p))
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *syslogWriter) WriteRecord(record slog.Record) error {
	msg := fmt.Sprintf("%s %s", record.Level, record.Message)
	switch {
	case record.Level >= slog.LevelError:
		return w.writer.Err(msg)
	case record.Level >= slog.LevelWarn:
		return w.writer.Warning(msg)
	case record.Level <= slog.LevelDebug:
		return w.writer.Debug(msg)
	default:
		return w.writer.Info(msg)
	}
}

func (w *syslogWriter) Close() error {
	return w.writer.Close()
}

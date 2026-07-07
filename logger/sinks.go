package logger

import (
	"io"
	"log/slog"
	"os"
)

type systemWriter interface {
	io.WriteCloser
	WriteRecord(slog.Record) error
}

type recordWriter interface {
	WriteRecord(slog.Record) error
}

type multiSink struct {
	output  OutputTarget
	records []recordWriter
	closers []io.Closer
}

func (s *multiSink) Write(p []byte) (int, error) {
	return writeLevel(s.output, slog.LevelInfo, p)
}

func (s *multiSink) WriteLevel(level slog.Level, p []byte) (int, error) {
	return writeLevel(s.output, level, p)
}

func (s *multiSink) WriteRecord(record slog.Record) error {
	for _, writer := range s.records {
		if err := writer.WriteRecord(record); err != nil {
			return err
		}
	}
	return nil
}

func (s *multiSink) Close() error {
	var firstErr error
	for _, closer := range s.closers {
		if err := closer.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func buildSinks(output OutputTarget, systemTarget SystemTarget, serviceName string) (io.Writer, io.Closer, error) {
	sink := &multiSink{output: output}
	if sink.output == "" {
		sink.output = OutputSplit
	}

	switch output {
	case OutputStdout, OutputStderr, OutputSplit, "":
	default:
		sink.output = OutputSplit
	}

	if systemTarget != SystemDisabled {
		systemLog, err := openSystemWriter(serviceName)
		if err != nil {
			return nil, nil, err
		}
		if systemLog != nil {
			sink.records = append(sink.records, systemLog)
			sink.closers = append(sink.closers, systemLog)
		}
	}

	return sink, sink, nil
}

func writeLevel(output OutputTarget, level slog.Level, p []byte) (int, error) {
	switch output {
	case OutputStdout:
		return os.Stdout.Write(p)
	case OutputStderr:
		return os.Stderr.Write(p)
	case OutputSplit, "":
		if level >= slog.LevelError {
			return os.Stderr.Write(p)
		}
		return os.Stdout.Write(p)
	default:
		return os.Stdout.Write(p)
	}
}

package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
)

type SlogRoutingHandler struct {
	output OutputTarget
	json   bool
	opts   *slog.HandlerOptions
	stdout slog.Handler
	stderr slog.Handler
	system recordWriter
}

func NewSlogRoutingHandler(out io.Writer, json bool, opts *slog.HandlerOptions) slog.Handler {
	output := OutputSplit
	var system recordWriter
	if sink, ok := out.(*multiSink); ok {
		output = sink.output
		system = sink
	}

	return newSlogRoutingHandler(output, system, json, opts)
}

func newSlogRoutingHandler(output OutputTarget, system recordWriter, json bool, opts *slog.HandlerOptions) slog.Handler {
	if output == "" {
		output = OutputSplit
	}

	h := &SlogRoutingHandler{
		output: output,
		json:   json,
		opts:   opts,
		system: system,
	}

	if json {
		h.stdout = slog.NewJSONHandler(os.Stdout, opts)
		h.stderr = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		h.stdout = slog.NewTextHandler(os.Stdout, opts)
		h.stderr = slog.NewTextHandler(os.Stderr, opts)
	}

	return h
}

func (h *SlogRoutingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.stdout.Enabled(ctx, level)
}

func (h *SlogRoutingHandler) Handle(ctx context.Context, record slog.Record) error {
	if h.system != nil {
		if err := h.system.WriteRecord(record); err != nil {
			return err
		}
	}

	switch h.output {
	case OutputStdout:
		return h.stdout.Handle(ctx, record)
	case OutputStderr:
		return h.stderr.Handle(ctx, record)
	case OutputSplit, "":
		if record.Level >= slog.LevelError {
			return h.stderr.Handle(ctx, record)
		}
		return h.stdout.Handle(ctx, record)
	default:
		return h.stdout.Handle(ctx, record)
	}
}

func (h *SlogRoutingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.stdout = h.stdout.WithAttrs(attrs)
	next.stderr = h.stderr.WithAttrs(attrs)
	return &next
}

func (h *SlogRoutingHandler) WithGroup(name string) slog.Handler {
	next := *h
	next.stdout = h.stdout.WithGroup(name)
	next.stderr = h.stderr.WithGroup(name)
	return &next
}

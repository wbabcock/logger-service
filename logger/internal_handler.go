package logger

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type InternalHandlerOptions struct {
	Level     slog.Leveler
	AddSource bool
	UseColor  bool
	Theme     TerminalTheme
	attrs     []slog.Attr
	groups    []string
}

type InternalHandler struct {
	mu   *sync.Mutex
	out  io.Writer
	opts InternalHandlerOptions
}

func NewInternalHandler(out io.Writer, opts InternalHandlerOptions) *InternalHandler {
	if opts.Level == nil {
		opts.Level = slog.LevelInfo
	}
	if opts.Theme == "" {
		opts.Theme = ThemeDark
	}
	return &InternalHandler{
		mu:   &sync.Mutex{},
		out:  out,
		opts: opts,
	}
}

func (h *InternalHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

func (h *InternalHandler) Handle(_ context.Context, record slog.Record) error {
	var buf bytes.Buffer

	levelText := strings.ToUpper(record.Level.String())
	if h.opts.UseColor {
		levelText = h.colorForLevel(record.Level) + levelText + ansiReset
	}

	fmt.Fprintf(&buf, "%s %-5s %s", record.Time.Format(time.RFC3339), levelText, record.Message)

	if h.opts.AddSource && record.PC != 0 {
		if frame, ok := runtime.CallersFrames([]uintptr{record.PC}).Next(); ok {
			fmt.Fprintf(&buf, " source=%s:%d", filepath.Base(frame.File), frame.Line)
		}
	}

	for _, attr := range h.opts.attrs {
		appendAttr(&buf, h.opts.groups, attr)
	}

	record.Attrs(func(attr slog.Attr) bool {
		appendAttr(&buf, h.opts.groups, attr)
		return true
	})

	buf.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()

	if rw, ok := h.out.(recordWriter); ok {
		if err := rw.WriteRecord(record); err != nil {
			return err
		}
	}

	_, err := writeLevelFromWriter(h.out, record.Level, buf.Bytes())
	return err
}

func (h *InternalHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := h.clone()
	next.opts.attrs = append(next.opts.attrs, attrs...)
	return next
}

func (h *InternalHandler) WithGroup(name string) slog.Handler {
	next := h.clone()
	if name != "" {
		next.opts.groups = append(next.opts.groups, name)
	}
	return next
}

func (h *InternalHandler) clone() *InternalHandler {
	next := *h
	next.opts.attrs = append([]slog.Attr{}, h.opts.attrs...)
	next.opts.groups = append([]string{}, h.opts.groups...)
	return &next
}

func (h *InternalHandler) colorForLevel(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		if h.opts.Theme == ThemeLight {
			return ansiRed
		}
		return ansiBrightRed
	case level >= slog.LevelWarn:
		if h.opts.Theme == ThemeLight {
			return ansiYellow
		}
		return ansiBrightYellow
	case level <= slog.LevelDebug:
		return ansiCyan
	default:
		return ansiGreen
	}
}

func appendAttr(buf *bytes.Buffer, groups []string, attr slog.Attr) {
	attr.Value = attr.Value.Resolve()
	if attr.Equal(slog.Attr{}) {
		return
	}

	key := attr.Key
	if len(groups) > 0 {
		key = strings.Join(append(append([]string{}, groups...), key), ".")
	}

	switch attr.Value.Kind() {
	case slog.KindString:
		fmt.Fprintf(buf, " %s=%q", key, attr.Value.String())
	default:
		fmt.Fprintf(buf, " %s=%s", key, attr.Value)
	}
}

func writeLevelFromWriter(writer io.Writer, level slog.Level, p []byte) (int, error) {
	if sink, ok := writer.(*multiSink); ok {
		return sink.WriteLevel(level, p)
	}
	return writer.Write(p)
}

const (
	ansiReset        = "\x1b[0m"
	ansiRed          = "\x1b[31m"
	ansiBrightRed    = "\x1b[91m"
	ansiYellow       = "\x1b[33m"
	ansiBrightYellow = "\x1b[93m"
	ansiCyan         = "\x1b[36m"
	ansiGreen        = "\x1b[32m"
)

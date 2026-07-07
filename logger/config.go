package logger

import (
	"io"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"strings"
)

type Mode string

const (
	ModeSlog     Mode = "slog"
	ModeInternal Mode = "internal"
)

type OutputTarget string

const (
	OutputStdout OutputTarget = "stdout"
	OutputStderr OutputTarget = "stderr"
	OutputSplit  OutputTarget = "split"
)

type TerminalTheme string

const (
	ThemeAuto  TerminalTheme = "auto"
	ThemeDark  TerminalTheme = "dark"
	ThemeLight TerminalTheme = "light"
)

type SystemTarget string

const (
	SystemAuto     SystemTarget = "auto"
	SystemDisabled SystemTarget = "disabled"
)

type SlogConfig struct {
	Level       slog.Leveler
	Output      OutputTarget
	FormatJSON  bool
	AddSource   bool
	SystemLog   SystemTarget
	ServiceName string
}

type InternalConfig struct {
	Level       slog.Leveler
	Output      OutputTarget
	AddSource   bool
	UseColor    bool
	Theme       TerminalTheme
	SystemLog   SystemTarget
	ServiceName string
}

type Logger struct {
	*slog.Logger
	system io.Closer
}

func NewFromSlogConfig(cfg SlogConfig) (*Logger, error) {
	if cfg.Level == nil {
		cfg.Level = slog.LevelInfo
	}
	if cfg.Output == "" {
		cfg.Output = OutputSplit
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "logger-service"
	}

	sink, closer, err := buildSinks(cfg.Output, cfg.SystemLog, cfg.ServiceName)
	if err != nil {
		return nil, err
	}

	opts := &slog.HandlerOptions{
		AddSource: cfg.AddSource,
		Level:     cfg.Level,
	}

	handler := NewSlogRoutingHandler(sink, cfg.FormatJSON, opts)

	return &Logger{Logger: slog.New(handler), system: closer}, nil
}

func NewInternal(cfg InternalConfig) (*Logger, error) {
	if cfg.Level == nil {
		cfg.Level = slog.LevelInfo
	}
	if cfg.Output == "" {
		cfg.Output = OutputSplit
	}
	if cfg.Theme == "" {
		cfg.Theme = ThemeAuto
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "logger-service"
	}

	sink, closer, err := buildSinks(cfg.Output, cfg.SystemLog, cfg.ServiceName)
	if err != nil {
		return nil, err
	}

	handler := NewInternalHandler(sink, InternalHandlerOptions{
		Level:     cfg.Level,
		AddSource: cfg.AddSource,
		UseColor:  cfg.UseColor,
		Theme:     ResolveTerminalTheme(cfg.Theme),
	})

	return &Logger{Logger: slog.New(handler), system: closer}, nil
}

func (l *Logger) Close() error {
	if l == nil || l.system == nil {
		return nil
	}
	return l.system.Close()
}

func ResolveTerminalTheme(theme TerminalTheme) TerminalTheme {
	switch theme {
	case ThemeDark, ThemeLight:
		return theme
	}

	colorFGBG := os.Getenv("COLORFGBG")
	parts := strings.Split(colorFGBG, ";")
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		bg, err := strconv.Atoi(last)
		if err == nil {
			if bg >= 0 && bg <= 6 {
				return ThemeDark
			}
			if bg >= 7 && bg <= 15 {
				return ThemeLight
			}
		}
	}

	if strings.Contains(strings.ToLower(os.Getenv("TERM")), "light") {
		return ThemeLight
	}

	return ThemeDark
}

func PlatformSystemLogName() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows Event Viewer"
	case "linux":
		return "system log visible from journalctl on systemd hosts"
	case "darwin":
		return "macOS unified log, not /var/log/system.log"
	default:
		return runtime.GOOS + " system log"
	}
}

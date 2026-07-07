package main

import (
	"flag"
	"log/slog"
	"os"
	"strings"

	"github.com/wbabcock/logger-service/logger"
)

func main() {
	mode := flag.String("mode", "internal", "logger mode: internal or slog")
	level := flag.String("level", "debug", "minimum level: debug, info, warn, error")
	output := flag.String("output", "split", "output: stdout, stderr, split")
	format := flag.String("format", "text", "slog mode format: text or json")
	color := flag.Bool("color", true, "enable ANSI terminal colors for internal mode")
	theme := flag.String("theme", "auto", "terminal theme: auto, dark, light")
	systemLog := flag.Bool("system-log", true, "also write to the platform system log")
	source := flag.Bool("source", false, "include source file and line")
	service := flag.String("service", "logger-example", "service name for system logging")
	flag.Parse()

	levelValue := parseLevel(*level)
	systemTarget := logger.SystemAuto
	if !*systemLog {
		systemTarget = logger.SystemDisabled
	}

	var log *logger.Logger
	var err error

	switch strings.ToLower(*mode) {
	case "slog":
		log, err = logger.NewFromSlogConfig(logger.SlogConfig{
			Level:       levelValue,
			Output:      logger.OutputTarget(*output),
			FormatJSON:  strings.EqualFold(*format, "json"),
			AddSource:   *source,
			SystemLog:   systemTarget,
			ServiceName: *service,
		})
	default:
		log, err = logger.NewInternal(logger.InternalConfig{
			Level:       levelValue,
			Output:      logger.OutputTarget(*output),
			AddSource:   *source,
			UseColor:    *color,
			Theme:       logger.TerminalTheme(*theme),
			SystemLog:   systemTarget,
			ServiceName: *service,
		})
	}

	if err != nil {
		slog.Error("failed to create logger", "error", err)
		os.Exit(1)
	}
	defer log.Close()

	log.Debug("debug details for operators", "mode", *mode, "system", logger.PlatformSystemLogName())
	log.Info("service started", "port", 8080, "env", "local")
	log.Warn("configuration is using a fallback value", "key", "CACHE_URL")
	log.Error("request failed", "method", "GET", "path", "/example", "status", 500)
}

func parseLevel(value string) slog.Level {
	switch strings.ToLower(value) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

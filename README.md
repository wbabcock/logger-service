# Logger Service

A small Go logger service with two setup paths:

- `logger.NewFromSlogConfig` uses the standard library `log/slog` text or JSON handlers.
- `logger.NewInternal` uses the built-in terminal formatter with ANSI colors and dark/light theme handling.

Both paths can write to stdout, stderr, or split output by severity. When system logging is enabled, records are also sent to the platform log:

- Linux: syslog, which is visible through `journalctl` on systemd hosts.
- macOS: unified logging through `os_log`, visible in Console and `/usr/bin/log`.
  These records are not appended to `/var/log/system.log`; current macOS routes normal app messages through the unified log store instead.
- Windows: Event Viewer through `golang.org/x/sys/windows/svc/eventlog` when the event source exists.

## Example App

Run the internal colored logger:

```sh
go run ./cmd/example -mode=internal -theme=auto -color=true
```

Run with the standard `slog` JSON handler:

```sh
go run ./cmd/example -mode=slog -format=json
```

Run without platform system logging:

```sh
go run ./cmd/example -system-log=false
```

Verify macOS system logging:

```sh
go run ./cmd/example/main.go --service="test"
/usr/bin/log show --last 2m --info --debug --style compact --predicate 'subsystem == "test"'
```

In Console, search for `subsystem:test` or `service started`, and enable Info/Debug messages from the Action menu if you want to see records below warnings and errors.
Do not use `/var/log/system.log` as the verification target on macOS.

## Config Options

The example app exposes these flags:

```text
-mode        internal or slog
-level       debug, info, warn, error
-output      stdout, stderr, split
-format      text or json; used by slog mode
-color       enable ANSI colors; used by internal mode
-theme       auto, dark, light; used by internal mode
-system-log  enable platform system logging
-source      include source file and line
-service     service/source name for platform logging
```

## Library Usage

```go
log, err := logger.NewInternal(logger.InternalConfig{
	Level:       slog.LevelDebug,
	Output:      logger.OutputSplit,
	UseColor:    true,
	Theme:       logger.ThemeAuto,
	SystemLog:   logger.SystemAuto,
	ServiceName: "my-service",
})
if err != nil {
	panic(err)
}
defer log.Close()

log.Info("service started", "port", 8080)
log.Error("request failed", "status", 500)
```

```go
log, err := logger.NewFromSlogConfig(logger.SlogConfig{
	Level:       slog.LevelInfo,
	Output:      logger.OutputSplit,
	FormatJSON:  true,
	SystemLog:   logger.SystemAuto,
	ServiceName: "my-service",
})
```

//go:build darwin

package logger

import (
	"bytes"
	"fmt"
	"log/slog"
	"unsafe"
)

/*
#cgo LDFLAGS: -framework OSLog
#include <os/log.h>
#include <stdlib.h>

static os_log_t logger_open(const char *subsystem) {
	return os_log_create(subsystem, "application");
}

static void logger_write(os_log_t logger, int level, const char *message) {
	os_log_type_t type = OS_LOG_TYPE_INFO;
	if (level >= 8) {
		type = OS_LOG_TYPE_ERROR;
	} else if (level >= 4) {
		type = OS_LOG_TYPE_DEFAULT;
	} else if (level <= -4) {
		type = OS_LOG_TYPE_DEBUG;
	}
	os_log_with_type(logger, type, "%{public}s", message);
}
*/
import "C"

type syslogWriter struct {
	logger C.os_log_t
}

func openSystemWriter(serviceName string) (systemWriter, error) {
	subsystem := C.CString(serviceName)
	defer C.free(unsafe.Pointer(subsystem))

	return &syslogWriter{logger: C.logger_open(subsystem)}, nil
}

func (w *syslogWriter) Write(p []byte) (int, error) {
	w.write(slog.LevelInfo, string(bytes.TrimSpace(p)))
	return len(p), nil
}

func (w *syslogWriter) WriteRecord(record slog.Record) error {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%s %s", record.Level, record.Message)
	record.Attrs(func(attr slog.Attr) bool {
		appendAttr(&buf, nil, attr)
		return true
	})
	w.write(record.Level, buf.String())
	return nil
}

func (w *syslogWriter) write(level slog.Level, msg string) {
	cmsg := C.CString(msg)
	defer C.free(unsafe.Pointer(cmsg))

	C.logger_write(w.logger, C.int(level), cmsg)
}

func (w *syslogWriter) Close() error {
	return nil
}

//go:build !linux && !darwin && !windows

package logger

func openSystemWriter(serviceName string) (systemWriter, error) {
	return nil, nil
}

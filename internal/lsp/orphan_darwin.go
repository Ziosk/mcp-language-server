//go:build darwin

package lsp

import (
	"os"
	"syscall"
)

func isProcessAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = proc.Signal(syscall.Signal(0))
	return err == nil
}

func isProcessAliveAndNamed(pid int, name string) bool {
	// macOS has no /proc; rely on isProcessAlive only. PID reuse risk is acceptable
	// since Job Object/Pdeathsig prevents new orphans.
	return isProcessAlive(pid)
}

func killProcess(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = proc.Signal(syscall.SIGTERM)
	return err == nil
}

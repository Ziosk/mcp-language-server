//go:build windows

package lsp

import (
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

const stillActive = 259

func isProcessAlive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var exitCode uint32
	err = windows.GetExitCodeProcess(h, &exitCode)
	if err != nil {
		return false
	}
	return exitCode == stillActive
}

func isProcessAliveAndNamed(pid int, name string) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var exitCode uint32
	if err := windows.GetExitCodeProcess(h, &exitCode); err != nil {
		return false
	}
	if exitCode != stillActive {
		return false
	}
	buf := make([]uint16, syscall.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return false
	}
	exePath := syscall.UTF16ToString(buf[:size])
	base := filepath.Base(exePath)
	if base == name || base == name+".exe" {
		return true
	}
	return false
}

func killProcess(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	err = windows.TerminateProcess(h, 1)
	return err == nil
}

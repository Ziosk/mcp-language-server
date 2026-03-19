//go:build !windows && !linux && !darwin

package lsp

func isProcessAlive(pid int) bool {
	return false
}

func isProcessAliveAndNamed(pid int, name string) bool {
	return false
}

func killProcess(pid int) bool {
	return false
}

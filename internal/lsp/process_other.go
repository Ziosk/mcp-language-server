//go:build !windows && !linux

package lsp

import (
	"io"
	"os/exec"
)

func configureChildProcess(cmd *exec.Cmd) {
	// No pre-start configuration on macOS/other; ppid polling handles parent death.
}

func linkChildProcess(cmd *exec.Cmd) (io.Closer, error) {
	return nil, nil
}

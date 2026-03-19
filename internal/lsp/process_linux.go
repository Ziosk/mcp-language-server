//go:build linux

package lsp

import (
	"io"
	"os/exec"
	"syscall"
)

func configureChildProcess(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGTERM
}

func linkChildProcess(cmd *exec.Cmd) (io.Closer, error) {
	// Linux uses Pdeathsig; no post-start linkage needed.
	return nil, nil
}

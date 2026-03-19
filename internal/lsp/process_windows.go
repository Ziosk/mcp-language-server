//go:build windows

package lsp

import (
	"io"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

func configureChildProcess(cmd *exec.Cmd) {
	// No pre-start configuration needed on Windows; Job Object is set up after Start.
}

func linkChildProcess(cmd *exec.Cmd) (io.Closer, error) {
	if cmd.Process == nil {
		return nil, nil
	}
	pid := cmd.Process.Pid

	jobHandle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}

	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	_, err = windows.SetInformationJobObject(
		jobHandle,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		windows.CloseHandle(jobHandle)
		return nil, err
	}

	processHandle, err := windows.OpenProcess(
		windows.PROCESS_TERMINATE|windows.PROCESS_SET_QUOTA|windows.PROCESS_QUERY_LIMITED_INFORMATION,
		false,
		uint32(pid),
	)
	if err != nil {
		windows.CloseHandle(jobHandle)
		return nil, err
	}
	defer windows.CloseHandle(processHandle)

	if err := windows.AssignProcessToJobObject(jobHandle, processHandle); err != nil {
		windows.CloseHandle(jobHandle)
		return nil, err
	}

	return &jobHandleCloser{handle: jobHandle}, nil
}

type jobHandleCloser struct {
	handle windows.Handle
}

func (c *jobHandleCloser) Close() error {
	if c.handle != 0 {
		err := windows.CloseHandle(c.handle)
		c.handle = 0
		return err
	}
	return nil
}

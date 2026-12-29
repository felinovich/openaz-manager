// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package deploy

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

type controlProceso struct {
	mu        sync.Mutex
	cmd       *exec.Cmd
	job       windows.Handle
	vinculado bool
	cerrado   bool
}

func prepararControlProceso(cmd *exec.Cmd) (*controlProceso, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("crear Job Object: %w", err)
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(
		job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		windows.CloseHandle(job)
		return nil, fmt.Errorf("configurar Job Object: %w", err)
	}
	return &controlProceso{cmd: cmd, job: job}, nil
}

func (c *controlProceso) Vincular(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return os.ErrProcessDone
	}
	proceso, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid),
	)
	if err != nil {
		return fmt.Errorf("abrir proceso compilador: %w", err)
	}
	defer windows.CloseHandle(proceso)
	if err := windows.AssignProcessToJobObject(c.job, proceso); err != nil {
		return fmt.Errorf("asignar proceso a Job Object: %w", err)
	}
	c.mu.Lock()
	c.vinculado = true
	c.mu.Unlock()
	return nil
}

func (c *controlProceso) Cancelar() error {
	c.mu.Lock()
	job, vinculado, cerrado := c.job, c.vinculado, c.cerrado
	cmd := c.cmd
	c.mu.Unlock()
	if cerrado {
		return os.ErrProcessDone
	}
	if vinculado {
		if err := windows.TerminateJobObject(job, 1); err != nil {
			return err
		}
		return nil
	}
	if cmd != nil && cmd.Process != nil {
		return cmd.Process.Kill()
	}
	return os.ErrProcessDone
}

func (c *controlProceso) Cerrar() {
	c.mu.Lock()
	if c.cerrado {
		c.mu.Unlock()
		return
	}
	c.cerrado = true
	job := c.job
	c.mu.Unlock()
	_ = windows.CloseHandle(job)
}

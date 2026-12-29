// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package deploy

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type controlProceso struct {
	cmd *exec.Cmd
}

func prepararControlProceso(cmd *exec.Cmd) (*controlProceso, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 5 * time.Second
	return &controlProceso{cmd: cmd}, nil
}

func (c *controlProceso) Vincular(*exec.Cmd) error { return nil }

func (c *controlProceso) Cancelar() error {
	if c.cmd == nil || c.cmd.Process == nil {
		return os.ErrProcessDone
	}
	err := syscall.Kill(-c.cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

func (c *controlProceso) Cerrar() {}

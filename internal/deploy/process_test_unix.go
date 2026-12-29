// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package deploy

import "syscall"

func procesoActivo(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

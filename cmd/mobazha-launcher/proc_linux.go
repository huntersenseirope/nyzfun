// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build linux && desktop

package main

import (
	"os/exec"
	"syscall"
)

func setDetachedProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build windows && desktop

package main

import "os/exec"

func setDetachedProcAttr(cmd *exec.Cmd) {
	// Windows tray is built with -H windowsgui; no detach needed.
}

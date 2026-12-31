//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func hideCmdWindow(cmd *exec.Cmd) {
	// No-op on non-Windows platforms.
}

func openAppWindow(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

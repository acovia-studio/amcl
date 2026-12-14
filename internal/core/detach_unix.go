//go:build unix

package core

import (
	"os/exec"
	"syscall"
)

// detach puts the game in its own session so closing the launcher or its
// terminal does not send SIGHUP/SIGINT to Minecraft.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

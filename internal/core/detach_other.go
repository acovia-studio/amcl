//go:build !unix

package core

import "os/exec"

func detach(cmd *exec.Cmd) {}

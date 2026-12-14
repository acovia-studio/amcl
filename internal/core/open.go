package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// OpenFolder reveals a directory in the platform file manager. It only
// targets an existing local directory.
func OpenFolder(dir string) error {
	if dir == "" {
		return fmt.Errorf("directory is empty")
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory: %s", absolute)
	}
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("explorer", absolute)
	case "darwin":
		command = exec.Command("open", absolute)
	default:
		command = exec.Command("xdg-open", absolute)
	}
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

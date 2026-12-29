//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func hideWindow(c *exec.Cmd) *exec.Cmd { return c }

func isAdminCLI() bool {
	return os.Geteuid() == 0
}

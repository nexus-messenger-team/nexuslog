//go:build !unix

package source

import "os/exec"

func configureProcess(cmd *exec.Cmd) {}

//go:build unix

package starter_test

import (
	"os"
	"os/exec"
	"testing"
)

func shutdownInterrupt(_ *testing.T, cmd *exec.Cmd) func() error {
	return func() error { return cmd.Process.Signal(os.Interrupt) }
}

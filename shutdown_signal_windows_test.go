package starter_test

import (
	"os/exec"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func shutdownInterrupt(t *testing.T, cmd *exec.Cmd) func() error {
	t.Helper()
	if _, err := windows.GetConsoleCP(); err != nil {
		kernel := windows.NewLazySystemDLL("kernel32.dll")
		if result, _, err := kernel.NewProc("AllocConsole").Call(); result == 0 {
			t.Fatalf("allocate console for shutdown test: %v", err)
		}
		t.Cleanup(func() {
			if result, _, err := kernel.NewProc("FreeConsole").Call(); result == 0 {
				t.Errorf("release shutdown test console: %v", err)
			}
		})
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	return func() error {
		return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(cmd.Process.Pid))
	}
}

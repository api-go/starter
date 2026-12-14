package starter

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

var startupSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}

func isReloadSignal(os.Signal) bool { return false }

func isUserSignal(os.Signal) bool { return false }

func configureBackgroundProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
}

func isProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	state, err := windows.WaitForSingleObject(handle, 0)
	return err == nil && state == uint32(windows.WAIT_TIMEOUT)
}

func stopProcess(pid int) {
	handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(pid))
	if err == nil {
		defer windows.CloseHandle(handle)
		err = windows.TerminateProcess(handle, 1)
	}
	if err == nil {
		state, waitErr := windows.WaitForSingleObject(handle, 15000)
		err = waitErr
		if err == nil && state != windows.WAIT_OBJECT_0 {
			err = fmt.Errorf("timed out waiting for process %d to exit", pid)
		}
	}
	if err != nil {
		getStarterLogger().Error(fmt.Sprintf("[starter] failed to stop %s (PID %d): %v", appName, pid, err))
		return
	}
	removePid()
	getStarterLogger().Info(fmt.Sprintf("[starter] %s stopped", appName))
}

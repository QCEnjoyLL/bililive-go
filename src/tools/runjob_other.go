//go:build !windows

package tools

import (
	"os/exec"
	"syscall"
)

// runWithKillOnCloseAndGetPID 在非 Windows 平台上以独立进程组启动命令，并在进程启动后通过回调传递 PID，
// 确保后续 killProcessTree 调用 Kill(-pid, SIGKILL) 时可完整清理子进程树。
func runWithKillOnCloseAndGetPID(cmd *exec.Cmd, onPID func(pid int)) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true

	// Start the process first so we can get its PID
	if err := cmd.Start(); err != nil {
		return err
	}

	// 回调通知 PID
	if onPID != nil && cmd.Process != nil {
		onPID(cmd.Process.Pid)
	}

	// Wait until process exits
	return cmd.Wait()
}

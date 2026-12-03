package stream

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// TestWatchdogKillsTheGroupWhenItsPipeCloses stands in for a tinkerdown that
// dies: closing the pipe's write end is all the kernel does for a killed
// process. The command's shell stays up as the parent of sleep, so killing
// only the shell would leave the sleep behind.
func TestWatchdogKillsTheGroupWhenItsPipeCloses(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "sleep 1000; :")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	group := cmd.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-group, syscall.SIGKILL) })

	w, hold, err := startWatchdog(group)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Process.Kill(); _ = w.Wait() })

	// The sleep is a child of the shell; give the shell a moment to fork it.
	time.Sleep(200 * time.Millisecond)
	if err := syscall.Kill(-group, 0); err != nil {
		t.Fatalf("group %d is gone before the pipe closed: %v", group, err)
	}

	hold.Close()
	// Reap the shell, so only a surviving sleep keeps the group alive. A
	// watchdog that fails to kill would leave Wait blocked, so bound it.
	reaped := make(chan struct{})
	go func() { _ = cmd.Wait(); close(reaped) }()
	select {
	case <-reaped:
	case <-time.After(5 * time.Second):
		t.Fatalf("the shell of group %d is still running 5s after the pipe closed", group)
	}

	deadline := time.Now().Add(5 * time.Second)
	for syscall.Kill(-group, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("process group %d still has a process 5s after the pipe closed", group)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestWatchGroupReleaseLeavesTheGroupAlone covers the normal path: stopping
// the watchdog must not kill anything.
func TestWatchGroupReleaseLeavesTheGroupAlone(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "sleep 1000; :")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	group := cmd.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-group, syscall.SIGKILL); _ = cmd.Wait() })

	watchGroup(cmd)()

	time.Sleep(300 * time.Millisecond)
	if err := syscall.Kill(-group, 0); err != nil {
		t.Fatalf("releasing the watchdog killed group %d: %v", group, err)
	}
}

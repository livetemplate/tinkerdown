//go:build !ci

package tinkerdown_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestServeStopsStreamCommandsWhenItExits serves a page whose stream source
// records its PID and then stays up, opens it in the browser so the source
// starts, then stops serve alone, with SIGINT and with SIGKILL. Each source
// runs in its own process group, so nothing else stops it: once serve is
// gone, the source process must be gone too. Before the fix, a killed serve
// left its sources running forever.
func TestServeStopsStreamCommandsWhenItExits(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGKILL} {
		t.Run(sig.String(), func(t *testing.T) { testServeStopsStreamCommands(t, sig) })
	}
}

func testServeStopsStreamCommands(t *testing.T, sig syscall.Signal) {
	bin := buildTinkerdown(t, t.TempDir())
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(cwdPage), 0o644); err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(dir, "source.pid")

	chrome, cleanup := SetupDockerChrome(t, 90*time.Second)
	defer cleanup()

	port, err := getFreePort()
	if err != nil {
		t.Fatal(err)
	}
	serverLog := &syncBuffer{}
	cmd := exec.Command(bin, "serve", dir, "--allow-exec", "--port", fmt.Sprint(port),
		"--", "sh", "-c", "echo $$ > "+pidFile+"; echo source-started; exec sleep 1000")
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = serverLog, serverLog
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	sourcePID := 0
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if sourcePID > 0 {
			_ = syscall.Kill(-sourcePID, syscall.SIGKILL)
		}
		if t.Failed() {
			t.Logf("server log:\n%s", serverLog.String())
		}
	})
	url := fmt.Sprintf("http://localhost:%d", port)
	WaitForServer(t, url, 20*time.Second)

	ctx := chrome.Context
	if err := chromedp.Run(ctx,
		chromedp.Navigate(ConvertURLForDockerChrome(url)),
		chromedp.WaitVisible(`[data-testid="log"]`, chromedp.ByQuery),
		waitForDOM(`document.querySelector('[data-testid="log"]').textContent.includes("source-started")`, 15*time.Second),
	); err != nil {
		t.Fatalf("source never started: %v", err)
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	sourcePID, err = strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}

	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatalf("serve did not exit within 20s of %s", sig)
	}

	deadline := time.Now().Add(5 * time.Second)
	for processRunning(sourcePID) {
		if time.Now().After(deadline) {
			t.Fatalf("source process %d still running 5s after serve exited (state %q)", sourcePID, procState(sourcePID))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// processRunning reports whether pid is still executing. Signal 0 alone can't
// tell: it also succeeds for a zombie, a process that has exited and waits for
// its parent to reap it. A killed serve orphans its source, and the source's
// new parent (init, or a CI runner acting as subreaper) may take its time. An
// exited process holds no resources, so a zombie counts as stopped.
func processRunning(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	return procState(pid) != "Z"
}

// procState returns the one-letter process state from /proc/<pid>/stat, or ""
// where /proc doesn't exist or the process is gone. The state follows the
// command name, which is in parentheses and may itself contain parentheses.
func procState(pid int) string {
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return ""
	}
	i := strings.LastIndexByte(string(raw), ')')
	fields := strings.Fields(string(raw[i+1:]))
	if i < 0 || len(fields) == 0 {
		return ""
	}
	return fields[0]
}

package stream

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const (
	minBackoff = time.Second
	maxBackoff = 30 * time.Second
	// healthyRun is how long a command must run before its backoff resets.
	healthyRun = 30 * time.Second
)

// runCmd runs spec.Cmd under /bin/sh -c until ctx ends, publishing each
// stdout and stderr line, and restarts it with backoff when it exits unless
// spec.Restart is "never".
func runCmd(ctx context.Context, spec InputSpec, b *Buffer) {
	backoff := minBackoff
	for {
		started := time.Now()
		err := runOnce(ctx, spec, b)
		if ctx.Err() != nil {
			return
		}
		status := "exited"
		if err != nil {
			status = err.Error()
		}
		if spec.Restart == "never" {
			// A manual run is expected to end; only a failure is news.
			if !spec.Manual || err != nil {
				b.system(ctx, "warn", "process "+status)
			}
			return
		}
		if time.Since(started) >= healthyRun {
			backoff = minBackoff
		}
		b.system(ctx, "warn", fmt.Sprintf("process %s, restarting in %s", status, backoff))
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

// shellCmd builds spec.Cmd under /bin/sh -c, in its own process group, so
// ending ctx kills the whole pipeline, not only sh.
func shellCmd(ctx context.Context, spec InputSpec) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", spec.Cmd)
	cmd.Dir = spec.Dir
	cmd.Env = os.Environ()
	for k, v := range spec.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	dieWithParent(cmd.SysProcAttr)
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

// watchGroup starts a watchdog that kills a started command's whole process
// group when tinkerdown dies, however it dies. The returned func stops the
// watchdog; call it once the command has been waited for.
//
// dieWithParent only reaches the shell. A shell that forks its command, as
// dash does for every command and any shell does for a pipeline, leaves that
// command running when the shell is killed. And a SIGKILLed tinkerdown never
// gets to run cmd.Cancel.
//
// The watchdog is a second shell blocked reading a pipe whose only write end
// this process holds. The kernel closes that end when tinkerdown exits, the
// read returns, and the watchdog kills the group. It runs in its own group so
// a terminal's Ctrl-C doesn't take it out before tinkerdown has shut down.
func watchGroup(cmd *exec.Cmd) (release func()) {
	// The source's shell leads its group (Setpgid), so its pid is the group id.
	w, hold, err := startWatchdog(cmd.Process.Pid)
	if err != nil {
		log.Printf("stream: no watchdog for process group %d, its command may outlive a killed serve: %v", cmd.Process.Pid, err)
		return func() {}
	}
	return func() {
		// Kill before closing the pipe: once the command is reaped its group
		// id can be reused, and the watchdog must not fire at a stranger.
		_ = w.Process.Kill()
		hold.Close()
		_ = w.Wait()
	}
}

// startWatchdog starts the shell that kills process group pgid once hold, the
// pipe's only write end, is closed.
//
// The kill is spelled "-s KILL --": dash rejects "kill -KILL -- -pgid" with
// "Illegal number", and bash accepts both.
func startWatchdog(pgid int) (w *exec.Cmd, hold *os.File, err error) {
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	defer pr.Close()
	w = exec.Command("/bin/sh", "-c", `read _; kill -s KILL -- "-$1" 2>/dev/null`, "sh", strconv.Itoa(pgid))
	w.Stdin = pr
	w.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := w.Start(); err != nil {
		pw.Close()
		return nil, nil, err
	}
	return w, pw, nil
}

func runOnce(ctx context.Context, spec InputSpec, b *Buffer) error {
	cmd := shellCmd(ctx, spec)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer watchGroup(cmd)()

	var wg sync.WaitGroup
	wg.Go(func() { pump(ctx, stdout, spec, "stdout", b) })
	wg.Go(func() { pump(ctx, stderr, spec, "stderr", b) })
	wg.Wait() // both pipes hit EOF before Wait closes them
	return cmd.Wait()
}

// pump copies r into a line splitter and publishes each read's lines as one
// batch, so a burst costs one lock and one wake-up.
func pump(ctx context.Context, r io.Reader, spec InputSpec, stream string, b *Buffer) {
	var batch []Row
	split := &lineSplitter{max: spec.LineMax, emit: func(line string, truncated bool) {
		batch = append(batch, spec.row(line, truncated, b.hub.now()))
	}}
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		split.Write(buf[:n])
		if err != nil {
			split.Flush()
		}
		b.hub.publish(ctx, b, stream, batch...)
		batch = batch[:0]
		if err != nil {
			return
		}
	}
}

// listRun is what one run of a list input printed.
type listRun struct {
	lines     []string // stdout, one entry per line, at most spec.Buffer of them; never nil
	truncated []bool   // whether each line was cut at spec.LineMax
	stderr    string   // the end of stderr, at most MaxCollected bytes
	err       error    // why the command failed; nil when it exited 0
	spec      InputSpec
	now       time.Time // when the run ended, the time of its rows
}

// rows parses the run's lines. settle calls it only for a run that changed
// the list, since most runs print what the last one did.
func (r listRun) rows() []Row {
	out := make([]Row, len(r.lines))
	for i, line := range r.lines {
		out[i] = r.spec.row(line, r.truncated[i], r.now)
	}
	return out
}

// runList runs a list input's command until ctx ends: once, then again
// spec.Every after each run exits, or with the hub's WatchDir when a file
// there changes, and at once after RerunLists. settle shows each run.
func runList(ctx context.Context, spec InputSpec, b *Buffer) {
	var shown []string
	watching := false
	timer := time.NewTimer(spec.Every)
	defer timer.Stop()
	for first := true; ; first = false {
		run := collectRun(ctx, spec, b.hub.now)
		if ctx.Err() != nil {
			return
		}
		shown = b.settle(ctx, run, shown)
		if first && b.hub.WatchDir != "" {
			// After the first run, so the page's first rows don't wait for
			// the walk over a large folder.
			stop, err := b.hub.watchFiles()
			if err != nil {
				log.Printf("[stream] %s: can't watch %s, so it runs every %s instead: %v", spec.Name, b.hub.WatchDir, spec.Every, err)
			} else {
				defer stop()
				watching = true
				// One more run catches a change made during the walk, which
				// no event reports.
				select {
				case b.kick <- struct{}{}:
				default:
				}
			}
		}
		var tick <-chan time.Time
		if !watching {
			timer.Reset(spec.Every) // since Go 1.23, Reset drops a value not yet read
			tick = timer.C
		}
		select {
		case <-ctx.Done():
			return
		case <-b.kick: // RerunLists, from a click or the watch
			timer.Stop()
		case <-tick:
		}
	}
}

// ListRunTimeout stops a list input's run that hasn't exited, such as a
// command waiting on a lock, so the list goes on running and says why.
var ListRunTimeout = 30 * time.Second

// collectRun runs spec.Cmd once and gathers what it printed.
func collectRun(ctx context.Context, spec InputSpec, now func() time.Time) listRun {
	run := listRun{lines: []string{}, spec: spec}
	split := &lineSplitter{max: spec.LineMax, emit: func(line string, truncated bool) {
		if len(run.lines) < spec.Buffer {
			run.lines = append(run.lines, line)
			run.truncated = append(run.truncated, truncated)
		}
	}}
	stderr := &tailWriter{max: MaxCollected}
	runCtx, cancel := context.WithTimeout(ctx, ListRunTimeout)
	defer cancel()
	cmd := shellCmd(runCtx, spec)
	cmd.Stdout, cmd.Stderr = split, stderr
	if run.err = cmd.Start(); run.err == nil {
		release := watchGroup(cmd)
		run.err = cmd.Wait()
		release()
	}
	if runCtx.Err() == context.DeadlineExceeded && ctx.Err() == nil {
		run.err = fmt.Errorf("stopped after %s without exiting", ListRunTimeout)
	}
	split.Flush()
	run.stderr, run.now = string(stderr.buf), now()
	return run
}

// tailWriter keeps the last max bytes written to it, where a command prints
// why it failed.
type tailWriter struct {
	max int
	buf []byte
}

func (w *tailWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	if over := len(w.buf) - w.max; over > 0 {
		w.buf = w.buf[over:]
	}
	return len(p), nil
}

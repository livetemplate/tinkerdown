package stream

import "syscall"

// dieWithParent has the kernel kill a stream command's shell when tinkerdown
// dies, however it dies. Each command runs in its own process group, so a
// tinkerdown that is SIGKILLed or crashes never gets to stop it, and the
// command would run on forever.
//
// Pdeathsig fires when the OS thread that started the process exits. The Go
// runtime keeps its threads unless a goroutine that called LockOSThread
// returns, which this package never does.
func dieWithParent(attr *syscall.SysProcAttr) {
	attr.Pdeathsig = syscall.SIGKILL
}

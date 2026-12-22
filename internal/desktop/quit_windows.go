//go:build windows

package desktop

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/kumoSleeping/iridium/internal/cmdline"
)

// stopDesktopRuntime ends the runtime and its local server when the window's user chooses Quit.
// Closing the window keeps them running as before; only an explicit quit owns this cleanup.
// The logon task stays registered, and agent holders remain untouched so an active turn is not cut.
func stopDesktopRuntime() {
	r, ok := RuntimeRecord()
	if !ok || r.Kind != "runtime" || r.PID == 0 || r.PID == os.Getpid() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// End the scheduled instance first: killing it outright can trigger the task's failure
	// restart. The task itself stays ready for the next launch or logon.
	_ = cmdline.Background(exec.CommandContext(ctx, "schtasks.exe", "/End", "/TN", "iridium")).Run()
	cancel()
	waitGone(r.PID, 500*time.Millisecond)
	if runtimeProcess(r.PID, r.Since) {
		killRecorded(r.PID, r.Exe)
	}
	if r.ServerPID > 0 && r.ServerPID != r.PID && alive(r.ServerPID) {
		killRecorded(r.ServerPID, r.Exe)
	}
	waitGone(r.PID, 2*time.Second)
	waitGone(r.ServerPID, 2*time.Second)
	removeDeadRecord(r.PID)
	removeDeadRecord(r.ServerPID)
}

func waitGone(pid int, limit time.Duration) {
	if pid <= 0 {
		return
	}
	for end := time.Now().Add(limit); alive(pid) && time.Now().Before(end); {
		time.Sleep(25 * time.Millisecond)
	}
}

// killRecorded kills only a process whose image is still the executable named by the runtime
// record. A PID reused after the runtime wrote its record is left alone.
func killRecorded(pid int, exe string) {
	if pid <= 0 || pid == os.Getpid() {
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return
	}
	image := windows.UTF16ToString(buf[:n])
	if exe != "" && !strings.EqualFold(filepath.Clean(image), filepath.Clean(exe)) {
		return
	}
	_ = windows.TerminateProcess(h, 0)
	_, _ = windows.WaitForSingleObject(h, 2000)
}

func removeDeadRecord(pid int) {
	if pid <= 0 || alive(pid) {
		return
	}
	if d, err := runDir(); err == nil {
		_ = os.Remove(filepath.Join(d, strconv.Itoa(pid)+".json"))
	}
}

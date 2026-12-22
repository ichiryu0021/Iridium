//go:build windows

package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// shellExecuteInfo mirrors SHELLEXECUTEINFOW. ShellExecuteExW is used instead of
// ShellExecuteW because a machine-wide replacement has to wait for the elevated helper and learn
// whether it actually succeeded.
type shellExecuteInfo struct {
	size          uint32
	mask          uint32
	hwnd          windows.Handle
	verb          *uint16
	file          *uint16
	parameters    *uint16
	directory     *uint16
	show          int32
	instApp       windows.Handle
	idList        uintptr
	class         *uint16
	classKey      windows.Handle
	hotKey        uint32
	iconOrMonitor windows.Handle
	process       windows.Handle
}

const seeMaskNoCloseProcess = 0x00000040

var procShellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// replaceElevated starts the downloaded new Iridium binary with UAC (runas) and lets that helper
// copy itself over exe. The old server keeps running its mapped image until its normal restart
// callback hands the sockets to the new binary, so no agent holder is touched here.
func replaceElevated(ctx context.Context, exe, bin, version string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !managedAllUsers(exe) {
		return errors.New("not a machine-wide Iridium installation")
	}
	if !filepath.IsAbs(bin) {
		return errors.New("the staged Iridium binary is not an absolute path")
	}
	if _, err := os.Stat(bin); err != nil {
		return err
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(bin)
	if err != nil {
		return err
	}
	params, err := windows.UTF16PtrFromString(`replace-install --target "` + exe + `" --version "` + version + `"`)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(exe))
	if err != nil {
		return err
	}
	info := shellExecuteInfo{
		mask:       seeMaskNoCloseProcess,
		verb:       verb,
		file:       file,
		parameters: params,
		directory:  dir,
		show:       windows.SW_SHOWNORMAL,
	}
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return fmt.Errorf("starting the elevated updater: %w", callErr)
	}
	if info.process == 0 {
		return errors.New("the elevated updater did not start")
	}
	defer windows.CloseHandle(info.process)
	// Waiting includes the time the user needs for the UAC prompt.
	wait, err := windows.WaitForSingleObject(info.process, 5*60*1000)
	if err != nil {
		return err
	}
	if wait != windows.WAIT_OBJECT_0 {
		return errors.New("the elevated updater did not finish")
	}
	var code uint32
	if err := windows.GetExitCodeProcess(info.process, &code); err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("the elevated updater failed with exit code %d", code)
	}
	return nil
}

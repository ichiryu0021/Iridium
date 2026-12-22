//go:build windows

package update

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ReplaceMain is the elevated half of a machine-wide update. It runs from the verified,
// newly-downloaded binary in the user's cache, copies itself into the installed program's
// directory and atomically swaps it in. Only a setup installation whose persisted scope is all
// users may be a target.
func ReplaceMain(args []string) int {
	fs := flag.NewFlagSet("replace-install", flag.ContinueOnError)
	target := fs.String("target", "", "iridium.exe to replace")
	version := fs.String("version", "", "installed version for Apps & Features")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *target == "" || *version == "" {
		fmt.Fprintln(os.Stderr, "usage: iridium replace-install --target <path> --version <version>")
		return 2
	}
	if err := replaceInstalledBinary(*target, *version); err != nil {
		fmt.Fprintln(os.Stderr, "iridium replace-install:", err)
		return 1
	}
	return 0
}

func replaceInstalledBinary(target, version string) error {
	target, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	target = filepath.Clean(target)
	if !strings.EqualFold(filepath.Base(target), "iridium.exe") || !managedAllUsers(target) {
		return errors.New("the target is not an all-users Iridium setup installation")
	}
	if st, err := os.Stat(target); err != nil || !st.Mode().IsRegular() {
		return fmt.Errorf("the installed Iridium binary is missing at %s", target)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	in, err := os.Open(self)
	if err != nil {
		return err
	}
	defer in.Close()
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".iridium-update-helper-*.exe")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	_, err = io.Copy(tmp, in)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	// Windows allows a running program to be renamed, not overwritten. Holders and the current
	// server keep the old image mapped to the old name; the new path is ready for the restart.
	old := target + ".old." + strconv.FormatInt(time.Now().UnixNano(), 10)
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Rename(old, target)
		return err
	}
	_ = os.Remove(old)
	return writeInstalledVersion(target, version)
}

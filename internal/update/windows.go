package update

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// managedAllUsers reports whether exe belongs to a Windows setup installation whose persisted
// scope is all users. Its program directory needs an elevated replace helper.
func managedAllUsers(exe string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), ".iridium-setup"))
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(b)), "scope=all")
}

// updateCache is the writable per-user staging directory for a machine-wide installation.
func updateCache() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	d = filepath.Join(d, "Iridium", "cache", "update")
	if err := os.MkdirAll(d, 0o700); err != nil {
		return "", err
	}
	return d, nil
}

// Package apppath names Iridium's per-user directories.
//
// On Windows the application root stays under LOCALAPPDATA\Iridium for compatibility. Program
// files live elsewhere (the installer chooses), so the root is only data and caches. Add-ons put
// their caches under its cache directory instead of loose, less identifiable locations.
package apppath

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

var ErrNotWindows = errors.New("Windows application paths are only defined on Windows")

// tempDir is a test seam for the legacy per-user TEMP location.
var tempDir = os.TempDir

// Root is the Windows per-user Iridium directory, %LOCALAPPDATA%\Iridium. It is data, never the
// installed program.
func Root() (string, error) {
	if runtime.GOOS != "windows" {
		return "", ErrNotWindows
	}
	local := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(local) {
		return "", errors.New("LOCALAPPDATA must be an absolute path")
	}
	return filepath.Join(local, "Iridium"), nil
}

// Cache is the root for caches Iridium itself writes. Other systems keep their existing cache
// conventions.
func Cache() (string, error) {
	if runtime.GOOS == "windows" {
		root, err := Root()
		if err != nil {
			return "", err
		}
		return filepath.Join(root, "cache"), nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "iridium"), nil
}

// ShadowBase is the root of the read/edit shadows used by the file passthrough tools. The final
// path component stays "ir-shadow": transcript readers identify shadows by that name.
func ShadowBase() (string, error) {
	if runtime.GOOS == "windows" {
		cache, err := Cache()
		if err != nil {
			return "", err
		}
		return filepath.Join(cache, "ir-shadow"), nil
	}
	return filepath.Join(os.TempDir(), "ir-shadow"), nil
}

// ComputerUseBase is the root of the session caches of the Computer Use module.
func ComputerUseBase() (string, error) {
	if runtime.GOOS == "windows" {
		cache, err := Cache()
		if err != nil {
			return "", err
		}
		return filepath.Join(cache, "computer-use"), nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "ir-cu"), nil
}

// AdoptLegacy moves caches written by earlier Windows builds to their canonical places. It is
// best effort: a cache in use is recreated at the new location on the next start instead.
func AdoptLegacy() {
	if runtime.GOOS != "windows" {
		return
	}
	local := os.Getenv("LOCALAPPDATA")
	if cache, err := Cache(); err == nil {
		adopt(filepath.Join(local, "ir-cu"), filepath.Join(cache, "computer-use"))
		adopt(filepath.Join(tempDir(), "ir-shadow"), filepath.Join(cache, "ir-shadow"))
	}
}

func adopt(old, next string) {
	if _, err := os.Lstat(old); err != nil {
		return
	}
	if _, err := os.Lstat(next); err == nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(next), 0o700); err != nil {
		return
	}
	// Leave a cache that is in use where it is. The uninstaller removes the legacy location;
	// the new process already writes to next.
	_ = os.Rename(old, next)
}

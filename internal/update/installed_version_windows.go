//go:build windows

package update

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// innoUninstallKey is the per-AppId key Inno Setup writes. Its DisplayVersion is what Windows
// Settings › Apps shows; replacing iridium.exe edits does not update it by itself.
const innoUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\{6D3D6F87-4E62-4C34-A2A2-6CF0C7D87E31}_is1`

// writeInstalledVersion refreshes DisplayVersion after an in-app update. Machine-wide installs
// are updated by the elevated helper (hence HKLM); per-user installs use HKCU. Installations not
// managed by Inno keep their existing legacy behavior.
func writeInstalledVersion(exe, version string) error {
	if version == "" {
		return nil
	}
	marker, err := os.ReadFile(filepath.Join(filepath.Dir(exe), ".iridium-setup"))
	if err != nil {
		return nil
	}
	root := registry.CURRENT_USER
	if strings.Contains(strings.ToLower(string(marker)), "scope=all") {
		root = registry.LOCAL_MACHINE
	}
	k, err := registry.OpenKey(root, innoUninstallKey, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("installed-apps entry for Iridium was not found")
		}
		return err
	}
	defer k.Close()
	return k.SetStringValue("DisplayVersion", version)
}

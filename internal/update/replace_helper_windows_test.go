//go:build windows

package update

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceInstalledBinaryOnlyAllUsersSetup(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "iridium.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, ".iridium-setup")
	if err := os.WriteFile(marker, []byte("scope=user\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := replaceInstalledBinary(target, ""); err == nil {
		t.Fatal("a per-user installation was replaced by the elevated helper")
	}
	if body, _ := os.ReadFile(target); string(body) != "old" {
		t.Fatal("the rejected target changed")
	}

	if err := os.WriteFile(marker, []byte("scope=all\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := replaceInstalledBinary(target, ""); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(self)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size() != want.Size() {
		t.Fatalf("replacement size %d, want %d", got.Size(), want.Size())
	}
	if olds, _ := filepath.Glob(target + ".old.*"); len(olds) != 0 {
		t.Fatalf("swap left %v", olds)
	}
}

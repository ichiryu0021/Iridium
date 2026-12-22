package apppath

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWindowsCachePaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows paths")
	}
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(local, "Iridium"); root != want {
		t.Fatalf("root = %q, want %q", root, want)
	}
	for _, tc := range []struct {
		name string
		got  func() (string, error)
		want string
	}{
		{"cache", Cache, filepath.Join(root, "cache")},
		{"shadow", ShadowBase, filepath.Join(root, "cache", "ir-shadow")},
		{"computer use", ComputerUseBase, filepath.Join(root, "cache", "computer-use")},
	} {
		if got, err := tc.got(); err != nil || got != tc.want {
			t.Errorf("%s = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}

func TestAdoptLegacyCaches(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows paths")
	}
	local, temp := t.TempDir(), t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("TEMP", temp)
	wasTemp := tempDir
	tempDir = func() string { return temp }
	t.Cleanup(func() { tempDir = wasTemp })
	root := filepath.Join(local, "Iridium")
	files := map[string]string{
		filepath.Join(local, "ir-cu", "default", "state.json"): "cu",
		filepath.Join(temp, "ir-shadow", "abc", "trace.jsonl"): "shadow",
	}
	for p, body := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	AdoptLegacy()
	for old := range files {
		if _, err := os.Lstat(old); !os.IsNotExist(err) {
			t.Errorf("legacy cache remains at %s: %v", old, err)
		}
	}
	for _, p := range []string{
		filepath.Join(root, "cache", "computer-use", "default", "state.json"),
		filepath.Join(root, "cache", "ir-shadow", "abc", "trace.jsonl"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("migrated cache missing at %s: %v", p, err)
		}
	}
}

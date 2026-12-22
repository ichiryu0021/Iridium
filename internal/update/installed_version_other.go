//go:build !windows

package update

func writeInstalledVersion(string, string) error { return nil }

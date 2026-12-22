//go:build !windows

package desktop

// On Unix the runtime is a user service managed by the system; the window does not end it.
func stopDesktopRuntime() {}

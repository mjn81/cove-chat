//go:build !darwin || !cgo

package main

// installTerminateHook is macOS only: other platforms have no Dock-style terminate request.
func installTerminateHook(*App) {}

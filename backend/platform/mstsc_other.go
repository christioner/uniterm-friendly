//go:build !windows

package platform

import "fmt"

// LaunchMstsc is unavailable off Windows: mstsc.exe does not exist there.
func LaunchMstsc(opts MstscOptions) error {
	return fmt.Errorf("launching mstsc is only supported on Windows")
}

// WorkArea is only meaningful on Windows; off Windows it reports zero so
// callers fall back to their fixed default size.
func WorkArea() (int, int) {
	return 0, 0
}

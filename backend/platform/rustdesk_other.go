//go:build !windows

package platform

import "fmt"

func ReadLocalRustDeskConfig() (RustDeskLocalConfig, error) {
	return RustDeskLocalConfig{}, fmt.Errorf("RustDesk local configuration import is only supported on Windows")
}

func LaunchRustDesk(opts RustDeskOptions) error {
	return fmt.Errorf("launching RustDesk is only supported on Windows")
}

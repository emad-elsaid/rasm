//go:build !arm64

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

// Available reports that the Android native call bridge requires ARM64.
func Available() bool {
	return false
}

func openLoader() (uintptr, error) {
	return 0, ErrNoVulkan
}

func loaderSymbol(uintptr, string) (uintptr, error) {
	return 0, ErrNoVulkan
}

func closeLoader(uintptr) {}

func registerFunc(any, uintptr) {
	panic(ErrNoVulkan)
}

func registerCommand(_ *api, dst any, p uintptr) {
	registerFunc(dst, p)
}

func debugCallbackAddress(any) uintptr {
	return 0
}

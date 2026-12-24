//go:build linux && !js && !(android && arm64)

// SPDX-License-Identifier: GPL-3.0-or-later

// A cheap availability probe: the Vulkan loader loads.

package vulkan

import (
	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/dl"
)

// Available reports whether libvulkan.so.1 loads.
func Available() bool {
	return dl.Available("libvulkan.so.1")
}

func openLoader() (uintptr, error) {
	return purego.Dlopen("libvulkan.so.1", purego.RTLD_NOW)
}

func loaderSymbol(lib uintptr, name string) (uintptr, error) {
	return purego.Dlsym(lib, name)
}

func closeLoader(lib uintptr) {
	_ = purego.Dlclose(lib)
}

func registerFunc(dst any, p uintptr) {
	purego.RegisterFunc(dst, p)
}

func debugCallbackAddress(callback any) uintptr {
	return purego.NewCallback(callback)
}

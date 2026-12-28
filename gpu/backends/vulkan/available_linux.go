//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

// A cheap availability probe: the Vulkan loader loads.

package vulkan

import (
	"runtime"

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

// Each device records commands serially, so its integer-only calls can reuse argument storage.
func registerCommand(a *api, dst any, p uintptr) {
	if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
		switch dst {
		case &a.cmdDraw:
			var args [5]uintptr

			a.cmdDraw = func(cmd uint64, count, instances, first, base uint32) {
				args = [5]uintptr{uintptr(cmd), uintptr(count), uintptr(instances), uintptr(first), uintptr(base)}
				_, _, _ = purego.SyscallN(p, args[:]...)
			}

			return
		case &a.cmdBindPipeline:
			var args [3]uintptr

			a.cmdBindPipeline = func(cmd uint64, point uint32, pipeline uint64) {
				args = [3]uintptr{uintptr(cmd), uintptr(point), uintptr(pipeline)}
				_, _, _ = purego.SyscallN(p, args[:]...)
			}

			return
		}
	}

	registerFunc(dst, p)
}

func debugCallbackAddress(callback any) uintptr {
	return purego.NewCallback(callback)
}

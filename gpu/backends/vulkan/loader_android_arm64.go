// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"sync"
	"syscall"
)

//go:cgo_import_dynamic vk_dlopen dlopen "libdl.so"
//go:cgo_import_dynamic vk_dlsym dlsym "libdl.so"
//go:cgo_import_dynamic vk_dlclose dlclose "libdl.so"
//go:cgo_import_dynamic vk_pthread_create pthread_create "libc.so"
//go:cgo_import_dynamic vk_calloc calloc "libc.so"

// The bootstrap allocates one mailbox for the lifetime of the NativeActivity
// process. Only the calling goroutine touches mu, never the driver thread.
type driverQueue struct {
	Pending uint32 // Futex word at offset zero, shared with the driver assembly.
	mu      sync.Mutex
	words   [11]uintptr
}

// Available reports whether the Android Vulkan loader opens.
func Available() bool {
	lib, err := openLoader()
	if err != nil {
		return false
	}

	closeLoader(lib)

	return true
}

func openLoader() (uintptr, error) {
	if driverMailbox() == nil {
		return 0, ErrNoVulkan
	}

	var open func(*byte, uint32) uintptr

	registerFunc(&open, openAddress())

	name, _ := syscall.BytePtrFromString("libvulkan.so")

	lib := open(name, 2) // RTLD_NOW
	if lib == 0 {
		return 0, ErrNoVulkan
	}

	return lib, nil
}

func loaderSymbol(lib uintptr, name string) (uintptr, error) {
	s, err := syscall.BytePtrFromString(name)
	if err != nil {
		return 0, err
	}

	var symbol func(uintptr, *byte) uintptr

	registerFunc(&symbol, symbolAddress())

	return symbol(lib, s), nil
}

func closeLoader(lib uintptr) {
	callNative(closeAddress(), lib)
}

func registerCommand(_ *api, dst any, p uintptr) {
	registerFunc(dst, p)
}

// Native threads cannot call back into the cgo-free Android runtime.
func debugCallbackAddress(any) uintptr {
	return 0
}

func openAddress() uintptr

func symbolAddress() uintptr

func closeAddress() uintptr

func driverMailbox() *driverQueue

func invokeNative(q *driverQueue)

// Keep pointer arguments live and off the movable Go stack until the driver returns.
//
//go:uintptrescapes
func callNative(p uintptr, args ...uintptr) uintptr {
	q := driverMailbox()
	q.mu.Lock()
	defer q.mu.Unlock()

	q.words = [11]uintptr{p}
	copy(q.words[1:], args)
	invokeNative(q)

	return q.words[0]
}

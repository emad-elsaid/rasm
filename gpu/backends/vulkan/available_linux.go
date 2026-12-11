//go:build linux && !js

// A cheap availability probe: the Vulkan loader loads.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import "github.com/ebitengine/purego"

// Available reports whether libvulkan.so.1 loads.
func Available() bool {
	lib, err := purego.Dlopen("libvulkan.so.1", purego.RTLD_NOW)
	if err != nil {
		return false
	}
	purego.Dlclose(lib)
	return true
}

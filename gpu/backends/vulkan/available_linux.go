//go:build linux && !js

// A cheap availability probe: the Vulkan loader loads.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import "github.com/emad-elsaid/bui-go/gpu/backends/internal/dl"

// Available reports whether libvulkan.so.1 loads.
func Available() bool {
	return dl.Available("libvulkan.so.1")
}

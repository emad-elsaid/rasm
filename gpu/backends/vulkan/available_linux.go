//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// A cheap availability probe: the Vulkan loader loads.

package vulkan

import "github.com/emad-elsaid/rasm/gpu/backends/internal/dl"

// Available reports whether libvulkan.so.1 loads.
func Available() bool {
	return dl.Available("libvulkan.so.1")
}

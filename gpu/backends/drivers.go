// SPDX-License-Identifier: GPL-3.0-or-later

// Package backends lists built-in rendering drivers in preference order.
package backends

import (
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/d3d11"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/metal"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
)

// Drivers returns fresh drivers without probing devices or opening libraries.
func Drivers() []gpu.Driver {
	return []gpu.Driver{vulkan.Driver{}, gl.Driver{}, d3d11.Driver{}, metal.Driver{}, webgl.Driver{}}
}

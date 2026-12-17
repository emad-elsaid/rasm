// SPDX-License-Identifier: GPL-3.0-or-later

// Package software provides the CPU rendering backend.
package software

import "github.com/emad-elsaid/bui-go/gpu"

// Backend consumes a primitive stream and rasterizes it into a gpu.Raster.
type Backend = gpu.SoftwareBackend

// Stats counts primitives consumed by Backend.
type Stats = gpu.SoftwareStats

// New creates a CPU backend targeting target.
func New(target *gpu.Raster) *Backend {
	return gpu.NewSoftwareBackend(target)
}

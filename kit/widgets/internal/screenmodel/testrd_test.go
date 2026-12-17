// Shared frame state for tests that draw outside a Context.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

var testRD = kit.NewRenderer()

func testFrame(r *gpu.Raster) {
	testRD.BeginFrame(r, r.Width(), r.Height())
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

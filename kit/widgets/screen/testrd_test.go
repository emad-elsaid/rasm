// Shared frame state for tests that draw outside a Context.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package screen

import (
	_ "github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

var testRD = kit.NewRenderer()

func testFrame(r *gpu.Raster) *kit.Renderer {
	testRD.BeginFrame(r, r.Width(), r.Height())
	return testRD
}

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testFrame(r)
	testRD.ClipReset(w, h)
	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

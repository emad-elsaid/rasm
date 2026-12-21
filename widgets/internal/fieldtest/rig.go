// SPDX-License-Identifier: GPL-3.0-or-later

// Package fieldtest lays out and draws fields for headless interaction tests.
package fieldtest

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
)

// Renderer is the renderer for the current test frame.
var Renderer = rasm.NewRenderer() // shared: field helpers draw into the frame selected by Frame.

// Frame points the shared test renderer at a fresh raster.
func Frame(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	Renderer.BeginFrame(r, w, h)
	Renderer.ClipReset(w, h)

	return r
}

// Pixel returns the packed color at the given position.
func Pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// Layout is a laid-out column holding one field of the given type.
func Layout[W rasm.Widget](t *testing.T, n W) (*rasm.Context, *rasm.Base, W) {
	t.Helper()
	Frame(240, 120)

	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 240, 120

	root.Add(n)
	ctx.Layout()

	return ctx, root, n
}

// CountAbove counts pixels whose RGB channels all exceed the threshold.
func CountAbove(r *gpu.Raster, x0, y0, x1, y1, threshold int) int {
	n := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := r.Pixels()[y*r.Width()+x]
			if int((p>>16)&0xFF) > threshold && int((p>>8)&0xFF) > threshold && int(p&0xFF) > threshold {
				n++
			}
		}
	}

	return n
}

// Draw paints a laid-out tree onto a fresh frame.
func Draw(root *rasm.Base) *gpu.Raster {
	r := Frame(240, 120)

	rasm.DrawTree(root, Renderer)

	return r
}

// Frame-scoped drawing state.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "github.com/emad-elsaid/bui-go/gpu"

type renderFrame struct {
	raster   *gpu.Raster
	renderer *Renderer
	width    int
	height   int
}

func newRenderFrame(ctx *Context, raster *gpu.Raster, width, height int) *renderFrame {
	rd := NewRenderer()
	rd.Ctx = ctx
	rd.Theme = ctx.ThemeSnapshot()
	rd.BeginFrame(raster, width, height)

	return &renderFrame{
		raster:   raster,
		renderer: rd,
		width:    width,
		height:   height,
	}
}

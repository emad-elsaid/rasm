// SPDX-License-Identifier: GPL-3.0-or-later

// Frame-scoped drawing state.

package rasm

import "github.com/emad-elsaid/rasm/gpu"

type renderFrame struct {
	raster   *gpu.Raster
	renderer *Renderer
	width    int
	height   int
}

func newRenderFrame(ctx *Context, raster *gpu.Raster, width, height int) renderFrame {
	rd := rendererWithTheme(ctx.ThemeSnapshot())

	rd.Ctx = ctx
	rd.text = ctx.RD.TextResources()
	rd.Shadow = ctx.RD.Shadow
	rd.BeginFrame(raster, width, height)

	return renderFrame{
		raster:   raster,
		renderer: rd,
		width:    width,
		height:   height,
	}
}

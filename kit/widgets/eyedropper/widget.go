// SPDX-License-Identifier: GPL-3.0-or-later

// Package eyedropper samples a window pixel during modal input.
package eyedropper

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Eyedropper captures the next window press to sample a color.
type Eyedropper struct {
	kit.Base
	pick func([3]float32)
}

// New samples one in-bounds pixel and passes its RGB channels to pick.
func New(pick func([3]float32)) *Eyedropper {
	w := &Eyedropper{pick: pick}
	kit.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair while sampling.
func (*Eyedropper) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "eyedropper", Cursor: kit.CursorCrosshair}
}

// Press ends modal sampling and reports RGB only for an in-bounds raster pixel.
func (w *Eyedropper) Press(e *kit.InputEvent) int {
	ctx := w.Ctx()
	var rgb [3]float32
	ok := false
	if ctx != nil && ctx.Raster != nil {
		width, height := ctx.Raster.Width(), ctx.Raster.Height()
		if e.X >= 0 && e.Y >= 0 && e.X < width && e.Y < height {
			px := ctx.Raster.Pixels()[e.Y*width+e.X]
			rgb[0] = float32((px>>16)&255) / 255
			rgb[1] = float32((px>>8)&255) / 255
			rgb[2] = float32(px&255) / 255
			ok = true
		}
	}
	if ctx != nil {
		ctx.EndModal()
	}
	if ok && w.pick != nil {
		w.pick(rgb)
	}

	return 1
}

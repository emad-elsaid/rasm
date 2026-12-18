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
	if ctx == nil {
		return 1
	}
	px, ok := ctx.RD.Sample(e.X, e.Y)
	ctx.EndModal()
	if ok && w.pick != nil {
		w.pick([3]float32{float32(px>>16&255) / 255, float32(px>>8&255) / 255, float32(px&255) / 255})
	}

	return 1
}

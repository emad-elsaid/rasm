// SPDX-License-Identifier: GPL-3.0-or-later

// Package eyedropper samples a window pixel during modal input.
package eyedropper

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
)

// Eyedropper captures the next window press to sample a color.
type Eyedropper struct {
	rasm.Base
	pick func([3]float32)
}

// New samples one in-bounds pixel and passes its RGB channels to pick.
func New(pick func([3]float32)) *Eyedropper {
	w := &Eyedropper{pick: pick}
	rasm.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair while sampling.
func (*Eyedropper) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "eyedropper", Cursor: input.CursorCrosshair}
}

// Press ends modal sampling and reports RGB only for an in-bounds raster pixel.
func (w *Eyedropper) Press(e *input.Event) int {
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

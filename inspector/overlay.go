// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"image"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
)

type overlay struct {
	highlight, picked               *rasm.Base
	lastBox                         image.Rectangle
	outlines, damage, hideSelection bool
	flashUntil                      time.Time
	clearing                        bool
	regions                         *list.List
	paintInfo, tag                  *label.Label
}

func frame(rd *rasm.Renderer, b image.Rectangle, width float32, color [4]float32) {
	rd.R.FrameRect(float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()), width, color)
}

func tint(rd *rasm.Renderer, b image.Rectangle, color [4]float32) {
	rd.FillF(float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()), color)
}

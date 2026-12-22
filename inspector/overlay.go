// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
)

type overlay struct {
	highlight, picked               *rasm.Base
	lastBox                         rasm.Rect
	outlines, damage, hideSelection bool
	flashUntil                      time.Time
	clearing                        bool
	regions                         *list.List
	paintInfo                       *label.Label
}

func frame(rd *rasm.Renderer, b rasm.Rect, width float32, color [4]float32) {
	rd.R.FrameRect(float32(b.Xmin), float32(b.Ymin), float32(b.W()), float32(b.H()), width, color)
}

func tint(rd *rasm.Renderer, b rasm.Rect, color [4]float32) {
	rd.FillF(float32(b.Xmin), float32(b.Ymin), float32(b.W()), float32(b.H()), color)
}

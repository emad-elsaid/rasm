// SPDX-License-Identifier: GPL-3.0-or-later

// Package screen manages tiled editor areas and interactive splits.
package screen

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/internal/screenmodel"
)

// Screen tiles editor areas with shared, draggable edges.
type Screen struct {
	screenmodel.Screen
}

// New assembles areas in visual order, with Factor setting the first area’s share.
func New(o Opt, areas ...*area.Area) *Screen {
	s := &Screen{}
	rasm.InitBase(s)
	screenmodel.InitScreen(&s.Screen, func(editor string) *screenmodel.Area {
		a := area.New(editor, nil, area.Opt{})
		a.SetFill(false)

		return &a.Area
	})
	o.Apply(s)

	if !o.Fixed { // Fill the available space by default.
		s.SetFill(true)
	}

	if o.ResizeOnly {
		s.SetResizeOnly(true)
	}

	if o.Transparent {
		s.SetTransparent(true)
	}

	screenmodel.AddAreas(&s.Screen, o.Axis, o.Factor, areas)

	if o.Saved != "" {
		s.SetLayout(o.Saved)
	}

	if o.OnArea != nil || o.OnChange != nil || o.OnWindow != nil {
		cb, ch, win := o.OnArea, o.OnChange, o.OnWindow

		rasm.On(s, rasm.Handlers{
			Area: func(source rasm.Widget, index, kind int) {
				area := eventArea(source, index)
				if kind == AreaWindow && win != nil {
					win(area)
				}

				if cb != nil {
					cb(area, index, kind)
				}
			},
			Change: func(rasm.Widget) {
				if ch != nil {
					ch(s.Layout())
				}
			},
		})
	}

	return s
}

// Layout serializes the current arrangement, or returns an empty string for a nil screen.
func (w *Screen) Layout() string {
	return screenmodel.ScreenOf(w).Layout()
}

// SetLayout restores a saved layout and reports whether it parsed.
func (w *Screen) SetLayout(layout string) bool {
	return screenmodel.ScreenOf(w).SetLayout(layout)
}

func eventArea(w rasm.Widget, index int) *area.Area {
	if screen := rasm.As[*Screen](w); screen != nil {
		return rasm.As[*area.Area](screen.Child(index))
	}

	return rasm.As[*area.Area](w)
}

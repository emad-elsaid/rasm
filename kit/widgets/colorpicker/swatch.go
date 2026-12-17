// Color swatch widget: a well showing a colour that opens the colour picker.
// Faithful port of kit_widgets.c's swatch section.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
)

// Swatch previews an RGBA color and opens a picker on activation.
type Swatch struct {
	kit.Base
	kit.LabelText
	kit.ColorField

	Alpha, Square     bool
	ColorPickerOpener func(*kit.Base) *kit.Base
}

// WidgetInfo exposes the well as a draggable color value.
func (*Swatch) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "swatch",
		A11yRole: kit.RoleColorWell,
		Flags:    kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
	}
}

// ToText formats the four channels as lowercase #rrggbbaa.
func (w *Swatch) ToText() (string, bool) {
	return fmt.Sprintf(
		"#%02x%02x%02x%02x",
		kit.IRound(w.Color[0]*255),
		kit.IRound(w.Color[1]*255),
		kit.IRound(w.Color[2]*255),
		kit.IRound(w.Color[3]*255),
	), true
}

// FromText accepts hex colors and uses the current alpha when omitted.
func (w *Swatch) FromText(s string) bool {
	c, ok := kit.ParseHex(s, w.Color[3])
	if !ok {
		return false
	}
	w.SetValueColor(c)

	return true
}

// Reset sets the color to opaque black.
func (w *Swatch) Reset() {
	w.SetValueColor([4]float32{0, 0, 0, 1})
}

// Activate opens the custom or default picker when attached to a context.
func (w *Swatch) Activate() {
	ctx := w.Ctx()
	if ctx == nil {
		return
	}
	owner := w.BaseWidget()
	var picker *kit.Base
	if w.ColorPickerOpener == nil {
		picker = NewColorPicker(w).BaseWidget()
	} else {
		picker = w.ColorPickerOpener(owner)
	}
	if picker != nil {
		ctx.OpenPopup(picker, owner, nil)
	}
}

// Press toggles the popup owned by this swatch.
func (w *Swatch) Press(e *kit.InputEvent) int {
	if w.ownsPopup() {
		w.Ctx().ClosePopups()
	} else {
		w.Activate()
	}

	return 1
}

// Measure reserves three units for the well plus any padded label.
func (w *Swatch) Measure(rd *kit.Renderer) (int, int) {
	lw := 0
	if w.Label != "" {
		lw = int(rd.TextWidth(w.Label, false)) + 2*rd.Pad()
	}

	return lw + 3*rd.Unit(), rd.Unit()
}

// Draw shows opaque color on the left and transparency on the right.
func (w *Swatch) Draw(rd *kit.Renderer) {
	lw := 0
	if w.Label != "" {
		lw = int(rd.TextWidth(w.Label, false)) + 2*rd.Pad()
		rd.TextIn(kit.R(w.X, w.Y, lw, w.H), w.Label, rd.Theme.Text, kit.AlignLeft, false)
	}
	r := kit.R(w.X+lw, w.Y, w.W-lw, w.H)
	st := kit.StateOf(w)
	col := kit.WidgetState(&rd.Theme.Regular, st)
	// Blender: opaque color on the left half, color with alpha on the right
	opaque := [4]float32{w.Color[0], w.Color[1], w.Color[2], 1}
	rd.WidgetSwatch(&col, r, st, w.Corners, opaque)
	if w.Color[3] < 1 {
		rd.ClipPush(r.Xmin+r.W()/2, r.Ymin-2, r.W(), r.H()+4)
		rd.WidgetSwatch(&col, r, st, w.Corners, w.Color)
		rd.ClipPop()
	}
}

// SetSquare selects a square picker instead of the color wheel.
func (w *Swatch) SetSquare(on bool) {
	w.Stale()
	if w.Square != on {
		w.Square = on
		w.Invalidate()
	}
}

// SetAlpha enables the alpha channel in the picker.
func (w *Swatch) SetAlpha(on bool) {
	w.Stale()
	if w.Alpha != on {
		w.Alpha = on
		w.Invalidate()
	}
}

func (w *Swatch) ownsPopup() bool {
	ctx := w.Ctx()
	if ctx == nil {
		return false
	}

	for _, p := range ctx.Popups {
		if p.Parent == &w.Base {
			return true
		}
	}

	return false
}

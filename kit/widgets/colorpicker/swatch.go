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
	ColorPickerOpener func(*kit.Node) *kit.Node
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
	n := w.BaseWidget()

	return fmt.Sprintf("#%02x%02x%02x%02x", kit.IRound(n.Color[0]*255), kit.IRound(n.Color[1]*255),
		kit.IRound(n.Color[2]*255), kit.IRound(n.Color[3]*255)), true
}

// FromText accepts hex colors and uses the current alpha when omitted.
func (w *Swatch) FromText(s string) bool {
	n := w.BaseWidget()
	c, ok := kit.ParseHex(s, n.Color[3])
	if !ok {
		return false
	}
	n.SetValueColor(c)

	return true
}

// Reset sets the color to opaque black.
func (w *Swatch) Reset() {
	n := w.BaseWidget()
	n.SetValueColor([4]float32{0, 0, 0, 1})
}

// Activate opens the custom or default picker when attached to a context.
func (w *Swatch) Activate() {
	ctx := w.Ctx()
	if ctx == nil {
		return
	}
	owner := w.BaseWidget()
	var picker *kit.Node
	if w.ColorPickerOpener == nil {
		picker = NewColorPicker(owner).BaseWidget()
	} else {
		picker = w.ColorPickerOpener(owner)
	}
	if picker != nil {
		ctx.OpenPopup(picker, owner, nil)
	}
}

// Press toggles the popup owned by this swatch.
func (w *Swatch) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if pickerOwnsPopup(n) {
		n.Ctx().ClosePopups()
	} else {
		w.Activate()
	}

	return 1
}

// Measure reserves three units for the well plus any padded label.
func (w *Swatch) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*rd.Pad()
	}

	return lw + 3*rd.Unit(), rd.Unit()
}

// Draw shows opaque color on the left and transparency on the right.
func (w *Swatch) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*rd.Pad()
		rd.TextIn(kit.R(n.X, n.Y, lw, n.H), n.Label, rd.Theme.Text, kit.AlignLeft, false)
	}
	r := kit.R(n.X+lw, n.Y, n.W-lw, n.H)
	st := kit.StateOf(n)
	col := kit.WidgetState(&rd.Theme.Regular, st)
	// Blender: opaque color on the left half, color with alpha on the right
	opaque := [4]float32{n.Color[0], n.Color[1], n.Color[2], 1}
	rd.WidgetSwatch(&col, r, st, n.Corners, opaque)
	if n.Color[3] < 1 {
		rd.ClipPush(r.Xmin+r.W()/2, r.Ymin-2, r.W(), r.H()+4)
		rd.WidgetSwatch(&col, r, st, n.Corners, n.Color)
		rd.ClipPop()
	}
}

func pickerOwnsPopup(n *kit.Node) bool {
	ctx := n.Ctx()
	if ctx == nil {
		return false
	}

	for _, p := range ctx.Popups {
		if p.Parent == n {
			return true
		}
	}

	return false
}

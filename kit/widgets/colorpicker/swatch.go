// Color swatch widget: a well showing a colour that opens the colour picker.
// Faithful port of kit_widgets.c's swatch section.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
)

var pickerSwatchClass = &kit.Class{
	Name: "swatch", A11yRole: kit.RoleColorWell, Flags: kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
	Init: pickerSwatchInit, Measure: pickerSwatchMeasure, Draw: pickerSwatchDraw, Press: pickerSwatchPress,
	ToText: pickerSwatchToText, FromText: pickerSwatchFromText, Reset: pickerSwatchReset, Activate: pickerSwatchActivate,
}

func pickerSwatchToText(n *kit.Node) (string, bool) {
	return fmt.Sprintf("#%02x%02x%02x%02x", kit.IRound(n.Color[0]*255), kit.IRound(n.Color[1]*255),
		kit.IRound(n.Color[2]*255), kit.IRound(n.Color[3]*255)), true
}

func pickerSwatchFromText(n *kit.Node, s string) bool {
	c, ok := kit.ParseHex(s, n.Color[3])
	if !ok {
		return false
	}
	n.SetValueColor(c)
	return true
}

func pickerSwatchReset(n *kit.Node) {
	n.SetValueColor([4]float32{0, 0, 0, 1})
}

func pickerSwatchActivate(n *kit.Node) {
	if ctx := n.Ctx(); ctx != nil {
		open := ctx.ColorPickerOpener
		if open == nil {
			open = NewColorPicker
		}
		if picker := open(n); picker != nil {
			ctx.OpenPopup(picker, n, nil)
		}
	}
}

func pickerSwatchPress(n *kit.Node, e *kit.InputEvent) int {
	if pickerOwnsPopup(n) {
		n.Ctx().ClosePopups()
	} else {
		pickerSwatchActivate(n)
	}
	return 1
}

func pickerSwatchInit(n *kit.Node) {
	n.Color = [4]float32{1, 1, 1, 1}
	n.Flags |= kit.NFAlpha
}

func pickerSwatchMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*kit.Pad()
	}
	return lw + 3*kit.Unit(), kit.Unit()
}

func pickerSwatchDraw(rd *kit.Renderer, n *kit.Node) {
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*kit.Pad()
		rd.TextIn(kit.R(n.X, n.Y, lw, n.H), n.Label, rd.Theme.Text, kit.AlignLeft, false)
	}
	r := kit.R(n.X+lw, n.Y, n.W-lw, n.H)
	st := kit.StateOf(n)
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Regular, st)
	// Blender: opaque color on the left half, color with alpha on the right
	opaque := [4]float32{n.Color[0], n.Color[1], n.Color[2], 1}
	rd.WidgetSwatch(&w, r, st, n.Corners, opaque)
	if n.Color[3] < 1 {
		rd.ClipPush(r.Xmin+r.W()/2, r.Ymin-2, r.W(), r.H()+4)
		rd.WidgetSwatch(&w, r, st, n.Corners, n.Color)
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

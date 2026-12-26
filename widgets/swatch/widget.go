// SPDX-License-Identifier: GPL-3.0-or-later

// Package swatch previews an RGBA color and opens a color picker.
package swatch

import (
	"fmt"
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Swatch previews an RGBA color and opens a picker on activation.
type Swatch struct {
	rasm.Base
	tooltip.Support
	caption *text.Text
	ColorField

	Alpha, Square     bool
	ColorPickerOpener func(*rasm.Base) *rasm.Base
}

// New creates an RGBA color field; a click opens the color picker.
func New(title string, value rasm.Color, o Opt) *Swatch {
	n := &Swatch{Alpha: true}
	rasm.InitBase(n, &n.ColorField)

	n.caption = text.New("", text.Opt{CaptionOf: &n.Base})

	n.Color = rasm.Color{1, 1, 1, 1}
	o.Apply(n)
	n.SetTooltip(o.Tooltip)

	if title != "" {
		n.SetLabel(title)
	}

	if o.Picker == "square" {
		n.SetSquare(true)
	}

	if o.NoAlpha {
		n.SetAlpha(false)
	}

	n.SetColor([4]float32(value))

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) {
			cb(n.ColorValue())
		}})
	}

	return n
}

// AlphaEnabled reports whether the picker should show its alpha slider.
func (w *Swatch) AlphaEnabled() bool {
	return w.Alpha
}

// SquarePicker reports whether the picker should use a square instead of a wheel.
func (w *Swatch) SquarePicker() bool {
	return w.Square
}

// WidgetInfo exposes the well as a draggable color value.
func (*Swatch) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "swatch",
		A11yRole: rasm.RoleColorWell,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
	}
}

// ToText formats the four channels as lowercase #rrggbbaa.
func (w *Swatch) ToText() (string, bool) {
	return fmt.Sprintf(
		"#%02x%02x%02x%02x",
		scalar.IRound(w.Color[0]*255),
		scalar.IRound(w.Color[1]*255),
		scalar.IRound(w.Color[2]*255),
		scalar.IRound(w.Color[3]*255),
	), true
}

// FromText accepts hex colors and uses the current alpha when omitted.
func (w *Swatch) FromText(s string) bool {
	c, ok := colors.ParseHex(s, w.Color[3])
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

	var picker *rasm.Base

	if w.ColorPickerOpener == nil {
		picker = colorpicker.New(w).BaseWidget()
	} else {
		picker = w.ColorPickerOpener(owner)
	}

	if picker != nil {
		ctx.Popups.Open(picker, owner, nil)
	}
}

// Press toggles the popup owned by this swatch.
func (w *Swatch) Press(e *input.Event) int {
	if w.ownsPopup() {
		w.Ctx().Popups.CloseAll()
	} else {
		w.Activate()
	}

	return 1
}

// Measure reserves three units for the well plus any padded label.
func (w *Swatch) Measure(rd *rasm.Renderer) (float32, float32) {
	var lw float32

	if w.caption.Text != "" {
		lw = text.PlainWidth(rd, w.caption.Text) + 2*rd.LayoutPad()
	}

	return lw + 3*rd.LayoutUnit(), rd.LayoutUnit()
}

// Arrange fits the captions to the control.
func (w *Swatch) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
}

// Draw shows opaque color on the left and transparency on the right.
func (w *Swatch) Draw(rd *rasm.Renderer) {
	lw := 0
	if w.caption.Text != "" {
		lw = int(text.PlainWidth(rd, w.caption.Text)) + 2*rd.Pad()
		w.caption.Plain(rasm.Pixels(w.X, w.Y, lw, w.H), w.caption.Text, rd.Theme.Text, rasm.AlignLeft, rd.Pad())
	}

	r := rasm.Pixels(w.X+lw, w.Y, w.W-lw, w.H)
	st := rasm.StateOf(w)
	col := rd.WidgetState(&rd.Theme.Regular, st)
	// Show opaque color on the left and apply alpha on the right.
	opaque := [4]float32{w.Color[0], w.Color[1], w.Color[2], 1}
	drawColor(rd, &col, r, st, w.Corners, opaque)

	if w.Color[3] < 1 {
		rd.ClipPush(r.Min.X+r.Dx()/2, r.Min.Y-2, r.Dx(), r.Dy()+4)
		drawColor(rd, &col, r, st, w.Corners, w.Color)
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

// LabelValue returns the control's label.
func (w *Swatch) LabelValue() string {
	return w.caption.Text
}

// SetLabel sets the control's label.
func (w *Swatch) SetLabel(s string) {
	w.caption.SetText(s)
}

func (w *Swatch) ownsPopup() bool {
	ctx := w.Ctx()
	if ctx == nil {
		return false
	}

	for index := range ctx.Popups.Len() {
		p := ctx.Popups.At(index)
		if p.Parent == &w.Base {
			return true
		}
	}

	return false
}

func drawColor(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, state, corners int, col [4]float32) {
	p := rd.Shape(rect, corners, rd.WidgetRadius(w), w)

	p.AlphaChecker = col[3] < 1

	if state&rasm.STDisabled != 0 {
		col[3] *= 0.5
	}

	if state&rasm.STAlignDown != 0 {
		p.Emboss = [4]float32{}
	}

	p.Inner1, p.Inner2 = col, col
	rd.R.WidgetBase(&p)
}

// ColorField owns a selectable color or vector.
type ColorField struct {
	rasm.ChangeHook
	rasm.Binding
	Color     [4]float32
	Unclamped bool
}

// SetColor sets the widget's RGBA color.
func (v *ColorField) SetColor(c [4]float32) {
	n := v.OwnerBase()
	if !v.Unclamped {
		for i := range c {
			c[i] = scalar.ClampF(c[i], 0, 1)
		}
	}

	v.Color = c

	n.Invalidate()
}

// SetValueColor clamps RGBA and notifies listeners on change.
func (v *ColorField) SetValueColor(c rasm.Color) {
	n := v.OwnerBase()

	for i := range c {
		c[i] = scalar.ClampF(c[i], 0, 1)
	}

	if v.Color == c {
		return
	}

	rasm.RecordUndo(n, rasm.UndoColor)

	v.Color = c

	rasm.Changed(n)
}

// ColorValue returns the widget's RGBA color or zero if unavailable.
func (v *ColorField) ColorValue() rasm.Color {
	return v.Color
}

// AttachTo initializes the component when its owner is constructed.
func (v *ColorField) AttachTo(n *rasm.Base) {
	v.Binding.AttachTo(n)

	if v.Color == [4]float32{} {
		v.Color[3] = 1
	}
}

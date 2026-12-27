// SPDX-License-Identifier: GPL-3.0-or-later

// Package swatch previews an RGBA color and opens a color picker.
package swatch

import (
	"fmt"
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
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
	OnChange func(colors.Color)
	Label    string
	rasm.Base
	rasm.ChangeHook
	tooltip.Support
	caption           text.Text
	Color             [4]float32
	Unclamped         bool
	NoAlpha, Square   bool
	ColorPickerOpener func(*rasm.Base) *rasm.Base
}

// Init binds the swatch at its final address.
func (w *Swatch) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Decorate()
	w.SetColor(w.Color)
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.ColorValue())
		}
	}})
}

// ChildCount reports the number of inline controls.
func (*Swatch) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *Swatch) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// ColorValue returns the current RGBA color.
func (w *Swatch) ColorValue() colors.Color {
	return w.Color
}

// SetColor updates the preview without notifying listeners.
func (w *Swatch) SetColor(c [4]float32) {
	if !w.Unclamped {
		c = colors.Clamp(c)
	}

	w.Color = c
	w.Invalidate()
}

// SetValueColor clamps RGBA and notifies listeners on change.
func (w *Swatch) SetValueColor(c colors.Color) {
	c = colors.Clamp(c)
	if w.Color == c {
		return
	}

	rasm.RecordUndo(w, rasm.UndoColor)

	w.Color = c
	rasm.Changed(w)
}

// AlphaEnabled reports whether the picker should show its alpha slider.
func (w *Swatch) AlphaEnabled() bool {
	return !w.NoAlpha
}

// SquarePicker reports whether the picker should use a square instead of a wheel.
func (w *Swatch) SquarePicker() bool {
	return w.Square
}

// WidgetInfo exposes the well as a draggable color value.
func (*Swatch) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "swatch",
		A11yRole: a11y.RoleColorWell,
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
		picker = rasm.Init(&colorpicker.ColorPicker{Swatch: w}).BaseWidget()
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
func (w *Swatch) Measure(rd *rasm.Renderer) (width, height float32) {
	var lw float32

	if w.Label != "" {
		lw = text.PlainWidth(rd, w.Label) + 2*rd.LayoutPad()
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
	if w.Label != "" {
		lw = int(text.PlainWidth(rd, w.Label)) + 2*rd.Pad()
		w.caption.Plain(rasm.Pixels(w.X, w.Y, lw, w.H), w.Label, rd.Theme.Text, rasm.AlignLeft, rd.Pad())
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

	if w.NoAlpha == on {
		w.NoAlpha = !on
		w.Invalidate()
	}
}

// LabelValue returns the control's label.
func (w *Swatch) LabelValue() string {
	return w.Label
}

// SetLabel sets the control's label.
func (w *Swatch) SetLabel(s string) {
	w.Label = s
	w.Relayout()
	w.Invalidate()
}

func (w *Swatch) ownsPopup() bool {
	ctx := w.Ctx()
	if ctx == nil {
		return false
	}

	for index := range ctx.Popups.Len() {
		p := ctx.Popups.At(index)
		if p.Parent() == &w.Base {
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

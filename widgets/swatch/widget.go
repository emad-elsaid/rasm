// SPDX-License-Identifier: GPL-3.0-or-later

// Package swatch previews an RGBA color and opens a color picker.
package swatch

import (
	"fmt"
	"image"
	"strings"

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
	rasm.Base
	rasm.ChangeHook
	tooltip.Support

	Label             text.Text
	Color             colors.Color
	OnChange          func(colors.Color)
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
	w.Label.Meta.SetDecorative()

	if !w.Unclamped {
		w.Color = colors.Clamp(w.Color)
	}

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
		return &w.Label
	}

	return nil
}

// ColorValue returns the current RGBA color.
func (w *Swatch) ColorValue() colors.Color {
	return w.Color
}

// SetColor updates the preview without notifying listeners.
func (w *Swatch) SetColor(c colors.Color) {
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

// Metadata exposes the well as a draggable color value.
func (*Swatch) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "swatch",
		A11yRole: a11y.RoleColorWell,
		Flags:    rasm.FlagInteractive | rasm.FlagTouchPress | rasm.FlagPopupOwner,
	}
}

// ToText formats the four channels as lowercase #rrggbbaa.
func (w *Swatch) ToText() (string, bool) {
	c := w.Color.NRGBA()

	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A), true
}

// FromText accepts hex colors and uses the current alpha when omitted.
func (w *Swatch) FromText(s string) bool {
	c, ok := colors.ParseHex(strings.TrimSpace(s), w.Color[3])
	if !ok {
		return false
	}

	w.SetValueColor(c)

	return true
}

// Reset sets the color to opaque black.
func (w *Swatch) Reset() {
	w.SetValueColor(colors.Color{0, 0, 0, 1})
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

// Layout reserves three units for the well plus any padded label.
func (w *Swatch) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	lw, lh := w.Label.CaptionSize(rd)
	if lh > 0 {
		lw += 2 * rd.LayoutPad()
	}

	return lw + 3*rd.LayoutUnit(), max(rd.LayoutUnit(), lh)
}

// DrawTree shows opaque color on the left and transparency on the right.
func (w *Swatch) DrawTree(rd *rasm.Renderer) {
	lw := 0
	wellY, wellH := w.Y, w.H

	width, labelH := w.Label.CaptionSize(rd)
	if labelH > 0 {
		lw = min(w.W, int(scalar.Ceil(width))+2*rd.Pad())

		if lw > 0 {
			w.Label.Paint(rd, rasm.Pixels(w.X, w.Y, lw, w.H), w.Label.String, rd.Theme.Text, rasm.AlignLeft, rd.Pad())
		}

		if float32(w.H) <= labelH {
			wellH = min(w.H, rd.Unit())

			wellY += (w.H - wellH) / 2
		}
	}

	wellW := w.W - lw
	if wellW <= 0 || wellH <= 0 {
		return
	}

	r := rasm.Pixels(w.X+lw, wellY, wellW, wellH)
	st := rasm.StateOf(w)
	col := rd.WidgetState(&rd.Theme.Regular, st)
	drawColor(rd, &col, r, st, w.Corners, w.Color.WithAlpha(1))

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
	return w.Label.String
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

func drawColor(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, state, corners int, col colors.Color) {
	p := rd.Shape(rect, corners, rd.WidgetRadius(w), w)

	p.AlphaChecker = col[3] < 1

	if state&rasm.STDisabled != 0 {
		col = colors.Fade(col, 0.5)
	}

	if state&rasm.STAlignDown != 0 {
		p.Emboss = [4]float32{}
	}

	p.Inner1, p.Inner2 = col, col
	rd.R.WidgetBase(&p)
}

// SPDX-License-Identifier: GPL-3.0-or-later

// Package slider provides filled numeric sliders.
package slider

import (
	"image"
	"math"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Slider maps horizontal dragging to a fraction of the value range.
type Slider struct {
	rasm.Base
	tooltip.Support
	number.Field

	valueCaption text.Text
}

// Init binds the slider at its final address.
func (w *Slider) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w, &w.Field)
	w.Label.Decorate()
	w.valueCaption.Decorate()

	if !w.HasMax && w.Vmax == 0 {
		w.Vmax = 1
	}

	w.HasMin, w.HasMax = true, true
	w.Configure(0.01)
}

// ChildCount reports the number of inline controls.
func (*Slider) ChildCount() int {
	return 2
}

// Child returns the inline control at index i.
func (w *Slider) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Label
	case 1:
		return &w.valueCaption
	}

	return nil
}

// WidgetInfo exposes the numeric value as a slider.
func (*Slider) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:       "slider",
		A11yRole:   a11y.RoleSlider,
		Flags:      rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:       rasm.CapTabStop | rasm.CapNoIme,
		Cursor:     input.CursorEW,
		DragCursor: input.CursorNone,
	}
}

// Snap uses the full slider range for Ctrl snapping.
func (w *Slider) Snap(v float64, mods int) float64 {
	span := w.Vmax - w.Vmin
	if w.Integer || mods&input.Shift == 0 {
		return w.SnapRange(v, mods, span)
	}

	switch {
	case mods&input.Ctrl == 0 || v == w.Vmin || v == w.Vmax:
		return v
	case span < 2.10:
		return math.Round(v*100) * 0.01
	case span < 21:
		return math.Round(v*10) * 0.1
	default:
		return math.Round(v)
	}
}

// Release opens the editor on a click.
func (w *Slider) Release(e *input.Event) int {
	if w.EndDrag(e) {
		w.Activate()
	}

	return 1
}

// Drag maps movement across the track to a change in value.
func (w *Slider) Drag(e *input.Event) int {
	if !w.BeginDrag(e) {
		return 1
	}

	w.ApplyDrag(e, w.dragValue(float64(e.X), e.Mods))

	return 1
}

// LayoutWidget fits the captions to the control.
func (w *Slider) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		w.Label.Fit(rd)
		w.valueCaption.Fit(rd)

		return 0, 0
	}

	return w.Measure(rd)
}

// Draw paints the current value as a filled track or an inline editor.
func (w *Slider) Draw(rd *rasm.Renderer) {
	if w.Edit != nil {
		w.Label.HideCaption()
		w.valueCaption.Clear()
		w.DrawEditing(rd)

		return
	}

	r := rasm.NodeRect(w)
	st := rasm.StateOf(w)
	colors := rd.WidgetState(&rd.Theme.Numslider, st)
	timing := rd.Theme.Motion.Color

	if w.TakeScrub() {
		timing = theme.Transition{}
	}

	factor := rd.Tween("fill", w.fraction(w.Value), timing)
	drawSlider(rd, &colors, r, st, w.Corners, factor)
	number.Inset(&r)
	text.Pair(rd, r, &w.Label, &w.valueCaption, w.Display(), colors.Text)
}

// The slider tracks pointer motion across its width at 1/20 speed with Shift.
func (w *Slider) dragValue(mx float64, mods int) float64 {
	width := float64(max(1, w.W))
	fac := 1.0

	if mods&input.Shift != 0 {
		fac = 0.05
	}

	x, start := w.DragOrigin()
	f := scalar.Clamp((mx-x)*fac/width+float64(w.fraction(start)), 0, 1)
	t := w.Vmin + f*(w.Vmax-w.Vmin)

	if w.Integer {
		t = math.Round(t)
	}

	return w.Snap(t, mods)
}

func (w *Slider) fraction(value float64) float32 {
	span := w.Vmax - w.Vmin
	if span == 0 {
		return 0
	}

	return float32((value - w.Vmin) / span)
}

func drawSlider(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, state, corners int, factor float32) {
	rad := rd.WidgetRadius(w)
	track := rd.Shape(rect, corners, rad, w)
	outline := track.Outline

	track.Outline = [4]float32{}

	if state&rasm.STAlignDown != 0 {
		track.Emboss = [4]float32{}
	}

	rd.R.WidgetBase(&track)

	fill := *w
	copy(fill.Inner[:3], w.Item[:3])

	if state&rasm.STSelect == 0 {
		fill.Shadetop, fill.Shadedown = fill.Shadedown, fill.Shadetop
	}

	drawFill(rd, &fill, rect, corners, factor, rad)

	track.Outline = outline
	track.Inner1, track.Inner2, track.Emboss = [4]float32{}, [4]float32{}, [4]float32{}
	rd.R.WidgetBase(&track)
}

func drawFill(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, corners int, factor, rad float32) {
	factorDiscard := float32(1)

	factor = scalar.Clamp(factor, 0, 1)

	width := float32(rect.Dx())
	factorUI := factor * width
	minWidth := 2 * rad

	switch {
	case factorUI > width-rad:
		factorDiscard = factor // left + middle + right
	case factorUI > minWidth:
		corners &^= rasm.CnrTR | rasm.CnrBR // left + middle

		rect.Max.X = rect.Min.X + int(factorUI)
	default:
		corners &^= rasm.CnrTR | rasm.CnrBR // left part

		rect.Max.X = rect.Min.X + int(minWidth)
		factorDiscard = factorUI / minWidth
	}

	// Keep only the left fraction of the rounded fill.
	rd.ClipPush(rect.Min.X, rect.Min.Y-1, int(math.Ceil(float64(float32(rect.Dx())*factorDiscard))), rect.Dy()+2)

	p := rd.Shape(rect, corners, rad, w)

	p.Outline, p.Emboss = [4]float32{}, [4]float32{}
	rd.R.WidgetBase(&p)
	rd.ClipPop()
}

// SPDX-License-Identifier: GPL-3.0-or-later

// Package checkbox provides labeled boolean checkboxes.
package checkbox

import (
	"image"
	"math"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Checkbox shows a boolean value beside an optional label.
type Checkbox struct {
	rasm.Base
	tooltip.Support
	Boolean

	Label text.Text
}

// Boolean shares value and input behavior between boolean controls.
type Boolean struct {
	rasm.Binding
	rasm.ChangeHook

	OnChange      func(bool)
	Value, Defval float64
	NoUndo        bool
	DefaultSet    bool
	HTML          bool
	sweeping      bool
	lastX, lastY  int
	dragValue     float64
}

// Indeterminate draws a dash instead of the checkmark.
const Indeterminate = 1 << 8

// Init binds the checkbox at its final address.
func (b *Checkbox) Init() {
	if b.Widget() != nil {
		return
	}

	rasm.InitBase(b, &b.Boolean)
	b.Configure()
	b.Label.Meta.SetDecorative()
}

// ChildCount reports the number of inline controls.
func (*Checkbox) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (b *Checkbox) Child(i int) rasm.Widget {
	if i == 0 {
		return &b.Label
	}

	return nil
}

// Layout reserves 0.7 units for an unlabeled box.
func (b *Checkbox) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	defer b.Label.UseScale(rd)()

	if !b.Label.Visible() || b.Label.String == "" {
		return 0.7 * rd.LayoutUnit(), rd.LayoutUnit()
	}

	width, height = rasm.NaturalAtWidth(&b.Label, rd, 0)
	height = max(rd.LayoutUnit(), height)

	return rd.LayoutUnit() + width + rd.LayoutPad(), height
}

// Placed reserves the square and its trailing gap before the label.
func (b *Checkbox) Placed(rd *rasm.Renderer) {
	PlaceLabel(rd, &b.Base, &b.Label)
}

// PlaceLabel positions the label after a checkbox or radio indicator.
func PlaceLabel(rd *rasm.Renderer, p *rasm.Base, label *text.Text) {
	defer label.UseScale(rd)()

	_, x := optionRect(rd, rasm.NodeRect(p))

	width := max(0, p.X+p.W-x)

	rasm.Arrange(label, float32(x), float32(p.Y), float32(width), float32(p.H), rd)
}

// Draw checks the box for nonzero values and dims disabled text.
func (b *Checkbox) Draw(rd *rasm.Renderer) {
	defer b.Label.UseScale(rd)()

	r := rasm.NodeRect(b)
	st := rasm.StateOf(b)

	if b.Value != 0 {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Option, st)
	check := rd.Tween("check", float32(scalar.Btof(b.Value != 0)), rd.Theme.Motion.Selection)
	DrawOption(rd, &w, &r, st, check)

	rd.Foreground = w.Text
	if st&rasm.STDisabled != 0 {
		rd.Foreground.A = rd.Theme.Option.Text.A
	}
}

// Metadata places the checkbox in the shared toggle drag group.
func (*Checkbox) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "checkbox",
		A11yRole: a11y.RoleCheckbox,
		Flags:    rasm.FlagInteractive,
	}
}

// ScalarValue returns the current value, where zero means unchecked.
func (b *Boolean) ScalarValue() float64 {
	return b.Value
}

// SetDefault sets the value restored by Reset.
func (b *Boolean) SetDefault(value float64) {
	b.OwnerBase().Stale()

	b.Defval, b.DefaultSet = value, true
}

// SetValueInitial stores a value silently and uses the first assignment as the reset default.
func (b *Boolean) SetValueInitial(value float64) {
	b.OwnerBase().Stale()

	if !b.DefaultSet {
		b.SetDefault(value)
	}

	b.SetValueSilent(value)
}

// SetValueSilent updates the check state without notifying listeners.
func (b *Boolean) SetValueSilent(value float64) {
	rasm.StoreScalar(b.OwnerBase(), &b.Value, value, false, b.NoUndo)
}

// SetValue notifies listeners when the value changes.
func (b *Boolean) SetValue(value float64) {
	rasm.StoreScalar(b.OwnerBase(), &b.Value, value, true, b.NoUndo)
}

// Configure captures the reset value and routes changes through the current callback.
func (b *Boolean) Configure() {
	if !b.DefaultSet {
		b.SetDefault(b.Value)
	}

	rasm.On(b.OwnerBase(), rasm.Handlers{Change: func(rasm.Widget) {
		if b.OnChange != nil {
			b.OnChange(b.Value != 0)
		}
	}})
}

// State returns the numeric check state for a boolean.
func State(checked bool) float64 {
	return scalar.Btof(checked)
}

// ToText formats the value as True or False.
func (b *Boolean) ToText() (string, bool) {
	if b.Value != 0 {
		return "True", true
	}

	return "False", true
}

// FromText recognizes 1/0, true/false, yes/no and on/off.
func (b *Boolean) FromText(s string) bool {
	s = strings.TrimSpace(s)

	if input.KeysymIs(s, "1") || input.KeysymIs(s, "true") || input.KeysymIs(s, "yes") || input.KeysymIs(s, "on") {
		b.SetValue(1)

		return true
	}

	if input.KeysymIs(s, "0") || input.KeysymIs(s, "false") || input.KeysymIs(s, "no") || input.KeysymIs(s, "off") {
		b.SetValue(0)

		return true
	}

	return false
}

// StepBy toggles the value regardless of step direction.
func (b *Boolean) StepBy(dir int) {
	b.Activate()
}

// Reset restores the configured default value.
func (b *Boolean) Reset() {
	b.SetValue(b.Defval)
}

// HTMLMode reports whether the change waits for a click inside the control.
func (b *Boolean) HTMLMode() bool {
	return b.HTML
}

// SetHTML switches between toggling on press and toggling on release.
func (b *Boolean) SetHTML(on bool) {
	owner := b.OwnerBase()
	if b.HTML == on {
		return
	}

	b.HTML = on

	owner.Stale()
	owner.Relayout()
	owner.Invalidate()
}

// Press starts drag toggling unless HTML mode defers the change to release.
func (b *Boolean) Press(e *input.Event) int {
	owner := b.OwnerBase()

	b.sweeping = false
	if b.HTML {
		owner.Invalidate()

		return 1
	}

	b.Activate()

	b.lastX, b.lastY = e.X, e.Y
	b.dragValue = scalar.Btof(b.Value != 0)
	b.sweeping = true

	return 1
}

// Release toggles an enabled HTML control when released inside.
func (b *Boolean) Release(e *input.Event) int {
	b.sweeping = false

	owner := b.OwnerBase()

	if b.HTML && e.Inside && owner.Enabled() {
		b.Activate()
	}

	owner.Invalidate()

	return 1
}

// Activate flips the current boolean value.
func (b *Boolean) Activate() {
	b.SetValue(scalar.Btof(b.Value == 0))
}

// DrawOption paints and returns the indicator and advances the caption bounds.
func DrawOption(rd *rasm.Renderer, w *theme.WCol, rect *image.Rectangle, state int, check float32) image.Rectangle {
	rt, textX := optionRect(rd, *rect)

	if state&Indeterminate != 0 {
		w.Inner = colors.Blend(w.Inner, w.InnerSel, 0.75)
	}

	box := rd.Shape(rt, rasm.CnrAll, w.Roundness*float32(rt.Dy()), w)
	rd.R.WidgetBase(&box)

	if state&Indeterminate != 0 {
		drawDash(rd, rt, colors.RGBA(w.Item))
	} else if check > 0 {
		drawCheck(rd, rt, colors.RGBA(w.Item), check)
	}

	rect.Min.X = textX

	return rt
}

// Sweep samples a stroke at two-pixel intervals, skipping the owner and disabled controls.
func Sweep(owner *rasm.Base, x0, y0, x, y int, apply func(*rasm.Base) bool) bool {
	ctx := owner.Ctx()
	if ctx == nil {
		return false
	}

	dx, dy := float64(x-x0), float64(y-y0)
	steps := max(int(math.Hypot(dx, dy)/2), 1)
	changed := false

	for i := 0; i <= steps; i++ {
		sx := x0 + int(math.Round(dx*float64(i)/float64(steps)))
		sy := y0 + int(math.Round(dy*float64(i)/float64(steps)))
		target := ctx.GrabHitAt(sx, sy)

		if target != nil && target != owner && apply(target) {
			changed = true

			if ctx.Grab != owner {
				break
			}
		}
	}

	return changed
}

func optionRect(rd *rasm.Renderer, rect image.Rectangle) (image.Rectangle, int) {
	size := max(0, min(rect.Dy(), rd.Unit()))
	delta := max(0, int((float32(size)-2*rd.Px())/6))

	size = max(0, min(size-2*delta, rect.Dx()))

	y := rect.Min.Y + (rect.Dy()-size)/2
	box := image.Rect(rect.Min.X, y, rect.Min.X+size, y+size)

	return box, min(rect.Max.X, box.Max.X+rd.Pad())
}

func drawCheck(rd *rasm.Renderer, rect image.Rectangle, ink [4]float32, check float32) {
	h := float32(rect.Dy())
	centx := float32(rect.Min.X) + 0.5*h
	centy := float32(rect.Max.Y) - 0.5*h
	size := 0.5 * h * 1.7

	shiftX := [2]float32{0.08, 0.4}
	for k := range 2 {
		uvcX, uvcY := -shiftX[k], float32(-0.65)
		cut := uvcX - uvcY
		uv := [4][2]float32{{0, 0}, {cut, 0}, {cut + 0.14, 0.14}, {0, 0.14}}

		var pts [4][2]float32

		for a := range 4 {
			du := uv[a][0] - uvcX
			dv := uv[a][1] - uvcY
			px := -0.6 + 0.70588*(du+dv)
			py := 0.70588 * (dv - du)

			if k == 1 {
				py = -py // mirrored
			}

			rx := px*0.0872 + py*0.996 - 0.1
			ry := px*-0.996 + py*0.0872 + 0.2

			pts[a][0] = centx + rx*size
			pts[a][1] = centy - ry*size // y-up to y-down
		}

		if check < 1 {
			cx, cy := float32(rect.Min.X+rect.Max.X)/2, float32(rect.Min.Y+rect.Max.Y)/2
			for i, p := range pts {
				pts[i] = [2]float32{cx + (p[0]-cx)*check, cy + (p[1]-cy)*check}
			}
		}

		rd.R.Polygon(pts[:], ink)
	}
}

func drawDash(rd *rasm.Renderer, rect image.Rectangle, ink [4]float32) {
	h := float32(rect.Dy())
	cx := float32(rect.Min.X) + 0.5*h
	cy := float32(rect.Min.Y) + 0.5*h
	s := 0.5 * h
	hw, hh := 0.5*s, 0.1*s

	rd.R.Polygon([][2]float32{
		{cx - hw, cy - hh}, {cx + hw, cy - hh}, {cx + hw, cy + hh}, {cx - hw, cy + hh},
	}, ink)
}

// TrackPress applies the initial choice to every boolean crossed by this stroke.
func (b *Boolean) TrackPress(x, y int) bool {
	if !b.sweeping {
		return false
	}

	x0, y0 := b.lastX, b.lastY

	b.lastX, b.lastY = x, y

	return Sweep(b.OwnerBase(), x0, y0, x, y, func(n *rasm.Base) bool {
		target, ok := n.Widget().(interface{ setBoolean(value float64) bool })

		return ok && target.setBoolean(b.dragValue)
	})
}

func (b *Boolean) setBoolean(value float64) bool {
	if (b.Value != 0) == (value != 0) {
		return false
	}

	b.SetValue(value)

	return true
}

// LabelValue returns the control's label.
func (b *Checkbox) LabelValue() string {
	return b.Label.String
}

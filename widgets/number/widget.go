// SPDX-License-Identifier: GPL-3.0-or-later

// Package number provides scrubbable numeric fields and linked editing.
package number

import (
	"cmp"
	"image"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/expr"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Number supports text entry, stepping and horizontal scrubbing.
type Number struct {
	rasm.Base
	tooltip.Support
	caption, valueCaption *text.Text
	Field
	Hot      int
	Selected bool
	multi    []dragField
	multiX0  int
}

// Field holds numeric text editing, range and linked drag state.
type Field struct {
	textfield.Editing
	Label string
	NumericRange
	group        *[]*Field
	linked       []linkedField
	units        map[string]float64
	Mixed        bool // Open a blank editor and notify on explicit entry of the displayed value.
	onScrubStart func() func()
	rollback     func()

	dragMode            int
	scrubbed            bool
	dragX0              float64
	dragStart, dragOrig float64
	dragMods            int
}

type linkedField struct {
	node     *Field
	start    float64
	edited   bool
	rollback func()
}

type dragField struct {
	node  *Number
	start float64
}

// New creates a scrubbable field with integer or floating-point steps.
func New(title string, value float64, o Opt) *Number {
	w := &Number{Hot: -1}
	rasm.InitBase(w, &w.NumericRange)
	w.SetTooltip(o.Tooltip)

	w.caption = text.New("", text.Opt{CaptionOf: &w.Base})
	w.valueCaption = text.New("", text.Opt{CaptionOf: &w.Base})

	w.Vmin = -1e30
	w.Vmax = 1e30
	o.Configure(&w.Field, title, value)

	return w
}

// EvalNumber evaluates a numeric expression and rejects nonfinite results.
func EvalNumber(text string) (float64, bool) {
	return expr.EvalNumber(text)
}

// LinkFields moves fields into one Alt-drag group. A singleton unlinks a field.
func LinkFields(fields []*Field) {
	group := new([]*Field)
	for _, field := range fields {
		if field == nil || field.group == group {
			continue
		}

		field.unlink()

		field.group = group
		*group = append(*group, field)
	}
}

// Destroy removes a freed numeric control from its drag group.
func (w *Field) Destroy() {
	w.unlink()
}

// IsSelected reports whether the field participates in a multi-field drag.
func (w *Number) IsSelected() bool {
	return w.Selected
}

// Display returns the formatted value including its unit suffix.
func (w *Field) Display() string {
	buf := w.FormatNumber(w.Value)
	if w.Suffix != "" && !w.Integer {
		// Keep up to five decimals and strip trailing zeros.
		prec := max(w.Precision, 5)

		buf = strconv.FormatFloat(w.Value, 'f', prec, 64)

		if strings.IndexByte(buf, '.') >= 0 {
			buf = strings.TrimRight(buf, "0")
			buf = strings.TrimSuffix(buf, ".")

			if buf == "-0" {
				buf = "0"
			}
		}
	}

	return buf + w.Suffix
}

// ToText formats the value without its suffix.
func (w *Field) ToText() (string, bool) {
	return w.FormatNumber(w.Value), true
}

// FromText evaluates an expression in the longest matching trailing unit.
func (w *Field) FromText(s string) bool {
	s = strings.TrimSpace(s)

	suffix, scale := "", 1.0

	if unit := strings.TrimSpace(w.Suffix); strings.HasSuffix(s, unit) {
		suffix = unit
	}

	for unit, factor := range w.units {
		if len(unit) > len(suffix) && strings.HasSuffix(s, unit) {
			suffix, scale = unit, factor
		}
	}

	v, ok := expr.EvalNumber(strings.TrimSpace(strings.TrimSuffix(s, suffix)))

	v *= scale

	if !ok || !(scale > 0) || math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}

	if w.Mixed && w.ClampValue(v) == w.Value {
		rasm.Changed(w.OwnerBase())
	} else {
		w.SetValue(v)
	}

	return true
}

// StepBy advances by the field's configured step.
func (w *Field) StepBy(dir int) {
	w.SetValue(w.Value + float64(dir)*w.Step)
}

// Reset restores the default value.
func (w *Field) Reset() {
	w.SetValue(w.Defval)
}

// Negate reverses the sign within the field bounds.
func (w *Field) Negate() {
	w.SetValue(-w.Value)
}

// Activate opens the inline numeric editor.
func (w *Field) Activate() {
	text := ""
	if !w.Mixed {
		text = w.FormatNumber(w.Value)
	}

	w.BeginEdit(w.OwnerBase(), text, true)
}

// FinishEdit applies the active text only when confirmed.
func (w *Field) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// CursorAt returns the text cursor during editing and the horizontal drag cursor otherwise.
func (w *Field) CursorAt(x, y int) int {
	if w.Edit != nil {
		return input.CursorText
	}

	return input.CursorEW
}

// Press positions the caret, starts Ctrl-click editing or prepares a drag.
func (w *Field) Press(e *input.Event) int {
	if w.Edit != nil {
		owner := w.OwnerBase()
		rd := rasm.RendererOf(owner)
		w.Edit.PlaceCaret(rd, float32(e.Lx-rd.Pad()), e.Shift())
		owner.Invalidate()

		return 1
	}

	if e.Ctrl() {
		w.Activate()

		w.dragMode = -1

		return 1
	}

	w.dragStart = w.Value
	w.dragOrig = w.Value
	w.dragMode = 0
	w.scrubbed = false

	w.linked = nil
	if w.group != nil {
		for _, peer := range *w.group {
			if peer != w && w.canEdit(peer) {
				w.linked = append(w.linked, linkedField{node: peer, start: peer.Value})
			}
		}
	}

	return 1
}

// Cancel restores the values captured at the start of the drag.
func (w *Number) Cancel() {
	if w.dragMode >= 2 {
		w.endMulti(true)

		w.dragMode = -1

		return
	}

	w.Field.Cancel()
}

// Cancel rolls back a linked drag.
func (w *Field) Cancel() {
	if w.dragMode < 0 {
		return
	}

	w.dragMode = -1
	w.restoreScrub(w.dragOrig)

	group := w.group
	for _, peer := range w.linked {
		if !peer.edited || group != w.group || !w.canEdit(peer.node) {
			continue
		}

		if peer.rollback != nil {
			peer.rollback()
		}

		if group == w.group && w.canEdit(peer.node) {
			peer.node.SetValue(peer.start)
		}
	}

	w.linked = nil
}

// ForgetDrag excludes departing peers for the rest of this gesture.
func (w *Field) ForgetDrag(subtree *rasm.Base) {
	if w.NumericRange.OwnerBase().IsWithin(subtree) {
		w.linked = nil
		w.rollback = nil
		w.dragMode = -1

		return
	}

	for i, peer := range w.linked {
		if peer.node != nil && peer.node.NumericRange.OwnerBase().IsWithin(subtree) {
			w.linked[i] = linkedField{}
		}
	}
}

// ForgetDrag ends a multi-field drag if any field belongs to the removed subtree.
func (w *Number) ForgetDrag(subtree *rasm.Base) {
	w.Field.ForgetDrag(subtree)

	for _, field := range w.multi {
		if field.node.IsWithin(subtree) {
			w.endMulti(false)

			w.dragMode = -1

			return
		}
	}
}

// Dbl selects a word during text editing or handles a normal press otherwise.
func (w *Field) Dbl(e *input.Event) int {
	if w.Edit != nil {
		owner := w.OwnerBase()
		rd := rasm.RendererOf(owner)
		w.Edit.SelectWord(w.Edit.IndexAt(rd, float32(e.Lx-rd.Pad())))
		owner.Invalidate()

		return 1
	}

	return w.Press(e)
}

// BeginDrag handles text selection and establishes the scrubbing origin after the threshold.
func (w *Field) BeginDrag(e *input.Event) bool {
	owner := w.OwnerBase()
	if w.Edit != nil {
		rd := rasm.RendererOf(owner)
		w.Edit.PlaceCaret(rd, float32(e.Lx-rd.Pad()), true)
		owner.Invalidate()

		return false
	}

	if w.dragMode < 0 {
		return false // cancelled
	}

	switch w.dragMode {
	case 0:
		len2 := float32(e.Dx)*float32(e.Dx) + float32(e.Dy)*float32(e.Dy)
		margin := 0.25 * float32(rasm.RendererOf(owner).Unit())

		if len2 <= margin*margin {
			return false
		}

		w.dragMode = 1
		w.startDrag(e)
	case 1:
		w.updateOrigin(e)
	}

	return true
}

// Drag scrubs the value or adjusts a group of fields.
func (w *Number) Drag(e *input.Event) int {
	starting := w.dragMode == 0
	if !w.BeginDrag(e) {
		return 1
	}

	if starting {
		len2 := float32(e.Dx)*float32(e.Dx) + float32(e.Dy)*float32(e.Dy)
		if w.Ctx() != nil && float32(e.Dy)*float32(e.Dy) > 0.75*0.75*len2 {
			w.dragMode = 2
			w.Selected = true
			w.multi = []dragField{{w, w.dragStart}}
			w.multiX0 = e.X
			w.Invalidate()

			return 1
		}
	}

	if w.dragMode >= 2 && w.multiDrag(e) {
		return 1
	}

	w.ApplyDrag(e, w.dragValue(float64(e.X), e.Mods))

	return 1
}

// DragOrigin returns the horizontal anchor and value for the current precision.
func (w *Field) DragOrigin() (float64, float64) {
	return w.dragX0, w.dragStart
}

// ApplyDrag updates a scrubbed value and any linked fields.
func (w *Field) ApplyDrag(e *input.Event, value float64) {
	w.scrub(value)

	if e.Alt() {
		w.adjustLinked(w.Value - w.dragOrig)
	}
}

// EndDrag reports whether the release should be handled as a click.
func (w *Field) EndDrag(e *input.Event) bool {
	w.rollback = nil

	w.linked = nil

	mode := w.dragMode

	w.dragMode = 0

	if mode < 0 || w.Edit != nil {
		return false
	}

	if e.Dragged && (mode >= 2 || w.Value != w.dragOrig) {
		return false
	}

	if !e.Dragged && !e.Inside {
		return false
	}

	return true
}

// Release steps at either arrow or opens the editor.
func (w *Number) Release(e *input.Event) int {
	if w.dragMode >= 2 {
		w.endMulti(false)
	}

	if !w.EndDrag(e) {
		return 1
	}

	aw := w.arrowWidth()
	switch {
	case e.Lx < aw:
		w.StepBy(-1)
	case e.Lx >= w.W-aw:
		w.StepBy(1)
	default:
		w.Activate()
	}

	return 1
}

// Key handles numeric shortcuts and inline text editing.
func (w *Field) Key(e *input.Event) int {
	owner := w.OwnerBase()
	if w.Edit != nil {
		return w.EditKey(e)
	}

	if rasm.ValueKey(owner, e) {
		return 1
	}

	return 0
}

// Wheel steps the value in the scroll direction.
func (w *Field) Wheel(e *input.Event) int {
	return rasm.ValueWheel(w.OwnerBase(), e)
}

// PointerMove updates the hovered arrow zone on a number field.
func (w *Number) PointerMove(e *input.Event) int {
	aw := w.arrowWidth()
	zone := 0

	if e.Lx < aw {
		zone = 1
	} else if e.Lx >= w.W-aw {
		zone = 2
	}

	if zone != w.Hot {
		w.Hot = zone
		w.Invalidate()

		return 1
	}

	return 0
}

// Leave clears the hovered arrow.
func (w *Number) Leave() int {
	w.Hot = -1

	return 1
}

// Measure includes the label and formatted value in the preferred width.
func (w *Field) Measure(rd *rasm.Renderer) (float32, float32) {
	tw := text.PlainWidth(rd, w.Display())
	if w.Label != "" {
		tw += text.PlainWidth(rd, w.Label) + text.PlainWidth(rd, ": ")
	}

	return max(tw+2*rd.LayoutUnit(), 5*rd.LayoutUnit()), rd.LayoutUnit()
}

// Arrange fits the captions to the control.
func (w *Number) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
	w.valueCaption.Fit(rd)
}

// Draw paints the numeric field and its editing or display text.
func (w *Number) Draw(rd *rasm.Renderer) {
	if w.Edit != nil {
		w.caption.Clear()
		w.valueCaption.Clear()
		w.DrawEditing(rd)

		return
	}

	r := rasm.NodeRect(w)
	st := rasm.StateOf(w)

	ink := drawBackground(rd, r, w.Hot, w.Corners, st)
	Inset(&r)
	text.Pair(rd, r, w.caption, w.valueCaption, w.Label, w.Display(), ink)
}

// SetMin sets the lower bound when the field exists.
func (w *Number) SetMin(v float64) {
	if w != nil {
		w.NumericRange.SetMin(v)
	}
}

// SetMax sets the upper bound when the field exists.
func (w *Number) SetMax(v float64) {
	if w != nil {
		w.NumericRange.SetMax(v)
	}
}

// SetStep sets the increment when the field exists.
func (w *Number) SetStep(v float64) {
	if w != nil {
		w.NumericRange.SetStep(v)
	}
}

// SetPrecision sets display precision when the field exists.
func (w *Number) SetPrecision(p int) {
	if w != nil {
		w.NumericRange.SetPrecision(p)
	}
}

// SetRange sets both inclusive bounds.
func (w *Field) SetRange(lo, hi float64) {
	w.SetMin(lo)
	w.SetMax(hi)
}

// SetRange sets both inclusive bounds.
func (w *Number) SetRange(lo, hi float64) {
	w.SetMin(lo)
	w.SetMax(hi)
}

var (
	_ rasm.Presser      = (*Number)(nil)
	_ rasm.Dragger      = (*Number)(nil)
	_ rasm.Releaser     = (*Number)(nil)
	_ rasm.Canceler     = (*Number)(nil)
	_ rasm.Mover        = (*Number)(nil)
	_ rasm.Leaver       = (*Number)(nil)
	_ rasm.TextProvider = (*Number)(nil)
	_ rasm.TextParser   = (*Number)(nil)
)

// WidgetInfo identifies an interactive numeric value field.
func (*Number) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:       "number",
		A11yRole:   rasm.RoleSpinButton,
		Flags:      rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:       rasm.CapTextInput | rasm.CapNoIme,
		Cursor:     input.CursorEW,
		DragCursor: input.CursorNone,
	}
}

// Snap applies Ctrl snapping with a Shift modifier and leaves range endpoints unchanged.
func (w *Number) Snap(v float64, mods int) float64 {
	rng := w.Vmax - w.Vmin
	if rng >= 21 && !strings.Contains(w.Suffix, "°") {
		rng = 20
	}

	return w.SnapRange(v, mods, rng)
}

// SnapRange preserves endpoints and snaps integer or decimal values within the given span.
func (w *Field) SnapRange(v float64, mods int, rng float64) float64 {
	if mods&input.Ctrl == 0 || v == w.Vmin || v == w.Vmax {
		return v
	}

	small := mods&input.Shift != 0

	if w.Integer {
		t := int64(v)
		m := int64(10)

		if small {
			m = 100
		}

		return float64(m * (t / m))
	}

	return SnapFloat(v, rng, small)
}

// HoveredIndex returns the active number field zone or -1.
func (w *Number) HoveredIndex() int {
	return w.Hot
}

// Move the drag origin at a limit so reversing the drag responds immediately.
func (w *Number) dragValue(mx float64, mods int) float64 {
	vmin, vmax := w.Vmin, w.Vmax
	fac := ScrubStep(w.Integer, vmax-vmin, w.Step, mods)
	t := w.dragStart + (mx-w.dragX0)*fac

	if w.Integer {
		t = float64(int64(t))
	}

	t = w.Snap(t, mods)
	if t < vmin {
		w.dragX0 -= (vmin - t) / fac

		t = vmin
	} else if t > vmax {
		w.dragX0 -= (vmax - t) / fac

		t = vmax
	}

	return t
}

// TakeScrub reports and consumes a direct manipulation since the previous draw.
func (w *Field) TakeScrub() bool {
	moved := w.scrubbed

	w.scrubbed = false

	return moved
}

// multiDrag reports whether the gesture consumed this motion.
func (w *Number) multiDrag(e *input.Event) bool {
	ctx := w.Ctx()
	if ctx == nil {
		return true
	}

	threshold := max(3, int(0.25*float32(rasm.RendererOf(w).Unit())))
	if w.dragMode == 2 { // collecting
		under := rasm.As[*Number](ctx.HitAt(w.X+w.W/2, e.Y))
		if under != nil && under.Enabled() && !under.Selected {
			under.Selected = true
			w.multi = append(w.multi, dragField{under, under.Value})
			under.Invalidate()
		}

		if scalar.AbsInt(e.X-w.multiX0) <= threshold {
			return true
		}

		// Resume scrubbing immediately if no other field joined.
		if len(w.multi) == 1 {
			w.endMulti(false)

			w.dragMode = 1
			w.updateOrigin(e)

			return false
		}

		w.dragMode = 3
		w.multiX0 = e.X

		return true
	}

	// SetValue callbacks can detach a field and end the drag.
	for _, field := range w.multi {
		m := field.node

		m.dragStart = field.start
		m.dragX0 = float64(w.multiX0)
		m.dragMods = e.Mods
		m.scrub(m.dragValue(float64(e.X), e.Mods))

		if w.multi == nil {
			break
		}
	}

	return true
}

func (w *Number) arrowWidth() int {
	return min(w.W/3, int(float32(w.H)*0.7))
}

// DrawEditing draws the active numeric editor.
func (w *Field) DrawEditing(rd *rasm.Renderer) {
	owner := w.OwnerBase()
	r := rasm.NodeRect(owner)
	colors := rd.WidgetState(&rd.Theme.Textfield, rasm.STSelect|rasm.STTextInput)
	textfield.DrawBackground(rd, &colors, r, rasm.STSelect, owner.Corners)
	textfield.DrawEdit(w.Edit, rd, &r, colors.Text)
}

func (w *Number) endMulti(restore bool) {
	if restore {
		for _, field := range w.multi {
			field.node.restoreScrub(field.start)

			if w.multi == nil {
				return
			}
		}
	}

	for _, field := range w.multi {
		field.node.rollback = nil
		field.node.Selected = false
		field.node.Invalidate()
	}

	w.multi = nil
}

// LabelValue returns the control's label.
func (w *Field) LabelValue() string {
	return w.Label
}

// SetLabel sets the control's label.
func (w *Field) SetLabel(s string) {
	w.Label = s

	w.NumericRange.OwnerBase().Relayout()
	w.NumericRange.OwnerBase().Invalidate()
}

// updateOrigin restarts the drag when precision changes.
func (w *Field) updateOrigin(e *input.Event) {
	if e.Mods&input.Shift != w.dragMods&input.Shift {
		w.dragMods = e.Mods
		w.dragStart = w.Value
		w.dragX0 = float64(e.X)
	}
}

// startDrag excludes motion inside the drag threshold.
func (w *Field) startDrag(e *input.Event) {
	th := max(3, int(0.15*float32(rasm.RendererOf(w.NumericRange.OwnerBase()).Unit())))

	w.dragX0 = float64((e.X - e.Dx) + scalar.ClampI(e.Dx, -th, th))
	w.dragStart = w.Value
	w.dragMods = e.Mods
}

func (w *Field) unlink() {
	if w.group == nil {
		return
	}

	members := *w.group
	i := slices.Index(members, w)

	*w.group = slices.Delete(members, i, i+1)
	w.group = nil
	w.linked = nil
}

func (w *Field) canEdit(peer *Field) bool {
	if peer == nil || w.group == nil || peer.group != w.group {
		return false
	}

	base := peer.OwnerBase()
	ctx := w.NumericRange.OwnerBase().Ctx()

	if ctx == nil || base.Ctx() != ctx || !base.AnimationVisible() {
		return false
	}

	for p := range base.Lineage() {
		if !p.Enabled() {
			return false
		}
	}

	return true
}

func (w *Field) adjustLinked(delta float64) {
	group := w.group
	for i := range w.linked {
		if w.group != group || w.dragMode < 0 || i >= len(w.linked) {
			return
		}

		peer := &w.linked[i]
		node := peer.node

		if !w.canEdit(node) {
			continue
		}

		value := peer.start + delta
		if node.ClampValue(value) == node.Value {
			continue
		}

		if !peer.edited && node.onScrubStart != nil {
			peer.rollback = node.onScrubStart()
			if w.group != group || w.dragMode < 0 || !w.canEdit(peer.node) {
				continue
			}
		}

		peer.edited = true
		node.scrubbed = true
		node.SetValue(value)
	}
}

func (w *Field) scrub(value float64) {
	w.scrubbed = true
	if w.onScrubStart != nil && w.rollback == nil && w.ClampValue(value) != w.Value {
		w.rollback = w.onScrubStart()
		if w.rollback == nil {
			w.rollback = func() {}
		}
	}

	w.SetValue(value)
}

func (w *Field) restoreScrub(value float64) {
	if undo := w.rollback; undo != nil {
		w.rollback = nil

		undo()
	}

	w.SetValue(value)
}

// ScrubStep returns the value change per pixel for a numeric drag.
func ScrubStep(integer bool, span, step float64, mods int) float64 {
	if integer {
		switch {
		case span > 256:
			return 1
		case span > 32:
			return 0.5
		default:
			return 1.0 / 16
		}
	}

	if step <= 0 {
		step = 0.01
	}

	if mods&input.Shift != 0 {
		step *= 0.1
	}

	return step
}

// SnapFloat rounds a value to the grid for its range.
func SnapFloat(v, span float64, fine bool) float64 {
	f := 1.0
	if fine {
		f = 0.1
	}

	if span < 2.10 {
		return math.Round(v*10/f) * 0.1 * f
	}

	if span < 21 {
		return math.Round(v/f) * f
	}

	return math.Round(v*0.1/f) * 10 * f
}

// NumericRange adds stepping, rounding and formatting to a bounded value.
type NumericRange struct {
	ValueRange
	Integer   bool
	Step      float64
	Precision int
	Suffix    string
}

// Bounds reports limits, increment and which limits are active.
func (v *NumericRange) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return v.Vmin, v.Vmax, v.Step, v.HasMin, v.HasMax
}

// FormatNumber formats a value using the field's integer and precision settings.
func (r *NumericRange) FormatNumber(v float64) string {
	if r.Integer {
		return strconv.Itoa(int(math.Floor(v + 0.5)))
	}

	prec := r.Precision
	if prec <= 6 {
		prec = calcFloatPrecision(prec, v)
	}

	return strconv.FormatFloat(v, 'f', prec, 64)
}

// SetSuffix sets the text appended to the displayed value.
func (v *NumericRange) SetSuffix(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Suffix = s

	n.Invalidate()
}

// SetStep sets the increment used for numeric adjustments.
func (v *NumericRange) SetStep(value float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Step = value
}

// SetPrecision sets the number of decimal places displayed.
func (v *NumericRange) SetPrecision(p int) {
	n := v.OwnerBase()
	n.Stale()

	v.Precision = p

	n.Invalidate()
}

// SetInteger switches numeric input to whole values.
func (v *NumericRange) SetInteger(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Integer, on, false)
}

// AttachTo initializes the component when its owner is constructed.
func (r *NumericRange) AttachTo(n *rasm.Base) {
	r.Binding.AttachTo(n)

	r.Precision = cmp.Or(r.Precision, 3)
	r.Step = cmp.Or(r.Step, 0.1)
	r.Vmax = cmp.Or(r.Vmax, 1)
}

// Clamp applies the value constraints of this control.
func (r *NumericRange) Clamp(v float64) float64 {
	v = r.ValueRange.Clamp(v)
	if r.Integer {
		v = math.Floor(v + 0.5)
	}

	return v
}

const uiPrecisionFloatMax = 6

const maxPow = 10000000.0 // One guard digit beyond the display precision.

// calcFloatPrecision returns the decimal places to display, increasing precision for small values.
func calcFloatPrecision(prec int, value float64) int {
	prec = min(max(prec, 0), uiPrecisionFloatMax)

	// Only small values need extra decimal places.
	value = math.Abs(value)
	if value < math.Pow10(-prec) && value > 1.0/maxPow {
		valueI := int(math.Round(value * maxPow))
		if valueI != 0 {
			const precSpan = 3 // show: 0.01001, 5 would allow 0.0100001

			precMin := -1

			var decFlag uint

			i := uiPrecisionFloatMax
			for i != 0 && valueI != 0 {
				if valueI%10 != 0 {
					decFlag |= 1 << i

					precMin = i
				}

				valueI /= 10
				i--
			}

			// a small value whose second-to-last digit is nonzero uses it
			decFlag = (decFlag >> (precMin + 1)) & ((1 << precSpan) - 1)
			prec = max(precMin+bits.Len(decFlag), prec)
		}
	}

	return min(max(prec, 0), uiPrecisionFloatMax)
}

// Inset reserves space for the arrows on either side of a numeric caption.
func Inset(r *image.Rectangle) {
	pad := int(0.425 * float32(r.Dy()))

	r.Min.X += pad

	r.Max.X -= pad
}

func drawArrow(rd *rasm.Renderer, rect image.Rectangle, side byte, ink [4]uint8) {
	h := float32(rect.Dy())
	cx := float32(rect.Min.X) + 0.4*h
	size := -0.3 * h

	if side == 'r' {
		cx = float32(rect.Max.X) - 0.4*h
		size = -size
	}

	rd.Chevron(cx, float32(rect.Min.Y)+0.5*h, size, false, ink)
}

func drawBackground(rd *rasm.Renderer, rect image.Rectangle, hot, corners, state int) [4]uint8 {
	w := rd.WidgetState(&rd.Theme.Num, state)
	if state&rasm.STSelect != 0 {
		w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
	}

	rad := rd.WidgetRadius(&w)
	shape := rd.Shape(rect, corners, rad, &w)

	if state&rasm.STAlignDown != 0 {
		shape.Emboss = [4]float32{}
	}

	if state&rasm.STHover == 0 {
		rd.R.WidgetBase(&shape)

		return w.Text
	}

	copy(w.Item[:3], w.Text[:3])

	draw := func(r image.Rectangle, mask int, radius float32, side byte, hover bool) {
		color := w
		if hover {
			rasm.WidgetActiveColor(&color)
		}

		zone := rd.Shape(r, mask, radius, &color)

		zone.Outline, zone.Emboss = [4]float32{}, [4]float32{}
		rd.R.WidgetBase(&zone)

		if side != 0 {
			drawArrow(rd, r, side, color.Item)
		}
	}

	px := int(rd.Px())
	width := min(rect.Dx()/3, int(float32(rect.Dy())*0.7))
	left, right := rect, rect

	left.Max.X = rect.Min.X + width + px
	right.Min.X = rect.Max.X - width - px

	draw(left, corners&^(rasm.CnrTR|rasm.CnrBR), rad, 'l', hot == 1)
	draw(right, corners&^(rasm.CnrTL|rasm.CnrBL), rad, 'r', hot == 2)

	rect.Min.X, rect.Max.X = rect.Min.X+width-px, rect.Max.X-width+px

	draw(rect, 0, 0, 0, hot != 1 && hot != 2)

	shape.Inner1, shape.Inner2 = [4]float32{}, [4]float32{}
	rd.R.WidgetBase(&shape)

	return w.Text
}

// ClampItems silently bounds the current selection after its item list changes.
func (v *Scalar) ClampItems(count int) {
	if int(v.Value) >= count {
		v.Value = float64(max(0, count-1))
	}
}

// ScalarValue returns the current numeric value.
func (v *Scalar) ScalarValue() float64 {
	return v.Value
}

// SetDefault sets the value restored by a reset.
func (v *Scalar) SetDefault(value float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Defval = value
	v.defaultSet = true
}

// SetValueInitial sets the numeric value and uses the first assignment as the reset default.
func (v *Scalar) SetValueInitial(value float64) {
	n := v.OwnerBase()
	n.Stale()

	if !v.defaultSet {
		v.SetDefault(value)
	}

	v.SetValueSilent(value)
}

// ClampValue applies the widget's bounds and rounding rules.
func (s *Scalar) ClampValue(v float64) float64 {
	if c, ok := s.OwnerBase().Widget.(interface{ Clamp(float64) float64 }); ok {
		return c.Clamp(v)
	}

	return v
}

// SetValueSilent clamps and stores the value, requesting layout and redraw without notification.
func (s *Scalar) SetValueSilent(v float64) {
	n := s.OwnerBase()

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	s.Value = v

	n.Relayout()
	n.Invalidate()
}

// SetValue clamps the value and requests layout and notification only on change.
func (s *Scalar) SetValue(v float64) {
	n := s.OwnerBase()

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	if !s.NoUndo {
		rasm.RecordUndo(n, rasm.UndoNumber)
	}

	s.Value = v

	n.Relayout()
	rasm.Changed(n)
}

// Scalar tracks a numeric or boolean value and its reset target.
type Scalar struct {
	rasm.ChangeHook
	NoUndo     bool // The owner manages its own edit history.
	defaultSet bool
	rasm.Binding
	Value, Defval float64
}

// ValueRange constrains a scalar to optional lower and upper limits.
type ValueRange struct {
	Scalar
	HasMin, HasMax bool
	Vmin, Vmax     float64
}

// SetMin sets the lower bound for numeric input.
func (v *ValueRange) SetMin(value float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Vmin = value
	v.HasMin = true
}

// SetMax sets the upper bound for numeric input.
func (v *ValueRange) SetMax(value float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Vmax = value
	v.HasMax = true
}

// Clamp applies the value constraints of this control.
func (r *ValueRange) Clamp(v float64) float64 {
	if r.HasMin && v < r.Vmin {
		v = r.Vmin
	}

	if r.HasMax && v > r.Vmax {
		v = r.Vmax
	}

	return v
}

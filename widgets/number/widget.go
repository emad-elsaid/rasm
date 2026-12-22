// SPDX-License-Identifier: GPL-3.0-or-later

// Package number provides scrubbable numeric fields and linked editing.
package number

import (
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
)

// Number supports text entry, stepping and horizontal scrubbing.
type Number struct {
	rasm.Base
	rasm.Editing
	rasm.LabelText
	rasm.HoverIndex
	rasm.NumericRange
	linked       []dragField
	units        map[string]float64
	Mixed        bool // Open a blank editor and notify on explicit entry of the displayed value.
	onScrubStart func() func()
	rollback     func()

	DragMode            int
	sliderMoved         bool
	Selected            bool
	multi               []dragField
	multiX0             int
	DragX0              float64
	DragF0              float32
	DragStart, DragOrig float64
	DragMods            int
}

type dragField struct {
	node  *Number
	start float64
}

// New creates a scrubbable field with integer or floating-point steps.
func New(label string, value float64, o Opt) *Number {
	w := &Number{}
	rasm.InitBase(w, &w.LabelText, &w.HoverIndex, &w.NumericRange)

	w.Vmin = -1e30
	w.Vmax = 1e30
	o.Configure(w, label, value)

	return w
}

// EvalNumber evaluates a numeric expression and rejects nonfinite results.
func EvalNumber(text string) (float64, bool) {
	return rasm.EvalNumber(text)
}

// LinkFields links Alt-drag peers and enables vector shortcuts on their parent column.
func LinkFields(fields []*Number) {
	for _, field := range fields {
		if field == nil {
			continue
		}

		field.linked = make([]dragField, 0, len(fields)-1)

		for _, peer := range fields {
			if peer != nil && peer != field {
				field.linked = append(field.linked, dragField{node: peer})
			}
		}

		if col := rasm.As[*column.Column](field.Parent); col != nil {
			col.Vector = true
		}
	}
}

// IsSelected reports whether the field participates in a multi-field drag.
func (w *Number) IsSelected() bool {
	return w.Selected
}

// Display returns the formatted value including its unit suffix.
func (w *Number) Display() string {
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
func (w *Number) ToText() (string, bool) {
	return w.FormatNumber(w.Value), true
}

// FromText evaluates an expression in the longest matching trailing unit.
func (w *Number) FromText(s string) bool {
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

	v, ok := rasm.EvalNumber(strings.TrimSpace(strings.TrimSuffix(s, suffix)))

	v *= scale

	if !ok || !(scale > 0) || math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}

	if w.Mixed && w.ClampValue(v) == w.Value {
		rasm.Changed(w)
	} else {
		w.SetValue(v)
	}

	return true
}

// StepBy steps the value in the given direction, using 0.01 or 1 for sliders.
func (w *Number) StepBy(dir int) {
	step := w.Step
	if w.isSlider() {
		if w.Integer {
			step = 1
		} else {
			step = 0.01
		}
	}

	w.SetValue(w.Value + float64(dir)*step)
}

// Reset restores the default value.
func (w *Number) Reset() {
	w.SetValue(w.Defval)
}

// Negate reverses the sign within the field bounds.
func (w *Number) Negate() {
	w.SetValue(-w.Value)
}

// Activate opens the inline numeric editor.
func (w *Number) Activate() {
	if w.Mixed {
		rasm.BeginEdit(w, "", true)

		return
	}

	rasm.BeginEdit(w, w.FormatNumber(w.Value), true)
}

// FinishEdit applies the active text only when confirmed.
func (w *Number) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// CursorAt returns the text cursor during editing and the horizontal drag cursor otherwise.
func (w *Number) CursorAt(x, y int) int {
	if w.Edit != nil {
		return rasm.CursorText
	}

	return rasm.CursorEW
}

// Press positions the caret, starts Ctrl-click editing or prepares a drag.
func (w *Number) Press(e *rasm.InputEvent) int {
	if w.Edit != nil {
		rd := rasm.RendererOf(w)
		rd.TeClick(w.Edit, float32(e.Lx-rd.Pad()), rasm.EvShift(e))
		w.Invalidate()

		return 1
	}

	if rasm.EvCtrl(e) {
		w.Activate()

		w.DragMode = -1

		return 1
	}

	w.DragStart = w.Value
	w.DragOrig = w.Value
	w.DragMode = 0
	w.sliderMoved = false

	for i, peer := range w.linked {
		w.linked[i].start = peer.node.Value
	}

	return 1
}

// Cancel restores the values captured at the start of the drag.
func (w *Number) Cancel() {
	if w.DragMode >= 2 {
		w.endMulti(true)
	} else if w.DragMode >= 0 {
		w.restoreScrub(w.DragOrig)

		for _, peer := range w.linked {
			peer.node.restoreScrub(peer.start)
		}
	}

	w.DragMode = -1 // ignore the rest of this drag
}

// ForgetDrag ends a multi-field drag if any field belongs to the removed subtree.
func (w *Number) ForgetDrag(subtree *rasm.Base) {
	for _, field := range w.multi {
		if field.node.IsWithin(subtree) {
			w.endMulti(false)

			w.DragMode = -1

			return
		}
	}
}

// Dbl selects a word during text editing or handles a normal press otherwise.
func (w *Number) Dbl(e *rasm.InputEvent) int {
	if w.Edit != nil {
		rd := rasm.RendererOf(w)
		rasm.TeSelectWord(w.Edit, rd.TeIndexAt(w.Edit, float32(e.Lx-rd.Pad())))
		w.Invalidate()

		return 1
	}

	return w.Press(e)
}

// Drag scrubs the value or adjusts a group of fields.
func (w *Number) Drag(e *rasm.InputEvent) int {
	if w.Edit != nil {
		rd := rasm.RendererOf(w)
		rd.TeDrag(w.Edit, float32(e.Lx-rd.Pad()))
		w.Invalidate()

		return 1
	}

	if w.DragMode < 0 {
		return 1 // cancelled
	}

	if w.DragMode == 0 { // the gesture decides: vertical = multi-drag
		len2 := float32(e.Dx)*float32(e.Dx) + float32(e.Dy)*float32(e.Dy)
		margin := 0.25 * float32(rasm.RendererOf(w).Unit())

		if len2 <= margin*margin {
			return 1
		}

		w.dragOrigin(e)

		// Only plain number fields participate.
		if rasm.Is[*Number](w) && w.Ctx() != nil && float32(e.Dy)*float32(e.Dy) > 0.75*0.75*len2 {
			w.DragMode = 2
			w.Selected = true
			w.multi = []dragField{{w, w.DragStart}}
			w.multiX0 = e.X
			w.Invalidate()

			return 1
		}

		w.DragMode = 1
	}

	if w.DragMode >= 2 && w.multiDrag(e) {
		return 1
	}

	w.scrub(w.scrubValue(e))

	if rasm.EvAlt(e) { // Alt edits all linked fields by the same amount.
		w.adjustLinked(w.Value - w.DragOrig)
	}

	return 1
}

// Release ends scrubbing and handles clicks that did not change the value.
func (w *Number) Release(e *rasm.InputEvent) int {
	w.rollback = nil

	for _, peer := range w.linked {
		peer.node.rollback = nil
	}

	if w.DragMode >= 2 {
		w.endMulti(false)
	}

	mode := w.DragMode

	w.DragMode = 0

	if mode < 0 || w.Edit != nil {
		return 1
	}

	if e.Dragged && (mode >= 2 || w.Value != w.DragOrig) {
		return 1
	}

	if !e.Dragged && !e.Inside {
		return 1
	}

	if rasm.Is[*Number](w) {
		aw := w.arrowWidth()
		if e.Lx < aw {
			w.StepBy(-1)

			return 1
		}

		if e.Lx >= w.W-aw {
			w.StepBy(1)

			return 1
		}
	}

	w.Activate()

	return 1
}

// Key handles numeric shortcuts and inline text editing.
func (w *Number) Key(e *rasm.InputEvent) int {
	if w.Edit != nil {
		return rasm.EditKey(w, e)
	}

	if rasm.ValueKey(w, e) {
		return 1
	}

	return 0
}

// Wheel steps the value in the scroll direction.
func (w *Number) Wheel(e *rasm.InputEvent) int {
	return rasm.ValueWheel(w, e)
}

// PointerMove updates the hovered arrow zone on a number field.
func (w *Number) PointerMove(e *rasm.InputEvent) int {
	if !rasm.Is[*Number](w) {
		return 0
	}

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
func (w *Number) Measure(rd *rasm.Renderer) (int, int) {
	tw := rd.TextWidth(w.Display(), false)
	if w.Label != "" {
		tw += rd.TextWidth(w.Label, false) + rd.TextWidth(": ", false)
	}

	return max(int(tw)+2*rd.Unit(), 5*rd.Unit()), rd.Unit()
}

// Draw paints the numeric field and its editing or display text.
func (w *Number) Draw(rd *rasm.Renderer) {
	if w.Edit != nil {
		w.drawEditing(rd)

		return
	}

	if w.isSlider() {
		w.drawSlider(rd)

		return
	}

	r := rasm.NodeRect(w)
	st := rasm.StateOf(w)

	if st&rasm.STHover != 0 {
		switch w.Hot {
		case 1:
			st |= rasm.STHoverLeft
		case 2:
			st |= rasm.STHoverRight
		}
	}

	colors := rd.WidgetState(&rd.Theme.Num, st)
	rd.WidgetNumbut(&colors, &r, st, w.Corners)
	w.drawTexts(rd, r, colors.Text)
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
		Cursor:     rasm.CursorEW,
		DragCursor: rasm.CursorNone,
	}
}

// Snap applies Ctrl snapping with a Shift modifier and leaves range endpoints unchanged.
func (w *Number) Snap(v float64, mods int) float64 {
	if mods&rasm.Ctrl == 0 || v == w.Vmin || v == w.Vmax {
		return v
	}

	small := mods&rasm.Shift != 0

	if w.Integer {
		t := int64(v)
		m := int64(10)

		if small {
			m = 100
		}

		return float64(m * (t / m))
	}

	rng := w.Vmax - w.Vmin
	if w.isSlider() && small {
		if rng < 2.10 {
			return math.Round(v*100.0) * 0.01
		}

		if rng < 21.0 {
			return math.Round(v*10.0) * 0.1
		}

		return math.Round(v)
	}

	if w.isSlider() {
		return SnapFloat(v, rng, false)
	}

	// too coarse for unbounded floats, but allowed for degrees
	if rng >= 21.0 && !strings.Contains(w.Suffix, "°") {
		rng = 20.0
	}

	return SnapFloat(v, rng, small)
}

func (w *Number) isSlider() bool {
	return w.Meta.A11yRole == rasm.RoleSlider
}

func (w *Number) drawSlider(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	st := rasm.StateOf(w)
	colors := rd.WidgetState(&rd.Theme.Numslider, st)
	timing := rd.Theme.Motion.Color

	if w.sliderMoved {
		timing = rasm.Transition{}
		w.sliderMoved = false
	}

	factor := rd.Tween("fill", w.sliderFraction(), timing)
	rd.WidgetNumslider(&colors, &r, st, w.Corners, factor)
	w.drawTexts(rd, r, colors.Text)
}

// Move the drag origin at a limit so reversing the drag responds immediately.
func (w *Number) dragValue(mx float64, mods int) float64 {
	vmin, vmax := w.Vmin, w.Vmax
	fac := ScrubStep(w.Integer, vmax-vmin, w.Step, mods)
	t := w.DragStart + (mx-w.DragX0)*fac

	if w.Integer {
		t = float64(int64(t))
	}

	t = w.Snap(t, mods)
	if t < vmin {
		w.DragX0 -= (vmin - t) / fac

		t = vmin
	} else if t > vmax {
		w.DragX0 -= (vmax - t) / fac

		t = vmax
	}

	return t
}

// The slider tracks pointer motion across its width at 1/20 speed with Shift.
func (w *Number) sliderDragValue(mx float64, mods int) float64 {
	width := float64(max(1, w.W))
	fac := 1.0

	if mods&rasm.Shift != 0 {
		fac = 0.05
	}

	mxFl := w.DragX0*(1.0-fac) + mx*fac
	f := rasm.ClampD((mxFl-w.DragX0)/width+float64(w.DragF0), 0, 1)
	// Restore the press point without correcting for continuous mouse motion.
	t := w.Vmin + f*(w.Vmax-w.Vmin)
	if w.Integer {
		t = math.Round(t)
	}

	return w.Snap(t, mods)
}

func (w *Number) sliderFraction() float32 {
	span := w.Vmax - w.Vmin
	if span == 0 {
		return 0
	}

	return float32((w.Value - w.Vmin) / span)
}

// Pressing or releasing Shift restarts scrubbing from here.
func (w *Number) scrubValue(e *rasm.InputEvent) float64 {
	if e.Mods&rasm.Shift != w.DragMods&rasm.Shift {
		w.DragMods = e.Mods
		if w.isSlider() {
			w.DragF0 = w.sliderFraction()
		} else {
			w.DragStart = w.Value
		}

		w.DragX0 = float64(e.X)
	}

	if w.isSlider() {
		return w.sliderDragValue(float64(e.X), e.Mods)
	}

	return w.dragValue(float64(e.X), e.Mods)
}

// dragOrigin excludes motion inside the drag threshold.
func (w *Number) dragOrigin(e *rasm.InputEvent) {
	th := max(3, int(0.15*float32(rasm.RendererOf(w).Unit()))) // the core's drag threshold

	w.DragX0 = float64((e.X - e.Dx) + rasm.ClampI(e.Dx, -th, th))
	w.DragF0 = w.sliderFraction()
	w.DragStart = w.Value
	w.DragMods = e.Mods
}

// multiDrag reports whether the gesture consumed this motion.
func (w *Number) multiDrag(e *rasm.InputEvent) bool {
	ctx := w.Ctx()
	if ctx == nil {
		return true
	}

	threshold := max(3, int(0.25*float32(rasm.RendererOf(w).Unit())))
	if w.DragMode == 2 { // collecting
		under := rasm.As[*Number](ctx.HitAt(w.X+w.W/2, e.Y))
		if under != nil && under.Enabled() && !under.Selected {
			under.Selected = true
			w.multi = append(w.multi, dragField{under, under.Value})
			under.Invalidate()
		}

		if rasm.AbsInt(e.X-w.multiX0) <= threshold {
			return true
		}

		// Resume scrubbing immediately if no other field joined.
		if len(w.multi) == 1 {
			w.endMulti(false)

			w.DragMode = 1

			return false
		}

		w.DragMode = 3
		w.multiX0 = e.X

		return true
	}

	// SetValue callbacks can detach a field and end the drag.
	for _, field := range w.multi {
		m := field.node

		m.DragStart = field.start
		m.DragX0 = float64(w.multiX0)
		m.DragMods = e.Mods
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

func (w *Number) drawTexts(rd *rasm.Renderer, r rasm.Rect, color [4]uint8) {
	val := w.Display()
	tr := r // narrowed by the widget (arrow zones), plus the text margin

	if w.Label != "" {
		vw := rd.TextWidth(val, false)
		lr := tr

		lr.Xmax = int(float64(tr.Xmax) - float64(vw) - float64(rd.Pad()))
		rd.TextIn(lr, w.Label, color, rasm.AlignLeft, false)
		rd.TextIn(tr, val, color, rasm.AlignRight, false)
	} else {
		rd.TextIn(tr, val, color, rasm.AlignCenter, false)
	}
}

func (w *Number) drawEditing(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	colors := rd.WidgetState(&rd.Theme.Textfield, rasm.STSelect|rasm.STTextInput)
	rd.WidgetTextbut(&colors, r, rasm.STSelect, w.Corners)
	rd.TeDraw(w.Edit, &r, colors.Text)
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

func (w *Number) adjustLinked(delta float64) {
	for _, peer := range w.linked {
		peer.node.scrub(peer.start + delta)
	}
}

func (w *Number) scrub(value float64) {
	w.sliderMoved = w.isSlider()
	if w.onScrubStart != nil && w.rollback == nil && w.ClampValue(value) != w.Value {
		w.rollback = w.onScrubStart()
		if w.rollback == nil {
			w.rollback = func() {}
		}
	}

	w.SetValue(value)
}

func (w *Number) restoreScrub(value float64) {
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

	if mods&rasm.Shift != 0 {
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

// Configure applies the initial value and options to an initialized field or slider.
func (o Opt) Configure(n *Number, label string, value float64) {
	o.Apply(n.Widget)

	n.units = maps.Clone(o.Units)
	n.onScrubStart = o.OnScrubStart

	if o.Integer {
		n.SetInteger(true)
	}

	if o.Min != nil {
		n.SetMin(*o.Min)
	}

	if o.Max != nil {
		n.SetMax(*o.Max)
	}

	step, precision := 0.1, 3
	if o.Integer {
		step, precision = 1, 0
	}

	if o.Step != nil {
		step = *o.Step
	}

	n.SetStep(step)

	if o.Precision != nil {
		precision = *o.Precision
	}

	n.SetPrecision(precision)

	if o.Suffix != "" {
		n.SetSuffix(o.Suffix)
	}

	if label != "" {
		n.SetLabel(label)
	}

	n.SetValueInitial(value)

	def := value
	if o.Default != nil {
		def = *o.Default
	}

	n.SetDefault(def)

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(n.Widget, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Value) }})
	}
}

// Number fields and sliders: the value text, the click/drag/type
// behavior and the shared number class. Faithful port of
// kit_widgets.c's Numbers section (number_* and slider_*) and the
// number text helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package number

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

// -- the value text ----------------------------------------------------

// numberText is number_text: the plain text, or the unit form with the
// trailing zeros stripped.
func numberText(n *kit.Node) string {
	buf := kit.FormatNumber(n, n.Value)
	if n.Suffix != "" && n.Flags&kit.NFInteger == 0 {
		// BKE_unit_value_as_string: up to five decimals, zeros stripped
		prec := max(n.Precision, 5)
		buf = strconv.FormatFloat(n.Value, 'f', prec, 64)
		if strings.IndexByte(buf, '.') >= 0 {
			buf = strings.TrimRight(buf, "0")
			buf = strings.TrimSuffix(buf, ".")
			if buf == "-0" {
				buf = "0"
			}
		}
	}

	return buf + n.Suffix
}

// NumberDisplay is bk_number_display: the value text as drawn.
func NumberDisplay(n *kit.Node) string {
	if !isNumber(n) {
		return ""
	}

	return numberText(n)
}

// isNumber is is_number.
func isNumber(n *kit.Node) bool {
	return kit.Is[*Number](n) || kit.Is[*Slider](n)
}

func isSlider(n *kit.Node) bool {
	return kit.Is[*Slider](n)
}

func numberState(n *kit.Node) *Number {
	if w, ok := n.Widget.(*Number); ok {
		return w
	}

	return &n.Widget.(*Slider).Number
}

// -- value hooks -------------------------------------------------------

// ToText is number_to_text.
func (w *Number) ToText() (string, bool) {
	n := w.BaseWidget()

	return kit.FormatNumber(n, n.Value), true
}

// numberFromText is number_from_text: the suffix comes off, then the
// rest is an expression.
func numberFromText(n *kit.Node, s string) bool {
	tmp := s
	if n.Suffix != "" {
		ls, lf := len(tmp), len(n.Suffix)
		if ls >= lf && tmp[ls-lf:] == n.Suffix {
			tmp = tmp[:ls-lf]
		}
	}
	v, ok := kit.EvalNumber(tmp)
	if !ok {
		return false
	}
	n.SetValue(v)

	return true
}

// numberStep is number_step: sliders step by a fixed 0.01 or 1.
func numberStep(n *kit.Node, dir int) {
	step := n.Step
	if isSlider(n) {
		if n.Flags&kit.NFInteger != 0 {
			step = 1
		} else {
			step = 0.01
		}
	}
	n.SetValue(n.Value + float64(dir)*step)
}

// Reset is number_reset.
func (w *Number) Reset() {
	n := w.BaseWidget()
	n.SetValue(n.Defval)
}

// Negate is number_negate.
func (w *Number) Negate() {
	n := w.BaseWidget()
	n.SetValue(-n.Value)
}

// numberBeginText is number_begin_text.
func numberBeginText(n *kit.Node) {
	kit.BeginEdit(n, kit.FormatNumber(n, n.Value), true)
}

// FinishEdit applies the active text only when confirmed.
func (w *Number) FinishEdit(confirm bool) {
	n := w.BaseWidget()
	if confirm && n.Edit != nil {
		numberFromText(n, n.Edit.Text)
	}
}

// CursorAt is number_cursor_at.
func (w *Number) CursorAt(x, y int) int {
	n := w.BaseWidget()
	// html_number_cursor/html_range_cursor port deferred: NFHTML uses this path too
	if n.Edit != nil {
		return kit.CursorText
	}

	return kit.CursorEW
}

// -- the drag math -----------------------------------------------------

func integerDragScale(span float64) float64 {
	if span > 256 {
		return 1
	}
	if span > 32 {
		return 0.5
	}

	return 1.0 / 16.0
}

// numberDragValue is number_drag_value: the cursor-warp mapping; past a
// limit the start point moves, so dragging back responds at once.
func numberDragValue(n *kit.Node, mx float64, mods int) float64 {
	state := numberState(n)
	vmin, vmax := n.Vmin, n.Vmax
	if n.Flags&kit.NFInteger != 0 {
		fac := integerDragScale(vmax - vmin)
		t := float64(int64(state.DragStart + (mx-state.DragX0)*fac))
		t = Snap(n, t, mods)
		if t < vmin {
			state.DragX0 -= (vmin - t) / fac
			t = vmin
		} else if t > vmax {
			state.DragX0 += (t - vmax) / fac
			t = vmax
		}

		return t
	}
	fac := 0.01
	if n.Step > 0 {
		fac = n.Step
	}
	if mods&kit.Shift != 0 {
		fac *= 0.1
	}
	t := Snap(n, state.DragStart+(mx-state.DragX0)*fac, mods)
	if t < vmin {
		state.DragX0 -= (vmin - t) / fac
		t = vmin
	} else if t > vmax {
		state.DragX0 -= (vmax - t) / fac
		t = vmax
	}

	return t
}

// sliderDragValue is slider_drag_value: the value follows the pointer
// over the slider's width (Shift: 1/20 the speed).
func sliderDragValue(n *kit.Node, mx float64, mods int) float64 {
	state := numberState(n)
	w := float64(max(1, n.W))
	fac := 1.0
	if mods&kit.Shift != 0 {
		fac = 0.05 // mouse_scale_warp
	}
	mxFl := state.DragX0*(1.0-fac) + mx*fac
	f := kit.ClampD((mxFl-state.DragX0)/w+float64(state.DragF0), 0, 1)
	if ctx := n.Ctx(); ctx != nil { // USE_CONT_MOUSE_CORRECT
		x := int(float64(n.X) + f*w)
		ctx.UngrabX = kit.ClampI(x, n.X, n.X+n.W-1)
		ctx.UngrabY = n.Y + n.H/2
		ctx.HasUngrab = true
	}
	t := n.Vmin + f*(n.Vmax-n.Vmin)
	if n.Flags&kit.NFInteger != 0 {
		t = math.Round(t)
	}

	return Snap(n, t, mods)
}

func sliderFraction(n *kit.Node) float32 {
	span := n.Vmax - n.Vmin
	if span == 0 {
		return 0
	}

	return float32((n.Value - n.Vmin) / span)
}

// scrubValue is scrub_value: a Shift press or release restarts from here.
func scrubValue(n *kit.Node, e *kit.InputEvent) float64 {
	state := numberState(n)
	if e.Mods&kit.Shift != state.DragMods&kit.Shift {
		state.DragMods = e.Mods
		if isSlider(n) {
			state.DragF0 = sliderFraction(n)
		} else {
			state.DragStart = n.Value
		}
		state.DragX0 = float64(e.X)
	}
	if isSlider(n) {
		return sliderDragValue(n, float64(e.X), e.Mods)
	}

	return numberDragValue(n, float64(e.X), e.Mods)
}

// dragOrigin is drag_origin: the motion within the drag threshold is ignored.
func dragOrigin(n *kit.Node, e *kit.InputEvent) {
	state := numberState(n)
	th := max(3, int(0.15*float32(kit.RendererOf(n).Unit()))) // the core's drag threshold
	state.DragX0 = float64((e.X - e.Dx) + kit.ClampI(e.Dx, -th, th))
	state.DragF0 = sliderFraction(n)
	state.DragStart = n.Value
	state.DragMods = e.Mods
}

// -- widget methods ----------------------------------------------------

// numberPress is number_press.
func numberPress(n *kit.Node, e *kit.InputEvent) int {
	state := numberState(n)
	// html_number_press/html_range_press port deferred: NFHTML uses this path too
	if n.Edit != nil {
		rd := kit.RendererOf(n)
		rd.TeClick(n.Edit, float32(e.Lx-rd.Pad()), kit.EvShift(e))
		kit.Invalidate(n)

		return 1
	}
	if kit.EvCtrl(e) { // Blender: Ctrl+click types a value
		numberBeginText(n)
		n.DragMode = -1

		return 1
	}
	state.DragStart = n.Value
	state.DragOrig = n.Value

	n.DragMode = 0
	for i := range n.Linked {
		if i < len(n.LinkedStart) {
			n.LinkedStart[i] = n.Linked[i].Value
		}
	}

	return 1
}

// Cancel is number_cancel.
func (w *Number) Cancel() {
	n := w.BaseWidget()
	// html_range_cancel port deferred: NFHTML uses this path too
	if n.DragMode >= 2 {
		w.endMulti(true)
	} else if n.DragMode >= 0 {
		n.SetValue(numberState(n).DragOrig)

		for i := range n.Linked {
			if i < len(n.LinkedStart) {
				n.Linked[i].SetValue(n.LinkedStart[i])
			}
		}
	}
	n.DragMode = -1 // ignore the rest of this drag
}

const maxMulti = 32

type dragField struct {
	node  *kit.Node
	start float64
}

// ForgetDrag ends a multi-field drag if any field belongs to the removed subtree.
func (w *Number) ForgetDrag(subtree *kit.Node) {
	for _, field := range w.multi {
		if field.node.IsWithin(subtree) {
			w.endMulti(false)
			w.DragMode = -1

			return
		}
	}
}

// multiDrag is multi_drag: collect number fields, then edit them all.
func multiDrag(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}
	w := numberState(n)
	// DRAG_MULTINUM_THRESHOLD_DRAG_X: UI_UNIT_Y / 4
	threshold := max(3, int(0.25*float32(kit.RendererOf(n).Unit())))
	if n.DragMode == 2 { // collecting
		under := ctx.HitAt(n.X+n.W/2, e.Y)
		otherNumber := under != nil && under != n && isNumber(under)
		if otherNumber && under.Enabled() && under.Flags&kit.NFSelected == 0 && len(w.multi) < maxMulti {
			under.Flags |= kit.NFSelected
			w.multi = append(w.multi, dragField{under, under.Value})
			kit.Invalidate(under)
		}
		if kit.AbsInt(e.X-w.multiX0) > threshold && len(w.multi) > 1 {
			n.DragMode = 3 // now edit them all
			w.multiX0 = e.X
		}

		return 1
	}
	// SetValue callbacks can detach a field and end the drag.
	for _, field := range w.multi {
		m := field.node
		state := numberState(m)
		state.DragStart = field.start
		state.DragX0 = float64(w.multiX0)
		span := m.Vmax - m.Vmin
		if span != 0 {
			state.DragF0 = float32((field.start - m.Vmin) / span)
		} else {
			state.DragF0 = 0
		}
		state.DragMods = e.Mods
		if isSlider(m) {
			m.SetValue(sliderDragValue(m, float64(e.X), e.Mods))
		} else {
			m.SetValue(numberDragValue(m, float64(e.X), e.Mods))
		}
		if w.multi == nil {
			break
		}
	}
	ctx.HasUngrab = false

	return 1
}

// Dbl is number_dbl.
func (w *Number) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()
	// html_number_dbl/html_range_press port deferred: NFHTML uses this path too
	if n.Edit != nil {
		rd := kit.RendererOf(n)
		kit.TeSelectWord(n.Edit, rd.TeIndexAt(n.Edit, float32(e.Lx-rd.Pad())))
		kit.Invalidate(n)

		return 1
	}

	return numberPress(n, e)
}

// numberDrag is number_drag.
func numberDrag(n *kit.Node, e *kit.InputEvent) int {
	// html_number_drag/html_range_drag port deferred: NFHTML uses this path too
	if n.Edit != nil {
		rd := kit.RendererOf(n)
		rd.TeDrag(n.Edit, float32(e.Lx-rd.Pad()))
		kit.Invalidate(n)

		return 1
	}
	if n.DragMode < 0 {
		return 1 // cancelled
	}
	if n.DragMode == 0 { // the gesture decides: vertical = multi-drag
		len2 := float32(e.Dx)*float32(e.Dx) + float32(e.Dy)*float32(e.Dy)
		margin := 0.25 * float32(kit.RendererOf(n).Unit())
		if len2 <= margin*margin {
			return 1
		}
		dragOrigin(n, e)
		ctx := n.Ctx()
		if ctx != nil && float32(e.Dy)*float32(e.Dy) > 0.75*0.75*len2 {
			n.DragMode = 2
			n.Flags |= kit.NFSelected
			w := numberState(n)
			w.multi = []dragField{{n, w.DragStart}}
			w.multiX0 = e.X
			kit.Invalidate(n)

			return 1
		}
		n.DragMode = 1
	}
	if n.DragMode >= 2 {
		return multiDrag(n, e)
	}
	n.SetValue(scrubValue(n, e))
	if kit.EvAlt(e) { // Blender: Alt edits all linked fields by the same amount
		delta := n.Value - numberState(n).DragOrig
		for i := range n.Linked {
			if i < len(n.LinkedStart) {
				n.Linked[i].SetValue(n.LinkedStart[i] + delta)
			}
		}
	}

	return 1
}

// arrowW is arrow_w: handle_width.
func arrowW(n *kit.Node) int {
	return min(n.W/3, int(float32(n.H)*0.7))
}

// numberRelease is number_release.
func numberRelease(n *kit.Node, e *kit.InputEvent) int {
	// html_number_release/html_range_release port deferred: NFHTML uses this path too
	ctx := n.Ctx()
	if n.DragMode >= 2 {
		numberState(n).endMulti(false)
	}
	mode := n.DragMode
	n.DragMode = 0
	if mode < 0 || n.Edit != nil {
		return 1
	}
	if e.Dragged && (mode >= 2 || n.Value != numberState(n).DragOrig) {
		return 1
	}
	if ctx != nil {
		ctx.HasUngrab = false // a click: the pointer goes back where it was
	}
	if !e.Dragged && !e.Inside {
		return 1
	}
	if kit.Is[*Number](n) {
		aw := arrowW(n)
		if e.Lx < aw {
			numberStep(n, -1)

			return 1
		}
		if e.Lx >= n.W-aw {
			numberStep(n, 1)

			return 1
		}
	}
	numberBeginText(n)

	return 1
}

// Key is number_key.
func (w *Number) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	// html_number_key/html_range_key port deferred: NFHTML uses this path too
	if n.Edit != nil {
		return kit.EditKey(n, e)
	}
	if kit.ValueKey(n, e) {
		return 1
	}

	return 0
}

// Wheel is number_wheel.
func (w *Number) Wheel(e *kit.InputEvent) int {
	n := w.BaseWidget()
	// html_number_spin port deferred: NFHTML uses the value wheel too
	return kit.ValueWheel(n, e)
}

// PointerMove updates the hovered arrow zone on a number field.
func (w *Number) PointerMove(e *kit.InputEvent) int {
	n := w.BaseWidget()
	// html_number_move port deferred: NFHTML uses this path too
	if !kit.Is[*Number](n) {
		return 0
	}
	aw := arrowW(n)
	zone := 0
	if e.Lx < aw {
		zone = 1
	} else if e.Lx >= n.W-aw {
		zone = 2
	}
	if zone != n.Hot {
		n.Hot = zone
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Leave is number_leave.
func (w *Number) Leave() int {
	n := w.BaseWidget()
	n.Hot = -1

	return 1
}

// Measure includes the label and formatted value in the preferred width.
func (w *Number) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	tw := rd.TextWidth(numberText(n), false)
	if n.Label != "" {
		tw += rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}

	return max(int(tw)+2*rd.Unit(), 5*rd.Unit()), rd.Unit()
}

func numberTexts(rd *kit.Renderer, n *kit.Node, r kit.Rect, color [4]uint8) {
	val := numberText(n)
	tr := r // narrowed by the widget (arrow zones), plus the text margin
	if n.Label != "" {
		vw := rd.TextWidth(val, false)
		lr := tr
		lr.Xmax = int(float64(tr.Xmax) - float64(vw) - float64(rd.Pad()))
		rd.TextIn(lr, n.Label, color, kit.AlignLeft, false)
		rd.TextIn(tr, val, color, kit.AlignRight, false)
	} else {
		rd.TextIn(tr, val, color, kit.AlignCenter, false)
	}
}

func drawEditing(rd *kit.Renderer, n *kit.Node) {
	r := kit.NodeRect(n)
	w := kit.WidgetState(&rd.Theme.Textfield, kit.STSelect|kit.STTextInput)
	rd.WidgetTextbut(&w, r, kit.STSelect, n.Corners)
	rd.TeDraw(n.Edit, &r, w.Text)
}

// Draw paints the numeric field and its editing or display text.
func (w *Number) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	if n.Edit != nil {
		drawEditing(rd, n)

		return
	}
	r := kit.NodeRect(n)
	st := kit.StateOf(n)
	if st&kit.STHover != 0 {
		switch n.Hot {
		case 1:
			st |= kit.STHoverLeft
		case 2:
			st |= kit.STHoverRight
		}
	}
	colors := kit.WidgetState(&rd.Theme.Num, st)
	rd.WidgetNumbut(&colors, &r, st, n.Corners)
	numberTexts(rd, n, r, colors.Text)
}

// Draw paints the range fill beneath the numeric readout.
func (w *Slider) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	if n.Edit != nil {
		drawEditing(rd, n)

		return
	}
	r := kit.NodeRect(n)
	st := kit.StateOf(n)
	colors := kit.WidgetState(&rd.Theme.Numslider, st)
	span := n.Vmax - n.Vmin
	if span == 0 {
		span = 1
	}
	rd.WidgetNumslider(&colors, &r, st, n.Corners, float32((n.Value-n.Vmin)/span))
	numberTexts(rd, n, r, colors.Text)
}

// GetStr implements the number widget's display property.
func (w *Number) GetStr(key string) (string, bool) {
	n := w.BaseWidget()
	if key == "display" {
		return NumberDisplay(n), true
	}

	return "", false
}

// -- the shared value shortcuts (bk_value_key/bk_edit_key) -------------

// -- widget types ------------------------------------------------------

// Number supports text entry, stepping and horizontal scrubbing.
type Number struct {
	kit.Base
	multi               []dragField
	multiX0             int
	DragX0              float64
	DragF0              float32
	DragStart, DragOrig float64
	DragMods            int
}

// SetMin sets the inclusive lower bound through the standard property path.
func (w *Number) SetMin(v float64) {
	kit.SetPropNum(w, "min", v)
}

// SetMax sets the inclusive upper bound through the standard property path.
func (w *Number) SetMax(v float64) {
	kit.SetPropNum(w, "max", v)
}

// SetRange sets both bounds using the same property semantics as SetMin and
// SetMax.
func (w *Number) SetRange(lo, hi float64) {
	w.SetMin(lo)
	w.SetMax(hi)
}

// SetStep sets the value increment through the standard property path.
func (w *Number) SetStep(v float64) {
	kit.SetPropNum(w, "step", v)
}

// SetPrecision sets the displayed decimal precision through the property path.
func (w *Number) SetPrecision(p int) {
	kit.SetPropNum(w, "precision", float64(p))
}

var (
	_ kit.DragHandler   = (*Number)(nil)
	_ kit.HoverHandler  = (*Number)(nil)
	_ kit.TextConverter = (*Number)(nil)
)

// Press positions the caret, starts Ctrl-click editing or prepares a drag.
func (w *Number) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return numberPress(n, e)
}

// Drag scrubs the value or adjusts a group of fields.
func (w *Number) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return numberDrag(n, e)
}

// Release ends scrubbing and handles clicks that did not change the value.
func (w *Number) Release(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return numberRelease(n, e)
}

// FromText parses numeric input and reports whether it was accepted.
func (w *Number) FromText(s string) bool {
	n := w.BaseWidget()

	return numberFromText(n, s)
}

// StepBy adds signed increments using a fixed step for sliders.
func (w *Number) StepBy(dir int) {
	n := w.BaseWidget()
	numberStep(n, dir)
}

// Activate opens the inline numeric editor.
func (w *Number) Activate() {
	n := w.BaseWidget()
	numberBeginText(n)
}

// Slider maps horizontal dragging to a fraction of the value range.
type Slider struct{ Number }

// WidgetInfo identifies an interactive numeric value field.
func (*Number) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:       "number",
		A11yRole:   kit.RoleSpinButton,
		Flags:      kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps:       kit.CapTextInput | kit.CapNoIme,
		Cursor:     kit.CursorEW,
		DragCursor: kit.CursorNone,
	}
}

func (w *Number) endMulti(restore bool) {
	if restore {
		for _, field := range w.multi {
			field.node.SetValue(field.start)
			if w.multi == nil {
				return
			}
		}
	}

	for _, field := range w.multi {
		field.node.Flags &^= kit.NFSelected
		field.node.Invalidate()
	}
	w.multi = nil
}

// WidgetInfo exposes the numeric value as a slider.
func (*Slider) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:       "slider",
		A11yRole:   kit.RoleSlider,
		Flags:      kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps:       kit.CapTabStop | kit.CapNoIme,
		Cursor:     kit.CursorEW,
		DragCursor: kit.CursorNone,
	}
}

// isDegrees is is_degrees.
func isDegrees(n *kit.Node) bool {
	return strings.Contains(n.Suffix, "°")
}

// snapFloat is snap_float.
func snapFloat(v, rng float64, small bool) float64 {
	f := 1.0
	if small {
		f = 0.1
	}
	if rng < 2.10 {
		return math.Round(v*10.0/f) * 0.1 * f
	}
	if rng < 21.0 {
		return math.Round(v/f) * f
	}

	return math.Round(v*0.1/f) * 10.0 * f
}

// Snap is snap: Ctrl snaps, Shift makes it finer, the limits never snap.
func Snap(n *kit.Node, v float64, mods int) float64 {
	if mods&kit.Ctrl == 0 || v == n.Vmin || v == n.Vmax {
		return v
	}
	small := mods&kit.Shift != 0
	if n.Flags&kit.NFInteger != 0 {
		t := int64(v)
		m := int64(10)
		if small {
			m = 100
		}

		return float64(m * (t / m))
	}
	rng := n.Vmax - n.Vmin
	if isSlider(n) && small {
		if rng < 2.10 {
			return math.Round(v*100.0) * 0.01
		}
		if rng < 21.0 {
			return math.Round(v*10.0) * 0.1
		}

		return math.Round(v)
	}
	if isSlider(n) {
		return snapFloat(v, rng, false)
	}
	// too coarse for unbounded floats, but allowed for degrees
	if rng >= 21.0 && !isDegrees(n) {
		rng = 20.0
	}

	return snapFloat(v, rng, small)
}

// Number fields and sliders: the value text, the click/drag/type
// behavior and the shared number class. Faithful port of
// kit_widgets.c's Numbers section (number_* and slider_*) and the
// number text helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

// -- the value text ----------------------------------------------------

// formatNumber is format_number.
func formatNumber(n *Node, v float64) string {
	if n.Flags&NFInteger != 0 {
		return strconv.Itoa(int(math.Floor(v + 0.5)))
	}
	// Blender's UI_calc_float_precision: more decimals for small values
	prec := n.Precision
	if prec <= 6 {
		prec = core.CalcFloatPrecision(n.Precision, v)
	}
	return strconv.FormatFloat(v, 'f', prec, 64)
}

// numberText is number_text: the plain text, or the unit form with the
// trailing zeros stripped.
func numberText(n *Node) string {
	buf := formatNumber(n, n.Value)
	if n.Suffix != "" && n.Flags&NFInteger == 0 {
		// BKE_unit_value_as_string: up to five decimals, zeros stripped
		prec := n.Precision
		if prec < 5 {
			prec = 5
		}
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

// BKNumberDisplay is bk_number_display: the value text as drawn.
func BKNumberDisplay(n *Node) string {
	if !isNumber(n) {
		return ""
	}
	return numberText(n)
}

// isNumber is is_number.
func isNumber(n *Node) bool {
	return n.Class == numberClass || n.Class == sliderClass
}

func isSlider(n *Node) bool { return n.Class == sliderClass }

// -- value hooks -------------------------------------------------------

// numberToText is number_to_text.
func numberToText(n *Node) (string, bool) {
	return formatNumber(n, n.Value), true
}

// evalNumber is BK_eval_number: a failed parse, a math error or a
// non-finite result is no number.
func evalNumber(s string) (float64, bool) {
	e := core.ParseExpr(s, nil)
	if !e.IsValid() {
		return 0, false
	}
	v, status := e.Eval(nil)
	if status != core.EvalSuccess || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}
	return v, true
}

// numberFromText is number_from_text: the suffix comes off, then the
// rest is an expression.
func numberFromText(n *Node, s string) bool {
	tmp := s
	if n.Suffix != "" {
		ls, lf := len(tmp), len(n.Suffix)
		if ls >= lf && tmp[ls-lf:] == n.Suffix {
			tmp = tmp[:ls-lf]
		}
	}
	v, ok := evalNumber(tmp)
	if !ok {
		return false
	}
	n.SetValue(v)
	return true
}

// numberStep is number_step: sliders step by a fixed 0.01 or 1.
func numberStep(n *Node, dir int) {
	step := n.Step
	if isSlider(n) {
		if n.Flags&NFInteger != 0 {
			step = 1
		} else {
			step = 0.01
		}
	}
	n.SetValue(n.Value + float64(dir)*step)
}

// numberReset is number_reset.
func numberReset(n *Node) { n.SetValue(n.Defval) }

// numberNegate is number_negate.
func numberNegate(n *Node) { n.SetValue(-n.Value) }

// numberBeginText is number_begin_text.
func numberBeginText(n *Node) {
	beginEdit(n, formatNumber(n, n.Value), true)
}

// beginEdit is bk_begin_edit: another field's edit confirms first, but
// the C leaves that field's edit pointer in place.
func beginEdit(n *Node, text string, selectAll bool) {
	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != nil && ctx.Focus != n {
		ctx.ImeCommit() // another field takes over: the composition stays in this one
		f := ctx.Focus
		ctx.Focus = nil
		if f.Class.CanFinishEdit() {
			f.Class.FinishEdit(f, true)
		}
	}
	n.Edit = NewTextEdit(text, selectAll)
	n.Edit.Mask = n.Mask
	if ctx != nil {
		ctx.Focus = n
		ctx.Cursor = -1 // re-evaluate (text cursor)
	}
	invalidate(n)
}

// numberFinish is number_finish.
func numberFinish(n *Node, confirm bool) {
	if confirm && n.Edit != nil {
		numberFromText(n, n.Edit.Text)
	}
}

// numberCursorAt is number_cursor_at.
func numberCursorAt(n *Node, x, y int) int {
	// html_number_cursor/html_range_cursor port deferred: NFHTML uses this path too
	if n.Edit != nil {
		return CursorText
	}
	return CursorEW
}

// -- the drag math -----------------------------------------------------

func clampf64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// isDegrees is is_degrees.
func isDegrees(n *Node) bool { return strings.Contains(n.Suffix, "°") }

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

// snap is snap: Ctrl snaps, Shift makes it finer, the limits never snap.
func snap(n *Node, v float64, mods int) float64 {
	if mods&Ctrl == 0 || v == n.Vmin || v == n.Vmax {
		return v
	}
	small := mods&Shift != 0
	if n.Flags&NFInteger != 0 {
		t := int64(v)
		m := int64(10)
		if small {
			m = 100
		}
		return float64(m * (t / m))
	}
	rng := n.Vmax - n.Vmin
	if isSlider(n) {
		// numedit_but_SLI: Shift makes the snap finer by ten
		if small {
			if rng < 2.10 {
				return math.Round(v*100.0) * 0.01
			}
			if rng < 21.0 {
				return math.Round(v*10.0) * 0.1
			}
			return math.Round(v)
		}
		return snapFloat(v, rng, false)
	}
	// too coarse for unbounded floats, but allowed for degrees
	if rng >= 21.0 && !isDegrees(n) {
		rng = 20.0
	}
	return snapFloat(v, rng, small)
}

// numberDragValue is number_drag_value: the cursor-warp mapping; past a
// limit the start point moves, so dragging back responds at once.
func numberDragValue(n *Node, mx float64, mods int) float64 {
	vmin, vmax := n.Vmin, n.Vmax
	rng := vmax - vmin
	if n.Flags&NFInteger != 0 {
		fac := 1.0 / 16.0
		if rng > 256 {
			fac = 1.0
		} else if rng > 32 {
			fac = 0.5
		}
		t := float64(int64(n.DragStart + (mx-n.DragX0)*fac))
		t = snap(n, t, mods)
		if t < vmin {
			n.DragX0 -= (vmin - t) / fac
			t = vmin
		} else if t > vmax {
			n.DragX0 += (t - vmax) / fac
			t = vmax
		}
		return t
	}
	fac := 0.01
	if n.Step > 0 {
		fac = n.Step
	}
	if mods&Shift != 0 {
		fac *= 0.1
	}
	t := snap(n, n.DragStart+(mx-n.DragX0)*fac, mods)
	if t < vmin {
		n.DragX0 -= (vmin - t) / fac
		t = vmin
	} else if t > vmax {
		n.DragX0 -= (vmax - t) / fac
		t = vmax
	}
	return t
}

// sliderDragValue is slider_drag_value: the value follows the pointer
// over the slider's width (Shift: 1/20 the speed).
func sliderDragValue(n *Node, mx float64, mods int) float64 {
	w := float64(maxi(1, n.W))
	fac := 1.0
	if mods&Shift != 0 {
		fac = 0.05 // mouse_scale_warp
	}
	mxFl := n.DragX0*(1.0-fac) + mx*fac
	f := clampf64((mxFl-n.DragX0)/w+float64(n.DragF0), 0, 1)
	if ctx := n.Ctx(); ctx != nil { // USE_CONT_MOUSE_CORRECT
		x := int(float64(n.X) + f*w)
		ctx.UngrabX = clampi(x, n.X, n.X+n.W-1)
		ctx.UngrabY = n.Y + n.H/2
		ctx.HasUngrab = true
	}
	t := n.Vmin + f*(n.Vmax-n.Vmin)
	if n.Flags&NFInteger != 0 {
		t = math.Round(t)
	}
	return snap(n, t, mods)
}

// scrubValue is scrub_value: a Shift press or release restarts from here.
func scrubValue(n *Node, e *InputEvent) float64 {
	if e.Mods&Shift != n.DragMods&Shift {
		n.DragMods = e.Mods
		if isSlider(n) {
			span := n.Vmax - n.Vmin
			if span != 0 {
				n.DragF0 = float32((n.Value - n.Vmin) / span)
			} else {
				n.DragF0 = 0
			}
		} else {
			n.DragStart = n.Value
		}
		n.DragX0 = float64(e.X)
	}
	if isSlider(n) {
		return sliderDragValue(n, float64(e.X), e.Mods)
	}
	return numberDragValue(n, float64(e.X), e.Mods)
}

// dragOrigin is drag_origin: the motion within the drag threshold is ignored.
func dragOrigin(n *Node, e *InputEvent) {
	span := n.Vmax - n.Vmin
	th := maxi(3, int(0.15*float32(Unit()))) // the core's drag threshold
	n.DragX0 = float64((e.X - e.Dx) + clampi(e.Dx, -th, th))
	if span != 0 {
		n.DragF0 = float32((n.Value - n.Vmin) / span)
	} else {
		n.DragF0 = 0
	}
	n.DragStart = n.Value
	n.DragMods = e.Mods
}

// -- the class hooks ---------------------------------------------------

// numberPress is number_press.
func numberPress(n *Node, e *InputEvent) int {
	// html_number_press/html_range_press port deferred: NFHTML uses this path too
	if n.Edit != nil {
		nodeRD(n).TeClick(n.Edit, float32(e.Lx-Pad()), EvShift(e))
		invalidate(n)
		return 1
	}
	if EvCtrl(e) { // Blender: Ctrl+click types a value
		numberBeginText(n)
		n.DragMode = -1
		return 1
	}
	n.DragStart = n.Value
	n.DragOrig = n.Value
	n.DragMode = 0
	for i := range n.Linked {
		if i < len(n.LinkedStart) {
			n.LinkedStart[i] = n.Linked[i].Value
		}
	}
	return 1
}

// numberCancel is number_cancel.
func numberCancel(n *Node) {
	ctx := n.Ctx()
	// html_range_cancel port deferred: NFHTML uses this path too
	if n.DragMode >= 2 && ctx != nil {
		for i, m := range ctx.Multi {
			m.SetValue(ctx.MultiStart[i])
			m.Flags &^= NFSelected
			invalidate(m)
		}
		ctx.Multi = ctx.Multi[:0]
		ctx.MultiStart = ctx.MultiStart[:0]
	} else if n.DragMode >= 0 {
		n.SetValue(n.DragOrig)
		for i := range n.Linked {
			if i < len(n.LinkedStart) {
				n.Linked[i].SetValue(n.LinkedStart[i])
			}
		}
	}
	n.DragMode = -1 // ignore the rest of this drag
}

// multiDrag is multi_drag: collect number fields, then edit them all.
func multiDrag(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}
	// DRAG_MULTINUM_THRESHOLD_DRAG_X: UI_UNIT_Y / 4
	threshold := maxi(3, int(0.25*float32(Unit())))
	if n.DragMode == 2 { // collecting
		under := ctx.hitAll(n.X+n.W/2, e.Y)
		if under != nil && under != n && isNumber(under) && under.Enabled() &&
			under.Flags&NFSelected == 0 && len(ctx.Multi) < MaxMulti {
			under.Flags |= NFSelected
			ctx.MultiStart = append(ctx.MultiStart, under.Value)
			ctx.Multi = append(ctx.Multi, under)
			invalidate(under)
		}
		if abs(e.X-ctx.MultiX0) > threshold && len(ctx.Multi) > 1 {
			n.DragMode = 3 // now edit them all
			ctx.MultiX0 = e.X
		}
		return 1
	}
	// editing: each field moves by its own amount for the same motion
	for i, m := range ctx.Multi {
		m.DragStart = ctx.MultiStart[i]
		m.DragX0 = float64(ctx.MultiX0)
		span := m.Vmax - m.Vmin
		if span != 0 {
			m.DragF0 = float32((ctx.MultiStart[i] - m.Vmin) / span)
		} else {
			m.DragF0 = 0
		}
		m.DragMods = e.Mods
		if isSlider(m) {
			m.SetValue(sliderDragValue(m, float64(e.X), e.Mods))
		} else {
			m.SetValue(numberDragValue(m, float64(e.X), e.Mods))
		}
	}
	ctx.HasUngrab = false
	return 1
}

// numberDbl is number_dbl.
func numberDbl(n *Node, e *InputEvent) int {
	// html_number_dbl/html_range_press port deferred: NFHTML uses this path too
	if n.Edit != nil {
		TeSelectWord(n.Edit, nodeRD(n).TeIndexAt(n.Edit, float32(e.Lx-Pad())))
		invalidate(n)
		return 1
	}
	return numberPress(n, e)
}

// numberDrag is number_drag.
func numberDrag(n *Node, e *InputEvent) int {
	// html_number_drag/html_range_drag port deferred: NFHTML uses this path too
	if n.Edit != nil {
		nodeRD(n).TeDrag(n.Edit, float32(e.Lx-Pad()))
		invalidate(n)
		return 1
	}
	if n.DragMode < 0 {
		return 1 // cancelled
	}
	if n.DragMode == 0 { // the gesture decides: vertical = multi-drag
		len2 := float32(e.Dx)*float32(e.Dx) + float32(e.Dy)*float32(e.Dy)
		margin := 0.25 * float32(Unit())
		if len2 <= margin*margin {
			return 1
		}
		dragOrigin(n, e)
		ctx := n.Ctx()
		if ctx != nil && float32(e.Dy)*float32(e.Dy) > 0.75*0.75*len2 {
			n.DragMode = 2
			n.Flags |= NFSelected
			ctx.Multi = append(ctx.Multi[:0], n)
			ctx.MultiStart = append(ctx.MultiStart[:0], n.DragStart)
			ctx.MultiX0 = e.X
			invalidate(n)
			return 1
		}
		n.DragMode = 1
	}
	if n.DragMode >= 2 {
		return multiDrag(n, e)
	}
	n.SetValue(scrubValue(n, e))
	if EvAlt(e) { // Blender: Alt edits all linked fields by the same amount
		delta := n.Value - n.DragOrig
		for i := range n.Linked {
			if i < len(n.LinkedStart) {
				n.Linked[i].SetValue(n.LinkedStart[i] + delta)
			}
		}
	}
	return 1
}

// arrowW is arrow_w: handle_width.
func arrowW(n *Node) int { return mini(n.W/3, int(float32(n.H)*0.7)) }

// numberRelease is number_release.
func numberRelease(n *Node, e *InputEvent) int {
	// html_number_release/html_range_release port deferred: NFHTML uses this path too
	ctx := n.Ctx()
	if ctx != nil && n.DragMode >= 2 {
		for _, m := range ctx.Multi {
			m.Flags &^= NFSelected
			invalidate(m)
		}
		ctx.Multi = ctx.Multi[:0]
		ctx.MultiStart = ctx.MultiStart[:0]
	}
	mode := n.DragMode
	n.DragMode = 0
	if mode < 0 || n.Edit != nil {
		return 1
	}
	if e.Dragged && (mode >= 2 || n.Value != n.DragOrig) {
		return 1
	}
	if ctx != nil {
		ctx.HasUngrab = false // a click: the pointer goes back where it was
	}
	if !e.Dragged && !e.Inside {
		return 1
	}
	if n.Class == numberClass {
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

// numberKey is number_key.
func numberKey(n *Node, e *InputEvent) int {
	// html_number_key/html_range_key port deferred: NFHTML uses this path too
	if n.Edit != nil {
		return editKey(n, e)
	}
	if ValueKey(n, e) {
		return 1
	}
	return 0
}

// numberWheel is number_wheel.
func numberWheel(n *Node, e *InputEvent) int {
	// html_number_spin port deferred: NFHTML uses the value wheel too
	return ValueWheel(n, e)
}

// numberMove is number_move.
func numberMove(n *Node, e *InputEvent) int {
	// html_number_move port deferred: NFHTML uses this path too
	if n.Class != numberClass {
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
		invalidate(n)
		return 1
	}
	return 0
}

// numberLeave is number_leave.
func numberLeave(n *Node) int {
	n.Hot = -1
	return 1
}

func (rd *Renderer) numberMeasure(n *Node) (int, int) {
	tw := rd.TextWidth(numberText(n), false)
	if n.Label != "" {
		tw += rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}
	return maxi(int(tw)+2*Unit(), 5*Unit()), Unit()
}

func (rd *Renderer) numberTexts(n *Node, r Rect, color [4]uint8) {
	val := numberText(n)
	tr := r // narrowed by the widget (arrow zones), plus the text margin
	if n.Label != "" {
		vw := rd.TextWidth(val, false)
		lr := tr
		lr.Xmax = int(float64(tr.Xmax) - float64(vw) - float64(Pad()))
		rd.TextIn(lr, n.Label, color, AlignLeft, false)
		rd.TextIn(tr, val, color, AlignRight, false)
	} else {
		rd.TextIn(tr, val, color, AlignCenter, false)
	}
}

func (rd *Renderer) drawEditing(n *Node) {
	r := n.nodeRect()
	var w WCol
	WidgetState(&w, &rd.Theme.Textfield, STSelect|STTextInput)
	rd.WidgetTextbut(&w, r, STSelect, n.Corners)
	rd.TeDraw(n.Edit, &r, w.Text)
}

func (rd *Renderer) numberDraw(n *Node) {
	if n.Edit != nil {
		rd.drawEditing(n)
		return
	}
	r := n.nodeRect()
	st := stateOf(n)
	if st&STHover != 0 {
		if n.Hot == 1 {
			st |= STHoverLeft
		} else if n.Hot == 2 {
			st |= STHoverRight
		}
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Num, st)
	rd.WidgetNumbut(&w, &r, st, n.Corners)
	rd.numberTexts(n, r, w.Text)
}

func (rd *Renderer) sliderDraw(n *Node) {
	if n.Edit != nil {
		rd.drawEditing(n)
		return
	}
	r := n.nodeRect()
	st := stateOf(n)
	var w WCol
	WidgetState(&w, &rd.Theme.Numslider, st)
	span := n.Vmax - n.Vmin
	if span == 0 {
		span = 1
	}
	rd.WidgetNumslider(&w, &r, st, n.Corners, float32((n.Value-n.Vmin)/span))
	rd.numberTexts(n, r, w.Text)
}

// getStrDisplay is BK_get_str's "display" key for the number classes.
func getStrDisplay(n *Node, key string) (string, bool) {
	if key == "display" {
		return BKNumberDisplay(n), true
	}
	return "", false
}

// -- the shared value shortcuts (bk_value_key/bk_edit_key) -------------

// editKey is bk_edit_key.
func editKey(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	res := TeKey(n.Edit, ctx, e.Text, e.Keysym, e.Mods)
	if (res == TEConfirm || res == TECancel) && ctx != nil {
		ctx.endEdit(res == TEConfirm)
	} else if (res == TENext || res == TEPrev) && ctx != nil {
		ctx.endEdit(true)
		dir := 1
		if res == TEPrev {
			dir = -1
		}
		editNext(n, dir) // bk_edit_next
	}
	invalidate(n)
	return 1
}

// -- the classes -------------------------------------------------------

// numberBehaviour is the shared number value hooks.
type numberBehaviour struct{}

func (numberBehaviour) ClassName() string                        { return "number" }
func (numberBehaviour) Measure(rd *Renderer, n *Node) (int, int) { return rd.numberMeasure(n) }
func (numberBehaviour) Press(n *Node, e *InputEvent) int         { return numberPress(n, e) }
func (numberBehaviour) Dbl(n *Node, e *InputEvent) int           { return numberDbl(n, e) }
func (numberBehaviour) Drag(n *Node, e *InputEvent) int          { return numberDrag(n, e) }
func (numberBehaviour) Release(n *Node, e *InputEvent) int       { return numberRelease(n, e) }
func (numberBehaviour) Key(n *Node, e *InputEvent) int           { return numberKey(n, e) }
func (numberBehaviour) Move(n *Node, e *InputEvent) int          { return numberMove(n, e) }
func (numberBehaviour) Leave(n *Node) int                        { return numberLeave(n) }
func (numberBehaviour) CursorAt(n *Node, x, y int) int           { return numberCursorAt(n, x, y) }
func (numberBehaviour) Wheel(n *Node, e *InputEvent) int         { return numberWheel(n, e) }
func (numberBehaviour) Cancel(n *Node)                           { numberCancel(n) }
func (numberBehaviour) FinishEdit(n *Node, confirm bool)         { numberFinish(n, confirm) }
func (numberBehaviour) ToText(n *Node) (string, bool)            { return numberToText(n) }
func (numberBehaviour) FromText(n *Node, s string) bool          { return numberFromText(n, s) }
func (numberBehaviour) Step(n *Node, dir int)                    { numberStep(n, dir) }
func (numberBehaviour) Reset(n *Node)                            { numberReset(n) }
func (numberBehaviour) Negate(n *Node)                           { numberNegate(n) }
func (numberBehaviour) Activate(n *Node)                         { numberBeginText(n) }
func (numberBehaviour) GetStr(n *Node, key string) (string, bool) {
	return getStrDisplay(n, key)
}

// sliderBehaviour is the slider class.
type sliderBehaviour struct{ numberBehaviour }

func (sliderBehaviour) ClassName() string { return "slider" }

var (
	numberClass = NewClass(numberBehaviour{}, ClassMeta{
		A11yRole: RoleSpinButton, Flags: ClsInteractive | ClsValue | ClsDrags,
		Cursor: CursorEW, DragCursor: CursorNone,
	})
	sliderClass = NewClass(sliderBehaviour{}, ClassMeta{
		A11yRole: RoleSlider, Flags: ClsInteractive | ClsValue | ClsDrags,
		Cursor: CursorEW, DragCursor: CursorNone,
	})
)

func numberInit(n *Node) {
	n.Vmin = -1e30
	n.Vmax = 1e30
}

func sliderInit(n *Node) {
	n.Vmin = 0
	n.Vmax = 1
	n.Flags |= NFHasMin | NFHasMax
}

func (numberBehaviour) Init(n *Node)               { numberInit(n) }
func (numberBehaviour) Draw(rd *Renderer, n *Node) { rd.numberDraw(n) }
func (sliderBehaviour) Init(n *Node)               { sliderInit(n) }
func (sliderBehaviour) Draw(rd *Renderer, n *Node) { rd.sliderDraw(n) }

func init() {
	RegisterClass(numberClass)
	RegisterClass(sliderClass)
}

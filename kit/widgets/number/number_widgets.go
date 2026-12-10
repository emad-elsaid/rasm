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
func BKNumberDisplay(n *kit.Node) string {
	if !isNumber(n) {
		return ""
	}
	return numberText(n)
}

// isNumber is is_number.
func isNumber(n *kit.Node) bool {
	return n.Class.Has(kit.CapNumberInput) || n.Class.Has(kit.CapSliderInput)
}

func isSlider(n *kit.Node) bool { return n.Class.Has(kit.CapSliderInput) }

// -- value hooks -------------------------------------------------------

// numberToText is number_to_text.
func numberToText(n *kit.Node) (string, bool) {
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

// numberReset is number_reset.
func numberReset(n *kit.Node) { n.SetValue(n.Defval) }

// numberNegate is number_negate.
func numberNegate(n *kit.Node) { n.SetValue(-n.Value) }

// numberBeginText is number_begin_text.
func numberBeginText(n *kit.Node) {
	kit.BeginEdit(n, kit.FormatNumber(n, n.Value), true)
}

// numberFinish is number_finish.
func numberFinish(n *kit.Node, confirm bool) {
	if confirm && n.Edit != nil {
		numberFromText(n, n.Edit.Text)
	}
}

// numberCursorAt is number_cursor_at.
func numberCursorAt(n *kit.Node, x, y int) int {
	// html_number_cursor/html_range_cursor port deferred: NFHTML uses this path too
	if n.Edit != nil {
		return kit.CursorText
	}
	return kit.CursorEW
}

// -- the drag math -----------------------------------------------------

// numberDragValue is number_drag_value: the cursor-warp mapping; past a
// limit the start point moves, so dragging back responds at once.
func numberDragValue(n *kit.Node, mx float64, mods int) float64 {
	vmin, vmax := n.Vmin, n.Vmax
	rng := vmax - vmin
	if n.Flags&kit.NFInteger != 0 {
		fac := 1.0 / 16.0
		if rng > 256 {
			fac = 1.0
		} else if rng > 32 {
			fac = 0.5
		}
		t := float64(int64(n.DragStart + (mx-n.DragX0)*fac))
		t = kit.Snap(n, t, mods)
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
	if mods&kit.Shift != 0 {
		fac *= 0.1
	}
	t := kit.Snap(n, n.DragStart+(mx-n.DragX0)*fac, mods)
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
func sliderDragValue(n *kit.Node, mx float64, mods int) float64 {
	w := float64(max(1, n.W))
	fac := 1.0
	if mods&kit.Shift != 0 {
		fac = 0.05 // mouse_scale_warp
	}
	mxFl := n.DragX0*(1.0-fac) + mx*fac
	f := kit.ClampD((mxFl-n.DragX0)/w+float64(n.DragF0), 0, 1)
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
	return kit.Snap(n, t, mods)
}

// scrubValue is scrub_value: a Shift press or release restarts from here.
func scrubValue(n *kit.Node, e *kit.InputEvent) float64 {
	if e.Mods&kit.Shift != n.DragMods&kit.Shift {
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
func dragOrigin(n *kit.Node, e *kit.InputEvent) {
	span := n.Vmax - n.Vmin
	th := max(3, int(0.15*float32(kit.Unit()))) // the core's drag threshold
	n.DragX0 = float64((e.X - e.Dx) + kit.ClampI(e.Dx, -th, th))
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
func numberPress(n *kit.Node, e *kit.InputEvent) int {
	// html_number_press/html_range_press port deferred: NFHTML uses this path too
	if n.Edit != nil {
		kit.RendererOf(n).TeClick(n.Edit, float32(e.Lx-kit.Pad()), kit.EvShift(e))
		kit.Invalidate(n)
		return 1
	}
	if kit.EvCtrl(e) { // Blender: Ctrl+click types a value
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
func numberCancel(n *kit.Node) {
	ctx := n.Ctx()
	// html_range_cancel port deferred: NFHTML uses this path too
	if n.DragMode >= 2 && ctx != nil {
		for i, m := range ctx.Multi {
			m.SetValue(ctx.MultiStart[i])
			m.Flags &^= kit.NFSelected
			kit.Invalidate(m)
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
func multiDrag(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}
	// DRAG_MULTINUM_THRESHOLD_DRAG_X: UI_UNIT_Y / 4
	threshold := max(3, int(0.25*float32(kit.Unit())))
	if n.DragMode == 2 { // collecting
		under := ctx.HitAt(n.X+n.W/2, e.Y)
		if under != nil && under != n && isNumber(under) && under.Enabled() &&
			under.Flags&kit.NFSelected == 0 && len(ctx.Multi) < kit.MaxMulti {
			under.Flags |= kit.NFSelected
			ctx.MultiStart = append(ctx.MultiStart, under.Value)
			ctx.Multi = append(ctx.Multi, under)
			kit.Invalidate(under)
		}
		if kit.AbsInt(e.X-ctx.MultiX0) > threshold && len(ctx.Multi) > 1 {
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
func numberDbl(n *kit.Node, e *kit.InputEvent) int {
	// html_number_dbl/html_range_press port deferred: NFHTML uses this path too
	if n.Edit != nil {
		kit.TeSelectWord(n.Edit, kit.RendererOf(n).TeIndexAt(n.Edit, float32(e.Lx-kit.Pad())))
		kit.Invalidate(n)
		return 1
	}
	return numberPress(n, e)
}

// numberDrag is number_drag.
func numberDrag(n *kit.Node, e *kit.InputEvent) int {
	// html_number_drag/html_range_drag port deferred: NFHTML uses this path too
	if n.Edit != nil {
		kit.RendererOf(n).TeDrag(n.Edit, float32(e.Lx-kit.Pad()))
		kit.Invalidate(n)
		return 1
	}
	if n.DragMode < 0 {
		return 1 // cancelled
	}
	if n.DragMode == 0 { // the gesture decides: vertical = multi-drag
		len2 := float32(e.Dx)*float32(e.Dx) + float32(e.Dy)*float32(e.Dy)
		margin := 0.25 * float32(kit.Unit())
		if len2 <= margin*margin {
			return 1
		}
		dragOrigin(n, e)
		ctx := n.Ctx()
		if ctx != nil && float32(e.Dy)*float32(e.Dy) > 0.75*0.75*len2 {
			n.DragMode = 2
			n.Flags |= kit.NFSelected
			ctx.Multi = append(ctx.Multi[:0], n)
			ctx.MultiStart = append(ctx.MultiStart[:0], n.DragStart)
			ctx.MultiX0 = e.X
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
func arrowW(n *kit.Node) int { return min(n.W/3, int(float32(n.H)*0.7)) }

// numberRelease is number_release.
func numberRelease(n *kit.Node, e *kit.InputEvent) int {
	// html_number_release/html_range_release port deferred: NFHTML uses this path too
	ctx := n.Ctx()
	if ctx != nil && n.DragMode >= 2 {
		for _, m := range ctx.Multi {
			m.Flags &^= kit.NFSelected
			kit.Invalidate(m)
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
	if n.Class.Has(kit.CapNumberInput) {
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
func numberKey(n *kit.Node, e *kit.InputEvent) int {
	// html_number_key/html_range_key port deferred: NFHTML uses this path too
	if n.Edit != nil {
		return kit.EditKey(n, e)
	}
	if kit.ValueKey(n, e) {
		return 1
	}
	return 0
}

// numberWheel is number_wheel.
func numberWheel(n *kit.Node, e *kit.InputEvent) int {
	// html_number_spin port deferred: NFHTML uses the value wheel too
	return kit.ValueWheel(n, e)
}

// numberMove is number_move.
func numberMove(n *kit.Node, e *kit.InputEvent) int {
	// html_number_move port deferred: NFHTML uses this path too
	if !n.Class.Has(kit.CapNumberInput) {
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

// numberLeave is number_leave.
func numberLeave(n *kit.Node) int {
	n.Hot = -1
	return 1
}

func numberMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	tw := rd.TextWidth(numberText(n), false)
	if n.Label != "" {
		tw += rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}
	return max(int(tw)+2*kit.Unit(), 5*kit.Unit()), kit.Unit()
}

func numberTexts(rd *kit.Renderer, n *kit.Node, r kit.Rect, color [4]uint8) {
	val := numberText(n)
	tr := r // narrowed by the widget (arrow zones), plus the text margin
	if n.Label != "" {
		vw := rd.TextWidth(val, false)
		lr := tr
		lr.Xmax = int(float64(tr.Xmax) - float64(vw) - float64(kit.Pad()))
		rd.TextIn(lr, n.Label, color, kit.AlignLeft, false)
		rd.TextIn(tr, val, color, kit.AlignRight, false)
	} else {
		rd.TextIn(tr, val, color, kit.AlignCenter, false)
	}
}

func drawEditing(rd *kit.Renderer, n *kit.Node) {
	r := kit.NodeRect(n)
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Textfield, kit.STSelect|kit.STTextInput)
	rd.WidgetTextbut(&w, r, kit.STSelect, n.Corners)
	rd.TeDraw(n.Edit, &r, w.Text)
}

func numberDraw(rd *kit.Renderer, n *kit.Node) {
	if n.Edit != nil {
		drawEditing(rd, n)
		return
	}
	r := kit.NodeRect(n)
	st := kit.StateOf(n)
	if st&kit.STHover != 0 {
		if n.Hot == 1 {
			st |= kit.STHoverLeft
		} else if n.Hot == 2 {
			st |= kit.STHoverRight
		}
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Num, st)
	rd.WidgetNumbut(&w, &r, st, n.Corners)
	numberTexts(rd, n, r, w.Text)
}

func sliderDraw(rd *kit.Renderer, n *kit.Node) {
	if n.Edit != nil {
		drawEditing(rd, n)
		return
	}
	r := kit.NodeRect(n)
	st := kit.StateOf(n)
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Numslider, st)
	span := n.Vmax - n.Vmin
	if span == 0 {
		span = 1
	}
	rd.WidgetNumslider(&w, &r, st, n.Corners, float32((n.Value-n.Vmin)/span))
	numberTexts(rd, n, r, w.Text)
}

// getStrDisplay is BK_get_str's "display" key for the number classes.
func getStrDisplay(n *kit.Node, key string) (string, bool) {
	if key == "display" {
		return BKNumberDisplay(n), true
	}
	return "", false
}

// -- the shared value shortcuts (bk_value_key/bk_edit_key) -------------

// -- the classes -------------------------------------------------------

// numberBehaviour is the shared number value hooks.
type numberBehaviour struct{}

func (numberBehaviour) ClassName() string                                { return "number" }
func (numberBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return numberMeasure(rd, n) }
func (numberBehaviour) Press(n *kit.Node, e *kit.InputEvent) int         { return numberPress(n, e) }
func (numberBehaviour) Dbl(n *kit.Node, e *kit.InputEvent) int           { return numberDbl(n, e) }
func (numberBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int          { return numberDrag(n, e) }
func (numberBehaviour) Release(n *kit.Node, e *kit.InputEvent) int       { return numberRelease(n, e) }
func (numberBehaviour) Key(n *kit.Node, e *kit.InputEvent) int           { return numberKey(n, e) }
func (numberBehaviour) Move(n *kit.Node, e *kit.InputEvent) int          { return numberMove(n, e) }
func (numberBehaviour) Leave(n *kit.Node) int                            { return numberLeave(n) }
func (numberBehaviour) CursorAt(n *kit.Node, x, y int) int               { return numberCursorAt(n, x, y) }
func (numberBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int         { return numberWheel(n, e) }
func (numberBehaviour) Cancel(n *kit.Node)                               { numberCancel(n) }
func (numberBehaviour) FinishEdit(n *kit.Node, confirm bool)             { numberFinish(n, confirm) }
func (numberBehaviour) ToText(n *kit.Node) (string, bool)                { return numberToText(n) }
func (numberBehaviour) FromText(n *kit.Node, s string) bool              { return numberFromText(n, s) }
func (numberBehaviour) Step(n *kit.Node, dir int)                        { numberStep(n, dir) }
func (numberBehaviour) Reset(n *kit.Node)                                { numberReset(n) }
func (numberBehaviour) Negate(n *kit.Node)                               { numberNegate(n) }
func (numberBehaviour) Activate(n *kit.Node)                             { numberBeginText(n) }
func (numberBehaviour) GetStr(n *kit.Node, key string) (string, bool) {
	return getStrDisplay(n, key)
}

// sliderBehaviour is the slider class.
type sliderBehaviour struct{ numberBehaviour }

func (sliderBehaviour) ClassName() string { return "slider" }

var (
	numberClass = kit.NewClass(numberBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleSpinButton, Flags: kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps: kit.CapNumberInput, Cursor: kit.CursorEW, DragCursor: kit.CursorNone,
	})
	sliderClass = kit.NewClass(sliderBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleSlider, Flags: kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps: kit.CapSliderInput, Cursor: kit.CursorEW, DragCursor: kit.CursorNone,
	})
)

func numberInit(n *kit.Node) {
	n.Vmin = -1e30
	n.Vmax = 1e30
}

func sliderInit(n *kit.Node) {
	n.Vmin = 0
	n.Vmax = 1
	n.Flags |= kit.NFHasMin | kit.NFHasMax
}

func (numberBehaviour) Init(n *kit.Node)                   { numberInit(n) }
func (numberBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { numberDraw(rd, n) }
func (sliderBehaviour) Init(n *kit.Node)                   { sliderInit(n) }
func (sliderBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { sliderDraw(rd, n) }

func init() {
	kit.RegisterClass(numberClass)
	kit.RegisterClass(sliderClass)
}

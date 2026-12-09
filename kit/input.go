// The input rules: press, release, motion, key, wheel, the context
// menu walk, key bindings, tooltips' timing and the modal tool.
// Faithful port of the input entry points of upstream
// kit/intern/kit_core.c (in_BK_press/release/motion/key/wheel/
// context_menu, end_press, bk_cancel_press, make_event, hit_all,
// set_hover, update_cursor, BK_bind, BK_timer, bk_begin/end_modal).
// Custom-node events, touch, gestures and the IME are wired here.
// Menu opening is BK_open_menu plus the dropdown's current item
// (kit/menus.go), behind the openMenu hook.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strings"
	"time"
)

const (
	doubleClickS   = 0.35
	doubleClickPx  = 4
	tooltipDelayMs = 500 // UI_TOOLTIP_DELAY 0.5
	timerCustom    = -1  // BK_TIMER_CUSTOM: custom nodes' frames
)

// InputEvent is BKEvent: one input occurrence at a node.
type InputEvent struct {
	X, Y           int // window
	Lx, Ly         int // relative to the node
	Dx, Dy         int // since press
	Mods           int
	Delta          int
	Inside         bool
	Dragged        bool
	Text           string
	Keysym         string
	WheelX, WheelY float32 // precise scroll deltas
	Phase          int     // how a scroll came
}

// EvShift/EvCtrl/EvAlt are the EV_* macros.
func EvShift(e *InputEvent) bool { return e.Mods&Shift != 0 }
func EvCtrl(e *InputEvent) bool  { return e.Mods&Ctrl != 0 }
func EvAlt(e *InputEvent) bool   { return e.Mods&Alt != 0 }

// keysymIs is bk_keysym_is: ASCII case-insensitive; both empty match.
func keysymIs(keysym, name string) bool {
	if len(keysym) != len(name) {
		return false
	}
	for i := 0; i < len(keysym); i++ {
		a, b := keysym[i], name[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

// KeyBinding is BKKeyBinding.
type KeyBinding struct {
	Mods   int
	Keysym string
	Ref    any
}

// Bind is BK_bind: "ctrl+s" -> BK_EV_CALL on Ref.
func (ctx *Context) Bind(combo string, ref any) {
	if len(ctx.Keys) >= maxKeys {
		return
	}
	mods, keysym := comboParse(combo)
	ctx.Keys = append(ctx.Keys, KeyBinding{Mods: mods, Keysym: keysym, Ref: ref})
}

const maxKeys = 64 // BK_MAX_KEYS

// comboParse is bk_combo_parse: "ctrl+shift+x" -> mods and keysym;
// "ctrl++" binds the + key.
func comboParse(combo string) (mods int, keysym string) {
	s := combo
	for {
		plus := strings.IndexByte(s, '+')
		if plus < 0 || plus+1 >= len(s) { // "ctrl++": the key is '+'
			break
		}
		switch s[:plus] {
		case "ctrl":
			mods |= Ctrl
		case "shift":
			mods |= Shift
		case "alt":
			mods |= Alt
		}
		s = s[plus+1:]
	}
	return mods, s
}

func keyModsMatch(mods int, k *KeyBinding) bool {
	return mods&(Shift|Ctrl|Alt) == k.Mods
}

// inputEntry is the INPUT_ENTRY macro: mark the undo scope, run,
// then tell the host what changed.
func (ctx *Context) inputEntry(call func() int) int {
	ctx.InInput++
	r := call()
	ctx.InInput--
	ctx.viewsCheck()
	return r
}

// SetPointer is BK_set_pointer.
func (ctx *Context) SetPointer(x, y int) {
	ctx.PointerX, ctx.PointerY = x, y
}

// hitAll is hit_all: popups first (topmost), then the header, then
// the root below the header.
func (ctx *Context) hitAll(x, y int) *Node {
	for i := len(ctx.Popups) - 1; i >= 0; i-- {
		p := ctx.Popups[i]
		if p.contains(x, y) {
			return Hit(p, x, y)
		}
	}
	if ctx.Header != nil && ctx.Header.contains(x, y) {
		return Hit(ctx.Header, x, y)
	}
	if y < ctx.HeaderH {
		return nil
	}
	if ctx.Root != nil {
		return Hit(ctx.Root, x, y)
	}
	return nil
}

// deepest is deepest: the deepest visible node, interactive or not.
func deepest(n *Node, x, y int) *Node {
	if !n.Visible() || !n.contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		if f := deepest(n.Kids[i], x, y); f != nil {
			return f
		}
	}
	return n
}

// makeEvent is make_event.
func (ctx *Context) makeEvent(target *Node, x, y, mods int) InputEvent {
	e := InputEvent{X: x, Y: y, Mods: mods, Text: "", Keysym: ""}
	if target != nil {
		e.Lx = x - target.X
		e.Ly = y - target.Y
		e.Inside = target.contains(x, y)
	}
	e.Dx = x - ctx.PressX
	e.Dy = y - ctx.PressY
	e.Dragged = ctx.Dragging
	if ctx.ScrollPhase != 0 {
		e.Phase = ctx.ScrollPhase
	} else {
		e.Phase = ScrollWheel
	}
	return e
}

// setHover is set_hover: leave/enter events and redraws.
func (ctx *Context) setHover(n *Node) {
	if n == ctx.Hover {
		return
	}
	old := ctx.Hover
	ctx.Hover = n
	if old != nil {
		if old.Class.CanLeave() {
			old.Class.Leave(old)
		}
		invalidate(old)
		rawEvent(old, EvLeave, 0, nil, 1)
	}
	if n != nil {
		invalidate(n)
		rawEvent(n, EvEnter, 0, nil, 1)
	}
}

// updateCursor is update_cursor.
func (ctx *Context) updateCursor() {
	var name int
	if ctx.Modal != nil {
		if ctx.Modal.Class.Cursor != 0 {
			name = ctx.Modal.Class.Cursor
		} else {
			name = CursorCrosshair
		}
	} else if ctx.Grab != nil && ctx.Dragging && ctx.Grab.Class.DragCursor != 0 && ctx.Grab.Flags&NFHTML == 0 {
		name = ctx.Grab.Class.DragCursor
	} else {
		n := ctx.Grab
		if n == nil {
			n = ctx.Hover
		}
		name = CursorDefault
		if n != nil && n.CursorOverride != 0 {
			name = n.CursorOverride - 1
		} else if n != nil && n.Enabled() {
			if n.Class.CanCursorAt() {
				name = n.Class.CursorAt(n, ctx.PointerX, ctx.PointerY)
			} else {
				name = n.Class.Cursor
			}
		}
	}
	if name != ctx.Cursor {
		ctx.Cursor = name
		ctx.Host.SetCursor(name)
	}
}

// UpdateCursor is bk_update_cursor, for hosts after a rebuild.
func (ctx *Context) UpdateCursor() { ctx.updateCursor() }

// continuous is continuous(): a drag with the hidden pointer that
// wraps at the window edge. Not a finger's.
func (ctx *Context) continuous(mods int) bool {
	return mods&FromTouch == 0 && ctx.Grab != nil && ctx.Dragging &&
		ctx.Grab.Flags&NFHTML == 0 && ctx.Grab.Class.DragCursor == CursorNone
}

// wrapPointer is wrap_pointer: the pointer wraps to press +/- the
// drag offset, within a 12 px edge band.
func (ctx *Context) wrapPointer(x, y int) {
	const e = 12
	w, h := ctx.WinW, ctx.WinH
	if w <= 2*e || h <= 2*e {
		return
	}
	if x > e && x < w-e && y > e && y < h-e {
		return
	}
	px, py := ctx.PressX-ctx.OffX, ctx.PressY-ctx.OffY
	px = clamp(px, e+1, w-e-1)
	py = clamp(py, e+1, h-e-1)
	ctx.OffX += x - px
	ctx.OffY += y - py
	ctx.SkipX, ctx.SkipY, ctx.HasSkip = px, py, true
	ctx.Host.Warp(px, py)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// hideTooltip is hide_tooltip: the pending one is dropped, a shown
// one's area redraws.
func (ctx *Context) hideTooltip() int {
	ctx.TipSerial++
	if ctx.TipShown != 0 {
		ctx.TipShown = 0
		ctx.tooltipDamage()
		return 1
	}
	return 0
}

// armTooltip is arm_tooltip.
func (ctx *Context) armTooltip(target *Node, x, y int) {
	ctx.TipSerial++
	if target == nil || target.Desc == "" || !ctx.Host.CanSchedule() {
		return
	}
	ctx.TipNode = target
	ctx.TipX, ctx.TipY = x, y
	serial := ctx.TipSerial
	ctx.Host.After(tooltipDelayMs, func() { ctx.tipTimer(serial) })
}

// TooltipTimeout shows a due tooltip now: the headless equivalent of the
// host's delayed timer firing.
func (ctx *Context) TooltipTimeout() { ctx.tipTimer(ctx.TipSerial) }

// tipTimer is the tooltip's delayed show.
func (ctx *Context) tipTimer(serial int) {
	if serial == ctx.TipSerial && ctx.TipNode != nil && ctx.Hover == ctx.TipNode &&
		ctx.Grab == nil && ctx.TipShown == 0 {
		ctx.tooltipShow()
	}
}

// rawEvent is raw_event: forward to an "events" node, the ref a
// formatted string (Tk's bind details).
func rawEvent(n *Node, kind, mods int, e *InputEvent, button int) {
	if n.Flags&NFEvents == 0 {
		return
	}
	if kind == EvKey && e != nil {
		emit(n, kind, e.Text+"\t"+e.Keysym, float64(mods), 0)
		return
	}
	if kind == EvWheel && e != nil {
		// mods, button, phase, then the position relative to the node
		emit(n, kind, itoa(mods)+" "+itoa(button)+" "+itoa(e.Phase)+" "+itoa(e.Lx)+" "+itoa(e.Ly),
			float64(e.Delta), float64(e.WheelY))
		return
	}
	a, b := 0, 0
	if e != nil {
		a, b = e.X-n.X, e.Y-n.Y
	}
	emit(n, kind, itoa(mods)+" "+itoa(button), float64(a), float64(b))
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// nodeEvent is bk_event: the public form.
func nodeEvent(n *Node, kind, mods int, e *InputEvent) {
	rawEvent(n, kind, mods, e, 1)
}

// BeginModal is bk_begin_modal.
func (ctx *Context) BeginModal(tool *Node) {
	if tool.Parent == nil {
		tool.Parent = ctx.Root
	}
	ctx.Modal = tool
	ctx.updateCursor()
	ctx.request()
}

// EndModal is bk_end_modal.
func (ctx *Context) EndModal() {
	m := ctx.Modal
	ctx.Modal = nil
	if m != nil {
		m.Parent = nil
		m.Free()
	}
	ctx.updateCursor()
	ctx.request()
}

// -- the entry points ------------------------------------------------

// Press is BK_press.
func (ctx *Context) Press(x, y, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inPress(x, y, mods) })
}

// Release is BK_release.
func (ctx *Context) Release(x, y, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inRelease(x, y, mods) })
}

// Motion is BK_motion.
func (ctx *Context) Motion(x, y, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inMotion(x, y, mods) })
}

// Cancel is BK_cancel: the host lost the pointer mid-press. Every touch
// contact down is cancelled too.
func (ctx *Context) Cancel(mods int) int {
	touched := ctx.touch.State != TouchIdle
	ctx.touchCancelAll()
	r := ctx.cancelPointer(mods)
	if touched {
		return 1
	}
	return r
}

// cancelPointer is bk_cancel_pointer: the press ends with nothing applied.
func (ctx *Context) cancelPointer(mods int) int {
	return ctx.inputEntry(func() int {
		pressed := ctx.Modal != nil || ctx.Grab != nil
		ctx.cancelPress(mods)
		if pressed {
			return 1
		}
		return 0
	})
}

// Wheel is BK_wheel.
func (ctx *Context) Wheel(x, y, delta, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, delta, 0, mods, false) })
}

// wheelAxis is wheel_axis: a precise scroll on one axis.
func (ctx *Context) wheelAxis(x, y, delta int, px float32, mods int, horizontal bool) int {
	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, delta, px, mods, horizontal) })
}

// Scroll is BK_scroll: precise notches; other widgets get wheel steps.
func (ctx *Context) Scroll(x, y int, dx, dy float32, mods int) int {
	if t := ctx.pointerTarget(x, y); customOf(t) != nil && t.Enabled() {
		if dx == 0 && dy == 0 {
			return 0
		}
		ctx.hideTooltip()
		e := ctx.makeEvent(t, x, y, mods)
		e.WheelX = dx
		e.WheelY = dy
		if dy > 0 {
			e.Delta = 1
		} else if dy < 0 {
			e.Delta = -1
		}
		ctx.InInput++
		if t.Class.CanWheel() {
			t.Class.Wheel(t, &e)
		}
		ctx.InInput--
		return 1
	}
	r := 0
	if dy != 0 {
		r |= ctx.Wheel(x, y, signf(dy), mods)
	}
	if dx != 0 { // X11's buttons 6 / 7: Shift + wheel, left = up
		r |= ctx.wheelAxis(x, y, -signf(dx), 0, mods|Shift, true)
	}
	return r
}

// ScrollPx is BK_scroll_px: the distance the content moves.
func (ctx *Context) ScrollPx(x, y int, dx, dy float32, mods int) int {
	if dx == 0 && dy == 0 && ctx.ScrollPhase == ScrollEnd {
		t := ctx.wheelTarget(x, y)
		if t == nil {
			return 0
		}
		e := ctx.makeEvent(t, x, y, mods) // the finger lifted: nothing to scroll
		rawEvent(t, EvWheel, mods, &e, 1)
		return 1
	}
	if t := ctx.pointerTarget(x, y); customOf(t) != nil && t.Enabled() {
		notch := 2 * float32(Unit())
		return ctx.Scroll(x, y, dx/notch, dy/notch, mods) // custom nodes take notches
	}
	r := 0
	if dy != 0 {
		r |= ctx.wheelAxis(x, y, signf(dy), dy, mods, false)
	}
	if dx != 0 { // Shift + wheel, left = up, as BK_scroll
		r |= ctx.wheelAxis(x, y, -signf(dx), -dx, mods|Shift, true)
	}
	return r
}

func signf(v float32) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

// Button is BK_button: raw keys and the editors' middle and right
// buttons.
func (ctx *Context) Button(x, y, button int, release bool, mods int) int {
	if button == 2 || button == 3 {
		bit := Button2
		if button == 3 {
			bit = Button3
		}
		if ctx.customExtraButton(x, y, button, release, mods|bit) {
			return 1
		}
		if !release && button == 2 && ctx.Grab == nil && ctx.buttonsTarget(x, y) != nil {
			ctx.InInput++
			ctx.NextButton = button
			ctx.inPress(x, y, mods|bit)
			ctx.PressButton = button
			ctx.InInput--
			ctx.viewsCheck()
			return 1
		}
		if release && ctx.Grab != nil && ctx.PressButton == button {
			ctx.InInput++
			ctx.NextButton = button
			ctx.inRelease(x, y, mods|bit)
			ctx.PressButton = 0
			ctx.InInput--
			ctx.viewsCheck()
			return 1
		}
	}
	under := ctx.hitAll(x, y)
	if under == nil || under.Flags&NFEvents == 0 {
		return 0
	}
	e := ctx.makeEvent(under, x, y, mods)
	kind := EvPress
	if release {
		kind = EvRelease
	}
	rawEvent(under, kind, mods, &e, button)
	return 1
}

// FocusNode is BK_focus_node: give a text area the focus, or activate
// a text field.
func (ctx *Context) FocusNode(n *Node) {
	if n == nil {
		if ctx.Focus != nil {
			ctx.endEdit(true)
		}
		return
	}
	if n == ctx.Focus || !n.Enabled() {
		return
	}
	switch n.Class {
	case textareaClass:
		if ctx.Focus != nil {
			ctx.endEdit(true)
		}
		ctx.Focus = n
		invalidate(n)
	case textClass, searchClass, numberClass:
		if n.Class.CanActivate() {
			n.Class.Activate(n)
		}
	}
}

// KeyTaken is BK_key_taken: the binding acted on the key.
func (ctx *Context) KeyTaken() { ctx.keyTaken = true }

// ComboMatches is bk_combo_matches.
func ComboMatches(combo string, mods int, keysym string) bool {
	want, key := comboParse(combo)
	return key != "" && mods&(Shift|Ctrl|Alt) == want && keysymIs(keysym, key)
}

// ContextMenu is BK_contextmenu.
func (ctx *Context) ContextMenu(x, y, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inContextMenu(x, y, mods) })
}

// Key is BK_key.
func (ctx *Context) Key(text, keysym string, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inKey(text, keysym, mods) })
}

// KeyRelease is BK_key_release.
func (ctx *Context) KeyRelease(keysym string, mods int) int {
	e := ctx.makeEvent(nil, ctx.PointerX, ctx.PointerY, mods)
	e.Text = ""
	if keysym == "" {
		e.Keysym = ""
	} else {
		e.Keysym = keysym
	}
	if keysymIs(e.Keysym, ctx.KeyHeld) {
		ctx.KeyHeld = ""
	}
	if len(ctx.Popups) > 0 {
		top := ctx.Popups[len(ctx.Popups)-1]
		if top.Class.CanKeyUp() && top.Class.KeyUp(top, &e) != 0 {
			return 1
		}
	}
	n := ctx.Focus
	if n == nil {
		n = ctx.Hover
	}
	for ; n != nil; n = n.Parent {
		if customOf(n) != nil && n.Enabled() {
			ce := CustomEvent{Type: CustomKeyUp, Mods: mods, Keysym: e.Keysym}
			return customEvent(n, &ce, ctx.PointerX, ctx.PointerY)
		}
		if n.Flags&NFEvents != 0 {
			emit(n, EvKeyRelease, "\t"+e.Keysym, float64(mods), 0)
			return 1
		}
	}
	return 0
}

// inMotion is in_BK_motion.
func (ctx *Context) inMotion(x, y, mods int) int {
	if ctx.HasSkip {
		ctx.HasSkip = false
		if x == ctx.SkipX && y == ctx.SkipY {
			return 0 // the warp we caused
		}
	}
	ctx.PointerX, ctx.PointerY = x, y
	changed := ctx.hideTooltip()
	if ctx.RegionScrollUpdateAlpha(x, y) != 0 {
		changed = 1
	}
	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if ctx.Modal.Class.CanMove() {
			if ctx.Modal.Class.Move(ctx.Modal, &e) != 0 {
				changed = 1
			}
		}
		ctx.updateCursor()
		return changed
	}
	if customOf(ctx.Grab) != nil { // every motion, no drag threshold of ours
		g := ctx.Grab
		if x <= -50000 || y <= -50000 {
			return 0 // a host's "pointer left the window" while grabbed: keep the last position
		}
		e := ctx.makeEvent(g, x, y, mods)
		if g.Class.CanMove() {
			g.Class.Move(g, &e)
		}
		if under := ctx.hitAll(x, y); under != ctx.Hover {
			ctx.setHover(under)
		}
		ctx.updateCursor()
		return 1
	}
	if ctx.Grab != nil {
		vx, vy := x+ctx.OffX, y+ctx.OffY
		threshold := max(3, int(0.15*float32(Unit())))
		if !ctx.Dragging && (abs(vx-ctx.PressX) > threshold || abs(vy-ctx.PressY) > threshold) {
			ctx.Dragging = true
			ctx.updateCursor()
		}
		if ctx.Dragging {
			e := ctx.makeEvent(ctx.Grab, vx, vy, mods)
			if ctx.Grab.Class.CanDrag() {
				if ctx.Grab.Class.Drag(ctx.Grab, &e) != 0 {
					changed = 1
				}
			}
			if ctx.Grab != nil {
				nodeEvent(ctx.Grab, EvMotion, mods, &e)
			}
		}
		if ctx.Grab == nil { // the drag handler may have closed things
			return 1
		}
		if ctx.DtActive != 0 { // Blender: drag across toggles
			if ctx.dragToggleSegment(x, y) != 0 {
				changed = 1
			}
		}
		under := ctx.hitAll(x, y)
		if under != ctx.Hover {
			ctx.setHover(under)
			changed = 1
		}
		if ctx.continuous(mods) {
			ctx.wrapPointer(x, y)
		}
		return changed
	}
	under := ctx.hitAll(x, y)
	if under != ctx.Hover {
		ctx.setHover(under)
		changed = 1
	}
	if under != nil {
		e := ctx.makeEvent(under, x, y, mods)
		if under.Class.CanMove() {
			if under.Class.Move(under, &e) != 0 {
				changed = 1
			}
		}
		nodeEvent(under, EvMotion, mods, &e)
	}
	ctx.armTooltip(under, x, y)
	ctx.updateCursor()
	return changed
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// customExtraButton is custom_extra_button: a custom node grabbed by one
// button gets presses and releases of the others directly (ImGui holds
// several buttons at once).
func (ctx *Context) customExtraButton(x, y, button int, release bool, mods int) bool {
	g := ctx.Grab
	if customOf(g) == nil || button == ctx.PressButton {
		return false
	}
	typ := CustomPress
	clicks := 1
	if release {
		typ = CustomRelease
		clicks = 0
	}
	ce := CustomEvent{Type: typ, Button: button, Mods: mods, Clicks: clicks}
	customEvent(g, &ce, x, y)
	return true
}

// inPress is in_BK_press.
func (ctx *Context) inPress(x, y, mods int) int {
	button := 1
	if ctx.NextButton > 0 {
		button = ctx.NextButton
	}
	ctx.NextButton = 0
	if ctx.customExtraButton(x, y, button, false, mods) {
		return 1
	}
	ctx.hideTooltip()
	ctx.PointerX, ctx.PointerY = x, y
	ctx.PressX, ctx.PressY = x, y
	ctx.Dragging = false
	ctx.HasUngrab = false
	ctx.PressButton = button
	ctx.OffX, ctx.OffY = 0, 0
	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if ctx.Modal.Class.CanPress() {
			ctx.Modal.Class.Press(ctx.Modal, &e)
		}
		ctx.updateCursor()
		return 1
	}
	if len(ctx.Popups) > 0 {
		inside := false
		for _, p := range ctx.Popups {
			inside = inside || p.contains(x, y)
		}
		if !inside {
			ctx.ClosePopups() // an outside click only closes menus
			ctx.Hover = nil
			ctx.updateCursor()
			return 1
		}
	}
	target := ctx.hitAll(x, y)
	if ctx.Focus != nil && target != ctx.Focus {
		ctx.endEdit(true)
	}
	ctx.setHover(target)
	if target == nil || !target.Enabled() {
		ctx.Grab = nil // disabled components get no drags either
		return 1
	}
	ctx.Grab = target
	ctx.Interaction++
	invalidate(target)
	e := ctx.makeEvent(target, x, y, mods)
	now := nowSeconds()
	dblPx := doubleClickPx
	if mods&FromTouch != 0 {
		dblPx = Unit() // a finger lands wider
	}
	if ctx.LastClickNode == target && now-ctx.LastClickT < doubleClickS &&
		abs(x-ctx.LastClickX) <= dblPx && abs(y-ctx.LastClickY) <= dblPx {
		ctx.LastClickNode = nil
		nodeEvent(target, EvDouble, mods, &e)
		if target.Class.CanDbl() {
			target.Class.Dbl(target, &e)
		} else if target.Class.CanPress() {
			target.Class.Press(target, &e)
		}
	} else {
		ctx.LastClickT = now
		ctx.LastClickNode = target
		ctx.LastClickX, ctx.LastClickY = x, y
		nodeEvent(target, EvPress, mods, &e)
		if target.Class.CanPress() {
			target.Class.Press(target, &e)
		}
	}
	ctx.updateCursor()
	return 1
}

// endPress is end_press: the release, then the state; cancelled sees
// it outside, no release event, no menu pick.
func (ctx *Context) endPress(x, y, mods int, cancelled bool) int {
	wasContinuous := ctx.continuous(mods)
	ctx.DtActive = 0
	vx, vy := x+ctx.OffX, y+ctx.OffY
	grab := ctx.Grab
	if grab != nil && grab.Enabled() {
		e := ctx.makeEvent(grab, vx, vy, mods)
		e.Inside = e.Inside && !cancelled
		if grab.Class.CanRelease() {
			grab.Class.Release(grab, &e)
		}
		if ctx.Grab == grab && !cancelled {
			nodeEvent(grab, EvRelease, mods, &e)
		}
	}
	// the handler may have freed popups; re-read the grab
	grab = ctx.Grab
	ctx.Grab = nil
	if grab != nil {
		invalidate(grab)
	}
	if ctx.Dragging && !cancelled && ctx.PopupIndex(grab) < 0 {
		// press a menu button, drag onto an item, release to pick
		for i := len(ctx.Popups) - 1; i >= 0; i-- {
			p := ctx.Popups[i]
			if p.contains(x, y) && p != grab {
				e := ctx.makeEvent(p, x, y, mods)
				if p.Class.CanRelease() {
					p.Class.Release(p, &e)
				}
				break
			}
		}
	}
	ctx.Dragging = false
	if wasContinuous {
		// the pointer goes back where the drag began
		ux, uy := ctx.PressX, ctx.PressY
		if ctx.HasUngrab {
			ux, uy = ctx.UngrabX, ctx.UngrabY
		}
		ctx.HasUngrab = false
		ctx.SkipX, ctx.SkipY, ctx.HasSkip = ux, uy, true
		ctx.Host.Warp(ux, uy)
		x, y = ux, uy
	}
	ctx.OffX, ctx.OffY = 0, 0
	ctx.PointerX, ctx.PointerY = x, y
	ctx.setHover(ctx.hitAll(x, y))
	ctx.updateCursor()
	return 1
}

// inRelease is in_BK_release.
func (ctx *Context) inRelease(x, y, mods int) int {
	button := 1
	if ctx.NextButton > 0 {
		button = ctx.NextButton
	}
	ctx.NextButton = 0
	if ctx.customExtraButton(x, y, button, true, mods) {
		return 1
	}
	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if ctx.Modal.Class.CanRelease() {
			ctx.Modal.Class.Release(ctx.Modal, &e)
		}
		return 1
	}
	return ctx.endPress(x, y, mods, false)
}

// cancelDrag is cancel_drag: Escape cancels a drag, value back.
func (ctx *Context) cancelDrag() bool {
	if ctx.Grab == nil || !ctx.Dragging || !ctx.Grab.Class.CanCancel() {
		return false
	}
	ctx.Grab.Class.Cancel(ctx.Grab)
	ctx.HasUngrab = false
	return true
}

// cancelPress is bk_cancel_press: button_activate_exit with cancel.
func (ctx *Context) cancelPress(mods int) {
	ctx.NextButton = 0
	ctx.LastClickNode = nil
	if ctx.Modal != nil {
		ctx.EndModal()
	} else if ctx.Grab != nil {
		// unlike Escape, also a press that has not moved yet
		if ctx.Grab.Class.CanCancel() {
			ctx.Grab.Class.Cancel(ctx.Grab)
			ctx.HasUngrab = false
		}
		ctx.endPress(ctx.PointerX, ctx.PointerY, mods, true)
	}
}

// buttonsTarget is buttons_target: an editor's buttons node that
// takes middle and right presses.
func (ctx *Context) buttonsTarget(x, y int) *Node {
	if ctx.Modal != nil || len(ctx.Popups) > 0 {
		return nil
	}
	n := ctx.hitAll(x, y)
	if n != nil && n.Class.Flags&ClsButtons != 0 && n.Enabled() {
		return n
	}
	return nil
}

// inContextMenu is in_BK_context_menu.
func (ctx *Context) inContextMenu(x, y, mods int) int {
	if ctx.customExtraButton(x, y, 3, false, mods|Button3) {
		return 1
	}
	if ctx.Grab != nil && ctx.Dragging && ctx.Grab.Class.CanCancel() {
		ctx.Grab.Class.Cancel(ctx.Grab) // the right button cancels a drag
		ctx.HasUngrab = false
		return 1
	}
	if ctx.buttonsTarget(x, y) != nil && ctx.Grab == nil { // an editor takes the right button
		ctx.NextButton = 3
		r := ctx.inPress(x, y, mods|Button3)
		ctx.PressButton = 3
		return r
	}
	ctx.hideTooltip()
	if ctx.Modal != nil {
		ctx.EndModal()
		return 1
	}
	if ctx.Focus != nil {
		ctx.endEdit(true)
	}
	under := ctx.hitAll(x, y)
	if under != nil && under.Flags&NFEvents != 0 { // <Button-3> first
		e := ctx.makeEvent(under, x, y, mods)
		rawEvent(under, EvPress, mods, &e, 3)
	}
	inPopup := false
	for _, p := range ctx.Popups {
		inPopup = inPopup || p.contains(x, y)
	}
	target := ctx.hitAll(x, y)
	if !inPopup {
		ctx.ClosePopups()
	}
	for n := target; n != nil; n = n.Parent {
		if !n.Enabled() || ctx.PopupIndex(n) >= 0 {
			continue
		}
		items := collectContextItems(n)
		if len(items) > 0 {
			if inPopup {
				ctx.ClosePopups()
			}
			openMenu(ctx, n, items, n.Label, "", x, y)
			return 1
		}
	}
	return 1
}

// MenuItem is one entry of BKMenuSpec.
type MenuItem struct {
	Text     string // "-" is a separator
	Icon     int
	Shortcut string
	Checked  int // -1 none, 0/1 checkbox
	Enabled  int
	Ref      any
	Sub      []MenuItem
	Fn       func(data any)
	Data     any
}

const maxContextItems = 16 // BKMenuSpec items[16]

func collectContextItems(n *Node) []MenuItem {
	if !n.Class.CanContextItems() {
		if n.Class.Flags&ClsValue != 0 {
			return ValueContextItems(n)
		}
		return nil
	}
	items := n.Class.ContextItems(n)
	if len(items) > maxContextItems {
		items = items[:maxContextItems]
	}
	return items
}

// openMenu is BK_open_menu plus bk_menu_new's current item (the C's
// dropdown calls bk_menu_new directly). The variable stays a hook so
// tests and hosts can intercept it; the default is the real menu.
var openMenu = func(ctx *Context, owner *Node, items []MenuItem, title, current string, x, y int) {
	OpenMenu(ctx, owner, items, title, current, x, y)
}

// undoKey is undo_key: Ctrl+Z / Ctrl+Shift+Z / Ctrl+Y.
func (ctx *Context) undoKey(keysym string, mods int) int {
	if mods&Ctrl != 0 && keysymIs(keysym, "z") {
		if mods&Shift != 0 {
			if ctx.RedoOnce() {
				return 1
			}
		} else if ctx.UndoOnce() {
			return 1
		}
		return 0
	}
	if mods&Ctrl != 0 && keysymIs(keysym, "y") {
		if ctx.RedoOnce() {
			return 1
		}
	}
	return 0
}

// inKey is in_BK_key.
func (ctx *Context) inKey(text, keysym string, mods int) int {
	ctx.hideTooltip()
	if ctx.imeSwallowKey(text, keysym) {
		return 1 // typed text and Escape belong to the IME while it composes
	}
	e := ctx.makeEvent(nil, ctx.PointerX, ctx.PointerY, mods)
	e.Text = text
	e.Keysym = keysym
	ctx.KeyHeld = keysym
	ctx.Interaction++
	ctx.keyTaken = false
	// from the hovered widget, or over none from what is under the
	// pointer, also when a rebuild took the hovered widget away
	start := ctx.Hover
	if start == nil && ctx.Root != nil && ctx.PointerY >= ctx.HeaderH {
		start = deepest(ctx.Root, ctx.PointerX, ctx.PointerY)
	}
	first := ctx.Focus
	if first == nil {
		first = start
	}
	for n := first; n != nil; n = n.Parent {
		if n.Flags&NFEvents != 0 { // Tk/Qt key bindings see it first
			nodeEvent(n, EvKey, mods, &e)
			break
		}
	}
	if ctx.keyTaken {
		ctx.keyTaken = false
		return 1
	}
	if ctx.Modal != nil {
		if keysymIs(e.Keysym, "Escape") {
			ctx.EndModal()
		}
		return 1
	}
	if keysymIs(e.Keysym, "Escape") && ctx.cancelDrag() {
		return 1
	}
	if ctx.Focus != nil {
		f := ctx.Focus
		if f.Class.CanKey() && f.Class.Key(f, &e) != 0 {
			return 1
		}
		return ctx.undoKey(e.Keysym, mods)
	}
	if len(ctx.Popups) > 0 {
		top := ctx.Popups[len(ctx.Popups)-1]
		if top.Class.CanKey() && top.Class.Key(top, &e) != 0 {
			return 1
		}
		if keysymIs(e.Keysym, "Escape") {
			var after *Node
			if len(ctx.Popups) > 1 {
				after = ctx.Popups[len(ctx.Popups)-2]
			}
			ctx.ClosePopupsAfter(after)
			return 1
		}
		return 0
	}
	// bubble up to a handler
	for n := start; n != nil; n = n.Parent {
		if !n.Enabled() {
			continue
		}
		e.Lx = e.X - n.X
		e.Ly = e.Y - n.Y
		if n.nodeKey(&e) {
			return 1
		}
	}
	for i := range ctx.Keys {
		if keyModsMatch(mods, &ctx.Keys[i]) && keysymIs(e.Keysym, ctx.Keys[i].Keysym) {
			ctx.emit(nil, EvCall, ctx.Keys[i].Ref, 0, 0)
			return 1
		}
	}
	return ctx.undoKey(e.Keysym, mods)
}

// nodeKey is bk_node_key: the class's handler, else the value
// shortcuts.
func (n *Node) nodeKey(e *InputEvent) bool { return NodeKey(n, e) }

// wheelTarget is bk_wheel_target: hit_all, else the deepest
// non-interactive node so containers can scroll.
func (ctx *Context) wheelTarget(x, y int) *Node {
	target := ctx.hitAll(x, y)
	if target == nil && ctx.Root != nil && y >= ctx.HeaderH {
		target = deepest(ctx.Root, x, y)
	}
	return target
}

// pointerTarget is pointer_target: the custom node holding the
// pointer, else the one under it; nothing while a modal tool runs.
func (ctx *Context) pointerTarget(x, y int) *Node {
	if customOf(ctx.Grab) != nil {
		return ctx.Grab
	}
	if ctx.Modal != nil {
		return nil
	}
	return ctx.hitAll(x, y)
}

// inWheel is in_BK_wheel: the node, then its ancestors, then the
// region scroll.
func (ctx *Context) inWheel(x, y, delta int, px float32, mods int, horizontal bool) int {
	ctx.hideTooltip()
	target := ctx.wheelTarget(x, y)
	for n := target; n != nil; n = n.Parent {
		if !n.Enabled() {
			continue
		}
		e := ctx.makeEvent(n, x, y, mods)
		e.Delta = delta
		e.WheelY = px
		if n == target {
			nodeEvent(n, EvWheel, mods, &e)
		}
		if n.Class.CanWheel() {
			if n.Class.Wheel(n, &e) != 0 {
				return 1
			}
		} else if n.Class.Flags&ClsValue != 0 && ValueWheel(n, &e) != 0 {
			return 1
		}
	}
	// the region scroll: content taller than the view
	viewH := ctx.WinH - ctx.HeaderH
	if ctx.ContentH > viewH && len(ctx.Popups) == 0 && !horizontal {
		step := delta * 2 * Unit()
		if px != 0 {
			step = ScrollTake(&ctx.ScrollRem, px)
		}
		ns := clamp(ctx.ScrollY-step, 0, ctx.ContentH-viewH)
		moved := ns != ctx.ScrollY
		if moved {
			ctx.ScrollY = ns
			ctx.LayoutDirty = true
			ctx.request()
		}
		if ScrollAtEnd(ns, ctx.ContentH-viewH, px) {
			ctx.ScrollRem = 0 // at the end, the leftover is not carried
		}
		if moved || (px != 0 && !ScrollAtEnd(ns, ctx.ContentH-viewH, px)) {
			return 1
		}
	}
	return 0
}

// Scroll phases (BK_SCROLL_*).
const (
	ScrollWheel = 1 + iota // a wheel notch or a touchpad
	ScrollDrag             // a finger moves the content
	ScrollFling            // the content coasts on
	ScrollEnd              // the finger lifted
)

// SetScrollPhase is BK_scroll_phase.
func (ctx *Context) SetScrollPhase(phase int) { ctx.ScrollPhase = phase }

var timeBase = time.Now() // monotonic: the double-click window, as bk_time

func nowSeconds() float64 {
	// started at 1: timestamps at exactly 0 are the C's "none" sentinel
	return 1 + time.Since(timeBase).Seconds()
}

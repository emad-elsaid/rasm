// The input rules: press, release, motion, key, wheel, the context
// menu walk, key bindings, tooltips' timing and the modal tool.
// Faithful port of the input entry points of upstream
// kit/intern/kit_core.c (in_BK_press/release/motion/key/wheel/
// context_menu, end_press, bk_cancel_press, make_event, hit_all,
// set_hover, update_cursor, BK_bind, BK_timer, bk_begin/end_modal).
// Custom-node events, touch, gestures and the IME are wired here.
// Menu opening goes through the ContextMenuOpener hook (kit/widgets/menu).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"slices"
	"strconv"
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

// EvShift reports whether Shift was held during the event.
func EvShift(e *InputEvent) bool {
	return e.Mods&Shift != 0
}

// EvCtrl reports whether Ctrl was held during the event.
func EvCtrl(e *InputEvent) bool {
	return e.Mods&Ctrl != 0
}

// EvAlt reports whether Alt was held during the event.
func EvAlt(e *InputEvent) bool {
	return e.Mods&Alt != 0
}

// KeysymIs is bk_keysym_is: ASCII case-insensitive; both empty match.
func KeysymIs(keysym, name string) bool {
	if len(keysym) != len(name) {
		return false
	}

	for i := range len(keysym) {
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
	mods, keysym := ComboParse(combo)
	ctx.Keys = append(ctx.Keys, KeyBinding{Mods: mods, Keysym: keysym, Ref: ref})
}

const maxKeys = 64 // BK_MAX_KEYS

// ComboParse is bk_combo_parse: "ctrl+shift+x" -> mods and keysym;
// "ctrl++" binds the + key.
func ComboParse(combo string) (mods int, keysym string) {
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
func (ctx *Context) hitAll(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups) {
		if p.Contains(x, y) {
			return Hit(p, x, y)
		}
	}
	if ctx.Header != nil && ctx.Header.Contains(x, y) {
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
func deepest(n *Base, x, y int) *Base {
	if !n.Visible() || !n.Contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}

	for _, v := range slices.Backward(n.Kids) {
		if f := deepest(v, x, y); f != nil {
			return f
		}
	}

	return n
}

// makeEvent is make_event.
func (ctx *Context) makeEvent(target *Base, x, y, mods int) InputEvent {
	e := InputEvent{X: x, Y: y, Mods: mods, Text: "", Keysym: ""}
	if target != nil {
		e.Lx = x - target.X
		e.Ly = y - target.Y
		e.Inside = target.Contains(x, y)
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
func (ctx *Context) setHover(n *Base) {
	if n == ctx.Hover {
		return
	}
	old := ctx.Hover
	ctx.Hover = n
	if old != nil {
		if handler, ok := old.Widget.(Leaver); ok {
			handler.Leave()
		}
		Invalidate(old)
		rawEvent(old, EvLeave, 0, nil, 1)
	}
	if n != nil {
		Invalidate(n)
		rawEvent(n, EvEnter, 0, nil, 1)
	}
}

func (ctx *Context) pointerCursor() int {
	if ctx.Modal != nil {
		if ctx.Modal.Meta.Cursor != 0 {
			return ctx.Modal.Meta.Cursor
		}

		return CursorCrosshair
	}
	n := ctx.Grab
	if n != nil && ctx.Dragging && n.Meta.DragCursor != 0 && !htmlMode(n) {
		return n.Meta.DragCursor
	}
	if n == nil {
		n = ctx.Hover
	}
	if n == nil {
		return CursorDefault
	}
	if n.CursorOverride != 0 {
		return n.CursorOverride - 1
	}
	if !n.Enabled() {
		return CursorDefault
	}
	if cursor, ok := n.Widget.(CursorProvider); ok {
		return cursor.CursorAt(ctx.PointerX, ctx.PointerY)
	}

	return n.Meta.Cursor
}

// UpdateCursor refreshes the host cursor after input or a rebuild.
func (ctx *Context) UpdateCursor() {
	if name := ctx.pointerCursor(); name != ctx.Cursor {
		ctx.Cursor = name
		ctx.Host.SetCursor(name)
	}
}

// continuous is continuous(): a drag with the hidden pointer that
// wraps at the window edge. Not a finger's.
func (ctx *Context) continuous(mods int) bool {
	return mods&FromTouch == 0 && ctx.Grab != nil && ctx.Dragging &&
		!htmlMode(ctx.Grab) && ctx.Grab.Meta.DragCursor == CursorNone
}

type pointerLocker interface {
	LockPointer(x, y int) func() bool
}

func (s *contextInput) releasePointer() bool {
	if unlock := s.unlockPointer; unlock != nil {
		s.unlockPointer = nil

		return unlock()
	}

	return false
}

// Unlike wrap_pointer, recenter away from both edges even after repeated wraps.
func (ctx *Context) wrapPointer(x, y int) {
	if _, ok := ctx.Host.(pointerLocker); ok {
		return
	}
	ctx.beforeWarpX, ctx.beforeWarpY = x, y
	if ctx.HasSkip {
		return
	}
	const e = 12
	w, h := ctx.WinW, ctx.WinH
	if w <= 2*e || h <= 2*e {
		return
	}
	if x > e && x < w-e && y > e && y < h-e {
		return
	}
	px, py := w/2, h/2
	ctx.SkipX, ctx.SkipY, ctx.HasSkip = px, py, true
	ctx.Host.Warp(px, py)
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
func (ctx *Context) armTooltip(target *Base, x, y int) {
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
func (ctx *Context) TooltipTimeout() {
	ctx.tipTimer(ctx.TipSerial)
}

// tipTimer is the tooltip's delayed show.
func (ctx *Context) tipTimer(serial int) {
	if serial != ctx.TipSerial || ctx.TipNode == nil || ctx.Hover != ctx.TipNode {
		return
	}
	if ctx.Grab == nil && ctx.TipShown == 0 {
		ctx.tooltipShow()
	}
}

// rawEvent is raw_event: forward to an "events" node, the ref a
// formatted string (Tk's bind details).
func rawEvent(n *Base, kind, mods int, e *InputEvent, button int) {
	if !n.EventsEnabled() {
		return
	}
	if kind == EvKey && e != nil {
		Emit(n, kind, e.Text+"\t"+e.Keysym, float64(mods), 0)

		return
	}
	if kind == EvWheel && e != nil {
		// mods, button, phase, then the position relative to the node
		Emit(
			n,
			kind,
			strconv.Itoa(
				mods,
			)+" "+strconv.Itoa(
				button,
			)+" "+strconv.Itoa(
				e.Phase,
			)+" "+strconv.Itoa(
				e.Lx,
			)+" "+strconv.Itoa(
				e.Ly,
			),
			float64(e.Delta),
			float64(e.WheelY),
		)

		return
	}
	a, b := 0, 0
	if e != nil {
		a, b = e.X-n.X, e.Y-n.Y
	}
	Emit(n, kind, strconv.Itoa(mods)+" "+strconv.Itoa(button), float64(a), float64(b))
}

// nodeEvent is bk_event: the public form.
func nodeEvent(n *Base, kind, mods int, e *InputEvent) {
	rawEvent(n, kind, mods, e, 1)
}

// BeginModal is bk_begin_modal.
func (ctx *Context) BeginModal(w Widget) {
	tool := BaseOf(w)
	if ctx == nil || tool == nil {
		return
	}
	if tool.Parent == nil {
		tool.Parent = ctx.Root
	}
	ctx.Modal = tool
	ctx.UpdateCursor()
	ctx.Request()
}

// EndModal is bk_end_modal.
func (ctx *Context) EndModal() {
	m := ctx.Modal
	ctx.Modal = nil
	if m != nil {
		m.Parent = nil
		m.Free()
	}
	ctx.UpdateCursor()
	ctx.Request()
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
		e.Delta = signf(dy)

		return ctx.inputEntry(func() int {
			if handler, ok := t.Widget.(WheelHandler); ok {
				handler.Wheel(&e)
			}

			return 1
		})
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
	if (button == 2 || button == 3) && ctx.handleExtraButton(x, y, button, release, mods) {
		return 1
	}
	under := ctx.hitAll(x, y)
	if under == nil || !under.EventsEnabled() {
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

func (ctx *Context) handleExtraButton(x, y, button int, release bool, mods int) bool {
	bit := Button2
	if button == 3 {
		bit = Button3
	}
	if ctx.customExtraButton(x, y, button, release, mods|bit) {
		return true
	}
	if !release && button == 2 && ctx.Grab == nil && ctx.buttonsTarget(x, y, true) != nil {
		ctx.InInput++
		ctx.NextButton = button
		ctx.inPress(x, y, mods|bit)
		ctx.PressButton = button
		ctx.InInput--
		ctx.viewsCheck()

		return true
	}
	if release && ctx.Grab != nil && ctx.PressButton == button {
		ctx.InInput++
		ctx.NextButton = button
		ctx.inRelease(x, y, mods|bit)
		ctx.PressButton = 0
		ctx.InInput--
		ctx.viewsCheck()

		return true
	}

	return false
}

// FocusNode is BK_focus_node: give a text area the focus, or activate
// a text field.
func (ctx *Context) FocusNode(w Widget) {
	n := BaseOf(w)
	if n == nil {
		if ctx.Focus != nil {
			ctx.EndEdit(true)
		}

		return
	}
	if n == ctx.Focus || !n.Enabled() {
		return
	}

	switch {
	case n.Has(CapMultilineInput):
		if ctx.Focus != nil {
			ctx.EndEdit(true)
		}
		ctx.Focus = n
		Invalidate(n)
	case n.Has(CapTextInput):
		if activator, ok := n.Widget.(Activator); ok {
			activator.Activate()
		}
	}
}

// KeyTaken is BK_key_taken: the binding acted on the key.
func (ctx *Context) KeyTaken() {
	ctx.keyTaken = true
}

// ComboMatches is bk_combo_matches.
func ComboMatches(combo string, mods int, keysym string) bool {
	want, key := ComboParse(combo)

	return key != "" && mods&(Shift|Ctrl|Alt) == want && KeysymIs(keysym, key)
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
	if KeysymIs(e.Keysym, ctx.KeyHeld) {
		ctx.KeyHeld = ""
	}
	if len(ctx.Popups) > 0 {
		top := ctx.Popups[len(ctx.Popups)-1]
		if handler, ok := top.Widget.(KeyUpHandler); ok && handler.KeyUp(&e) != 0 {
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

			return DispatchCustomEvent(n, &ce, ctx.PointerX, ctx.PointerY)
		}
		if n.EventsEnabled() {
			Emit(n, EvKeyRelease, "\t"+e.Keysym, float64(mods), 0)

			return 1
		}
	}

	return 0
}

// inMotion is in_BK_motion.
func (ctx *Context) inMotion(x, y, mods int) int {
	if ctx.HasSkip {
		if x == ctx.SkipX && y == ctx.SkipY {
			ctx.HasSkip = false
			if ctx.continuous(mods) {
				// Motion queued before the warp still uses the old origin.
				ctx.OffX += ctx.beforeWarpX - x
				ctx.OffY += ctx.beforeWarpY - y
			}

			return 0 // the warp we caused
		}
		ctx.HasSkip = ctx.continuous(mods)
	}

	ctx.trackPointer(x, y, mods)
	changed := ctx.hideTooltip()
	if ctx.RegionScrollUpdateAlpha(ctx.PointerX, ctx.PointerY) != 0 {
		changed = 1
	}

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if mover, ok := ctx.Modal.Widget.(Mover); ok && mover.PointerMove(&e) != 0 {
			changed = 1
		}
		ctx.UpdateCursor()

		return changed
	}

	if customOf(ctx.Grab) != nil {
		return ctx.customMotion(x, y, mods)
	}
	if ctx.Grab != nil {
		return changed | ctx.grabMotion(x, y, mods)
	}

	under := ctx.hitAll(x, y)
	if under != ctx.Hover {
		ctx.setHover(under)
		changed = 1
	}
	if under != nil {
		e := ctx.makeEvent(under, x, y, mods)
		if mover, ok := under.Widget.(Mover); ok && mover.PointerMove(&e) != 0 {
			changed = 1
		}
		nodeEvent(under, EvMotion, mods, &e)
	}
	ctx.armTooltip(under, x, y)
	ctx.UpdateCursor()

	return changed
}

func (ctx *Context) customMotion(x, y, mods int) int {
	if x <= -50000 || y <= -50000 {
		return 0 // The host reported a window exit while grabbed.
	}

	g := ctx.Grab
	e := ctx.makeEvent(g, x, y, mods)
	if mover, ok := g.Widget.(Mover); ok {
		mover.PointerMove(&e)
	}
	if under := ctx.hitAll(x, y); under != ctx.Hover {
		ctx.setHover(under)
	}
	ctx.UpdateCursor()

	return 1
}

func (ctx *Context) trackPointer(x, y, mods int) {
	ctx.PointerX, ctx.PointerY = x, y
	if ctx.Grab == nil || ctx.Modal != nil || customOf(ctx.Grab) != nil {
		return
	}
	if !ctx.Dragging {
		threshold := max(3, int(0.15*float32(Unit())))
		if AbsInt(x-ctx.PressX) <= threshold && AbsInt(y-ctx.PressY) <= threshold {
			return
		}
		ctx.Dragging = true
		ctx.UpdateCursor()
		if host, ok := ctx.Host.(pointerLocker); ok && ctx.continuous(mods) {
			ctx.unlockPointer = host.LockPointer(ctx.PressX, ctx.PressY)
		}
	}
	// Unlike in_BK_motion, only the drag event follows the hidden pointer.
	if ctx.continuous(mods) {
		ctx.PointerX, ctx.PointerY = ctx.PressX, ctx.PressY
	}
}

func (ctx *Context) grabMotion(x, y, mods int) int {
	vx, vy := x+ctx.OffX, y+ctx.OffY
	changed := 0
	if ctx.Dragging {
		e := ctx.makeEvent(ctx.Grab, vx, vy, mods)
		if dragger, ok := ctx.Grab.Widget.(Dragger); ok && dragger.Drag(&e) != 0 {
			changed = 1
		}
		if ctx.Grab != nil {
			nodeEvent(ctx.Grab, EvMotion, mods, &e)
		}
	}
	if ctx.Grab == nil {
		return 1 // The drag handler may have closed the widget.
	}

	if ctx.continuous(mods) {
		ctx.setHover(ctx.Grab)
		ctx.wrapPointer(x, y)

		return changed
	}
	if ctx.DtActive != 0 && ctx.dragToggleSegment(x, y) != 0 {
		changed = 1
	}
	if under := ctx.hitAll(x, y); under != ctx.Hover {
		ctx.setHover(under)
		changed = 1
	}

	return changed
}

// AbsInt returns the absolute value of v.
func AbsInt(v int) int {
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
	DispatchCustomEvent(g, &ce, x, y)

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
	ctx.HasSkip = false
	ctx.releasePointer()
	ctx.PressButton = button
	ctx.OffX, ctx.OffY = 0, 0

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if presser, ok := ctx.Modal.Widget.(Presser); ok {
			presser.Press(&e)
		}
		ctx.UpdateCursor()

		return 1
	}
	if len(ctx.Popups) > 0 && !ctx.insidePopup(x, y) {
		ctx.ClosePopups() // an outside click only closes menus
		ctx.Hover = nil
		ctx.UpdateCursor()

		return 1
	}

	target := ctx.pressTarget(x, y, button)
	if ctx.Focus != nil && target != ctx.Focus {
		ctx.EndEdit(true)
	}
	ctx.setHover(target)
	if target == nil || !target.Enabled() {
		ctx.Grab = nil // disabled components get no drags either

		return 1
	}

	ctx.Grab = target
	ctx.Interaction++
	Invalidate(target)
	ctx.dispatchPress(target, x, y, mods)
	ctx.UpdateCursor()

	return 1
}

func (ctx *Context) insidePopup(x, y int) bool {
	for _, p := range ctx.Popups {
		if p.Contains(x, y) {
			return true
		}
	}

	return false
}

func (ctx *Context) dispatchPress(target *Base, x, y, mods int) {
	e := ctx.makeEvent(target, x, y, mods)

	now := NowSeconds()
	dblPx := doubleClickPx
	if mods&FromTouch != 0 {
		dblPx = Unit() // a finger lands wider
	}
	if ctx.LastClickNode == target && now-ctx.LastClickT < doubleClickS &&
		AbsInt(x-ctx.LastClickX) <= dblPx && AbsInt(y-ctx.LastClickY) <= dblPx {
		ctx.LastClickNode = nil
		nodeEvent(target, EvDouble, mods, &e)
		if double, ok := target.Widget.(DoublePresser); ok {
			double.Dbl(&e)

			return
		}
	} else {
		ctx.LastClickT = now
		ctx.LastClickNode = target
		ctx.LastClickX, ctx.LastClickY = x, y
		nodeEvent(target, EvPress, mods, &e)
	}
	if presser, ok := target.Widget.(Presser); ok {
		presser.Press(&e)
	}
}

// endPress is end_press: the release, then the state; cancelled sees
// it outside, no release event, no menu pick.
func (ctx *Context) endPress(x, y, mods int, cancelled bool) int {
	wasContinuous := ctx.continuous(mods)
	ctx.DtActive = 0
	vx, vy := x+ctx.OffX, y+ctx.OffY
	if wasContinuous {
		vx, vy = ctx.PressX, ctx.PressY
	}
	grab := ctx.Grab
	if grab != nil && grab.Enabled() {
		e := ctx.makeEvent(grab, vx, vy, mods)
		e.Inside = e.Inside && !cancelled
		if c, ok := grab.Widget.(Releaser); ok {
			c.Release(&e)
		}
		if ctx.Grab == grab && !cancelled {
			nodeEvent(grab, EvRelease, mods, &e)
		}
	}
	// the handler may have freed popups; re-read the grab
	grab = ctx.Grab
	ctx.Grab = nil
	if grab != nil {
		Invalidate(grab)
	}
	if ctx.Dragging && !wasContinuous && !cancelled && ctx.PopupIndex(grab) < 0 {
		// press a menu button, drag onto an item, release to pick
		for _, p := range slices.Backward(ctx.Popups) {
			if p.Contains(x, y) && p != grab {
				e := ctx.makeEvent(p, x, y, mods)
				if c, ok := p.Widget.(Releaser); ok {
					c.Release(&e)
				}
				break
			}
		}
	}
	ctx.Dragging = false
	restored := ctx.releasePointer()
	if _, native := ctx.Host.(pointerLocker); wasContinuous && !native {
		x, y = ctx.PressX, ctx.PressY
		ctx.SkipX, ctx.SkipY, ctx.HasSkip = x, y, true
		ctx.Host.Warp(x, y)
	} else if restored {
		x, y = ctx.PressX, ctx.PressY
	}
	ctx.OffX, ctx.OffY = 0, 0
	ctx.PointerX, ctx.PointerY = x, y
	ctx.setHover(ctx.hitAll(x, y))
	ctx.UpdateCursor()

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
		if c, ok := ctx.Modal.Widget.(Releaser); ok {
			c.Release(&e)
		}

		return 1
	}

	return ctx.endPress(x, y, mods, false)
}

// cancelDrag is cancel_drag: Escape cancels a drag, value back.
func (ctx *Context) cancelDrag() bool {
	if ctx.Grab == nil || !ctx.Dragging {
		return false
	}
	c, ok := ctx.Grab.Widget.(Canceler)
	if !ok {
		return false
	}
	c.Cancel()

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
		if c, ok := ctx.Grab.Widget.(Canceler); ok {
			c.Cancel()
		}
		ctx.endPress(ctx.PointerX, ctx.PointerY, mods, true)
	}
}

func (ctx *Context) pressTarget(x, y, button int) *Base {
	if button == 2 || button == 3 {
		return ctx.buttonsTarget(x, y, true)
	}

	return ctx.hitAll(x, y)
}

// Extend buttons_target to editors with interactive descendants.
func (ctx *Context) buttonsTarget(x, y int, bubble bool) *Base {
	if ctx.Modal != nil || len(ctx.Popups) > 0 {
		return nil
	}

	for n := range ctx.hitAll(x, y).Lineage() {
		if n.Meta.Flags&ClsButtons != 0 && n.Enabled() {
			return n
		}
		if !bubble {
			break
		}
	}

	return nil
}

// inContextMenu is in_BK_context_menu.
func (ctx *Context) inContextMenu(x, y, mods int) int {
	if ctx.customExtraButton(x, y, 3, false, mods|Button3) {
		return 1
	}
	if ctx.Grab != nil && ctx.Dragging {
		if c, ok := ctx.Grab.Widget.(Canceler); ok {
			c.Cancel() // the right button cancels a drag

			return 1
		}
	}
	if ctx.buttonsTarget(x, y, mods&Ctrl != 0) != nil && ctx.Grab == nil {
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
		ctx.EndEdit(true)
	}
	under := ctx.hitAll(x, y)
	if under != nil && under.EventsEnabled() { // <Button-3> first
		e := ctx.makeEvent(under, x, y, mods)
		rawEvent(under, EvPress, mods, &e, 3)
	}

	inPopup := ctx.insidePopup(x, y)
	target := ctx.hitAll(x, y)
	if !inPopup {
		ctx.ClosePopups()
	}

	for n := range target.Lineage() {
		if !n.Enabled() || ctx.PopupIndex(n) >= 0 {
			continue
		}
		items := collectContextItems(n)
		if len(items) == 0 {
			continue
		}
		if inPopup {
			ctx.ClosePopups()
		}
		ctx.openContextMenu(n, items, x, y)

		break
	}

	return 1
}

func (ctx *Context) openContextMenu(n *Base, items []MenuItem, x, y int) {
	if ctx.ContextMenuOpener == nil {
		return
	}
	var label string
	if c, ok := n.Widget.(interface{ LabelValue() string }); ok {
		label = c.LabelValue()
	}
	ctx.ContextMenuOpener(ctx, n, items, label, "", x, y)
}

const maxContextItems = 16 // BKMenuSpec items[16]

func collectContextItems(n *Base) []MenuItem {
	provider, ok := n.Widget.(ContextMenuProvider)
	if !ok {
		if n.Meta.Flags&ClsValue != 0 {
			return ValueContextItems(n)
		}

		return nil
	}
	var items []MenuItem
	if ok {
		items = provider.ContextItems()
	}
	if len(items) > maxContextItems {
		items = items[:maxContextItems]
	}

	return items
}

// undoKey is undo_key: Ctrl+Z / Ctrl+Shift+Z / Ctrl+Y.
func (ctx *Context) undoKey(keysym string, mods int) int {
	if mods&Ctrl == 0 {
		return 0
	}
	z := KeysymIs(keysym, "z")
	if z && mods&Shift == 0 {
		return Btoi(ctx.UndoOnce())
	}
	if z || KeysymIs(keysym, "y") {
		return Btoi(ctx.RedoOnce())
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

	for n := range first.Lineage() {
		if n.EventsEnabled() { // Tk/Qt key bindings see it first
			nodeEvent(n, EvKey, mods, &e)
			break
		}
	}
	if ctx.keyTaken {
		ctx.keyTaken = false

		return 1
	}

	if ctx.Modal != nil {
		if KeysymIs(e.Keysym, "Escape") {
			ctx.EndModal()
		}

		return 1
	}
	if KeysymIs(e.Keysym, "Escape") && ctx.cancelDrag() {
		return 1
	}

	if ctx.Focus != nil {
		f := ctx.Focus
		if handler, ok := f.Widget.(KeyHandler); ok && handler.Key(&e) != 0 {
			return 1
		}

		return ctx.undoKey(e.Keysym, mods)
	}
	if len(ctx.Popups) > 0 {
		return ctx.popupKey(&e)
	}

	return ctx.bubbleKey(start, &e, mods)
}

func (ctx *Context) popupKey(e *InputEvent) int {
	top := ctx.Popups[len(ctx.Popups)-1]
	if handler, ok := top.Widget.(KeyHandler); ok && handler.Key(e) != 0 {
		return 1
	}
	if KeysymIs(e.Keysym, "Escape") {
		var after *Base
		if len(ctx.Popups) > 1 {
			after = ctx.Popups[len(ctx.Popups)-2]
		}
		ctx.ClosePopupsAfter(after)

		return 1
	}

	return 0
}

func (ctx *Context) bubbleKey(start *Base, e *InputEvent, mods int) int {
	// bubble up to a handler
	for n := range start.Lineage() {
		if !n.Enabled() {
			continue
		}
		e.Lx = e.X - n.X
		e.Ly = e.Y - n.Y
		if n.nodeKey(e) {
			return 1
		}
	}

	for i := range ctx.Keys {
		if keyModsMatch(mods, &ctx.Keys[i]) && KeysymIs(e.Keysym, ctx.Keys[i].Keysym) {
			ctx.Emit(nil, EvCall, ctx.Keys[i].Ref, 0, 0)

			return 1
		}
	}

	return ctx.undoKey(e.Keysym, mods)
}

// nodeKey is bk_node_key: the class's handler, else the value
// shortcuts.
func (n *Base) nodeKey(e *InputEvent) bool {
	return NodeKey(n, e)
}

// wheelTarget is bk_wheel_target: hit_all, else the deepest
// non-interactive node so containers can scroll.
func (ctx *Context) wheelTarget(x, y int) *Base {
	target := ctx.hitAll(x, y)
	if target == nil && ctx.Root != nil && y >= ctx.HeaderH {
		target = deepest(ctx.Root, x, y)
	}

	return target
}

// pointerTarget is pointer_target: the custom node holding the
// pointer, else the one under it; nothing while a modal tool runs.
func (ctx *Context) pointerTarget(x, y int) *Base {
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
	for n := range target.Lineage() {
		if !n.Enabled() {
			continue
		}
		e := ctx.makeEvent(n, x, y, mods)
		e.Delta = delta
		e.WheelY = px
		if n == target {
			nodeEvent(n, EvWheel, mods, &e)
		}
		if handler, ok := n.Widget.(WheelHandler); ok {
			if handler.Wheel(&e) != 0 {
				return 1
			}
		} else if n.Meta.Flags&ClsValue != 0 && ValueWheel(n, &e) != 0 {
			return 1
		}
	}
	// the region scroll: content taller than the view
	viewH := ctx.WinH - ctx.HeaderH
	if ctx.ContentH <= viewH || len(ctx.Popups) != 0 || horizontal {
		return 0
	}
	step := delta * 2 * Unit()
	if px != 0 {
		step = ScrollTake(&ctx.ScrollRem, px)
	}
	ns := ClampI(ctx.ScrollY-step, 0, ctx.ContentH-viewH)
	moved := ns != ctx.ScrollY
	if moved {
		ctx.ScrollY = ns
		ctx.LayoutDirty = true
		ctx.Request()
	}
	atEnd := ScrollAtEnd(ns, ctx.ContentH-viewH, px)
	if atEnd {
		ctx.ScrollRem = 0 // at the end, the leftover is not carried
	}

	return Btoi(moved || (px != 0 && !atEnd))
}

// Scroll phases (BK_SCROLL_*).
const (
	ScrollWheel = 1 + iota // a wheel notch or a touchpad
	ScrollDrag             // a finger moves the content
	ScrollFling            // the content coasts on
	ScrollEnd              // the finger lifted
)

// SetScrollPhase is BK_scroll_phase.
func (ctx *Context) SetScrollPhase(phase int) {
	ctx.ScrollPhase = phase
}

var timeBase = time.Now() // monotonic: the double-click window, as bk_time

// NowSeconds returns monotonic seconds with zero reserved for unset timestamps.
func NowSeconds() float64 {
	// started at 1: timestamps at exactly 0 are the C's "none" sentinel
	return 1 + time.Since(timeBase).Seconds()
}

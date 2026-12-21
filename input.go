// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	doubleClickInterval = 350 * time.Millisecond
	doubleClickPx       = 4
	tooltipDelay        = 500 * time.Millisecond
	timerFrame          = -1 // widget frames
)

// InputEvent describes input at a node in window and node-relative coordinates.
type InputEvent struct {
	X, Y           int // window
	Lx, Ly         int // relative to the node
	Dx, Dy         int // since press
	Mods           int
	Button         int // pressed or released button; zero for other events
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

// KeysymIs compares key names ignoring ASCII case and treats two empty names as equal.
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

// KeyBinding associates a key and its modifiers with a callback reference.
type KeyBinding struct {
	Mods   int
	Keysym string
	Ref    any
}

// Bind registers a shortcut such as "ctrl+s" to dispatch a call event to ref.
func (ctx *Context) Bind(combo string, ref any) {
	mods, keysym := ComboParse(combo)

	ctx.Keys = append(ctx.Keys, KeyBinding{Mods: mods, Keysym: keysym, Ref: ref})
}

// ComboParse splits a shortcut into modifiers and a key name; "ctrl++" binds the plus key.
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

// inputEntry marks the undo scope and notifies the host of changes after dispatch.
func (ctx *Context) inputEntry(call func() int) int {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseInput)()
	}

	ctx.InInput++

	r := call()
	ctx.InInput--
	ctx.viewsCheck()

	return r
}

// SetPointer records the pointer position in window coordinates without dispatching motion.
func (ctx *Context) SetPointer(x, y int) {
	ctx.PointerX, ctx.PointerY = x, y
}

// hitAll checks popups from front to back, then the header and the root below it.
func (ctx *Context) hitAll(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups) {
		if p.Contains(x, y) {
			return Hit(p, x, y)
		}
	}

	lift := ctx.Overlay
	if lift.Node == nil || y < ctx.viewport.headerH && !lift.Node.IsWithin(ctx.Header()) {
		return ctx.viewport.hit(ctx.Root, x, y)
	}

	if hit := lift.hit(x, y); hit != nil {
		return hit
	}

	under := ctx.viewport.hit(ctx.Root, x, y)
	if under.IsWithin(lift.Node) {
		return nil
	}

	return under
}

func (lift DragOverlay) hit(x, y int) *Base {
	for p := lift.Node.Parent; p != nil; p = p.Parent {
		if !p.Visible() || !p.Contains(x, y) || p.clipExcludes(x, y) {
			return nil
		}
	}

	return Hit(lift.Node, x-lift.X+lift.Node.X, y-lift.Y+lift.Node.Y)
}

// InspectAt picks the deepest visible node, including noninteractive labels and containers.
func (ctx *Context) InspectAt(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups) {
		if n := deepest(p, x, y); n != nil {
			return n
		}
	}

	if header := ctx.Header(); header != nil && header.Contains(x, y) {
		return deepest(header, x, y)
	}

	return ctx.viewport.deepest(ctx.Root, x, y)
}

// deepest finds the deepest visible node, including noninteractive nodes.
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

func (ctx *Context) makeEvent(target *Base, x, y, mods int) InputEvent {
	e := InputEvent{X: x, Y: y, Mods: mods}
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

// setHover dispatches leave and enter events and requests redraws.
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

// continuous reports whether a hidden pointer wraps during a non-touch drag.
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

// Recenter away from both edges even after repeated wraps.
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

// HideTooltip cancels a pending tooltip and returns one if a visible tooltip was hidden.
func (ctx *Context) HideTooltip() int {
	ctx.tip.serial++
	if ctx.tip.shown {
		ctx.tip.shown = false
		ctx.tooltipDamage()

		return 1
	}

	return 0
}

// TooltipTimeout shows the current hover description immediately for a headless host.
func (ctx *Context) TooltipTimeout() {
	if ctx.tip.shown {
		return
	}

	ctx.tip.node, ctx.tip.x, ctx.tip.y = ctx.Hover, ctx.PointerX, ctx.PointerY
	ctx.tip.show(ctx)
}

// rawEvent forwards formatted event details to a node with raw events enabled.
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

func nodeEvent(n *Base, kind, mods int, e *InputEvent) {
	rawEvent(n, kind, mods, e, 1)
}

// BeginModal activates a detached tool on this context's root.
func (ctx *Context) BeginModal(w Widget) {
	tool := BaseOf(w)
	if ctx == nil || tool == nil || tool.CtxRoot != nil || tool.Parent != nil {
		return
	}

	tool.Parent = ctx.Root
	ctx.mountTree(tool)

	ctx.Modal = tool
	ctx.UpdateCursor()
	ctx.Request()
}

// EndModal frees the active modal tool and refreshes the cursor.
func (ctx *Context) EndModal() {
	m := ctx.Modal

	ctx.Modal = nil

	if m != nil {
		m.Parent = nil
		ctx.stopTreeMotions(m)
		m.Free()
	}

	ctx.UpdateCursor()
	ctx.Request()
}

// Press dispatches a primary button press at window coordinates (x, y).
func (ctx *Context) Press(x, y, mods int) int {
	if tr := ctx.Trace; tr != nil && tr.Pick != nil && ctx.Grab == nil {
		ctx.pickMotion(x, y, mods)

		ctx.pickPressed = true
		ctx.LastClickNode = nil

		if ctx.Trace == tr && tr.Pick != nil {
			tr.Pick(ctx.InspectAt(x, y))
		}

		return 1
	}

	ctx.pickPressed = false

	return ctx.inputEntry(func() int { return ctx.inPress(x, y, mods) })
}

// Release ends a primary button press at window coordinates (x, y).
func (ctx *Context) Release(x, y, mods int) int {
	if ctx.pickPressed {
		ctx.pickPressed = false
		ctx.pickMotion(x, y, mods)

		return 1
	}

	return ctx.inputEntry(func() int { return ctx.inRelease(x, y, mods) })
}

// Motion updates hover or drag state at window coordinates (x, y).
func (ctx *Context) Motion(x, y, mods int) int {
	if ctx.pickPressed || (ctx.Grab == nil && ctx.Trace != nil && ctx.Trace.Pick != nil) {
		ctx.pickMotion(x, y, mods)

		return 1
	}

	return ctx.inputEntry(func() int { return ctx.inMotion(x, y, mods) })
}

func (ctx *Context) pickMotion(x, y, mods int) {
	ctx.trackPointer(x, y, mods)
	ctx.HideTooltip()
	ctx.setHover(ctx.hitAll(x, y))
	ctx.UpdateCursor()
}

// Cancel aborts the current press and all active touches when the host loses the pointer.
func (ctx *Context) Cancel(mods int) int {
	ctx.pickPressed = false

	touched := ctx.touch.State != TouchIdle
	ctx.touchCancelAll()

	r := ctx.cancelPointer(mods)

	if touched {
		return 1
	}

	return r
}

// cancelPointer ends the press without applying it.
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

// Wheel dispatches discrete wheel steps at window coordinates (x, y).
func (ctx *Context) Wheel(x, y, delta, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, mods, delta, 0, float32(delta), false) })
}

// Scroll dispatches fractional notches or one discrete step per active axis.
func (ctx *Context) Scroll(x, y int, dx, dy float32, mods int) int {
	if dx == 0 && dy == 0 {
		return 0
	}

	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, mods, signf(dy), dx, dy, false) })
}

// ScrollPx dispatches scroll distances in pixels of content movement.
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

	if dx == 0 && dy == 0 {
		return 0
	}

	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, mods, signf(dy), dx, dy, true) })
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

// Button dispatches raw button events and routes middle and right clicks to editors.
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

	if ctx.extraButton(x, y, button, release, mods|bit) {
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

// FocusNode focuses a text area, activates a text field or ends editing if w is nil.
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

// KeyTaken marks the current key as handled by a binding.
func (ctx *Context) KeyTaken() {
	ctx.keyTaken = true
}

// ComboMatches reports whether the key name and Shift, Ctrl and Alt states match combo.
func ComboMatches(combo string, mods int, keysym string) bool {
	want, key := ComboParse(combo)

	return key != "" && mods&(Shift|Ctrl|Alt) == want && KeysymIs(keysym, key)
}

// ContextMenu requests a context menu at window coordinates (x, y).
func (ctx *Context) ContextMenu(x, y, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inContextMenu(x, y, mods) })
}

// Key dispatches a key press with its typed text, key name and modifiers.
func (ctx *Context) Key(text, keysym string, mods int) int {
	if tr := ctx.Trace; tr != nil && tr.Pick != nil && KeysymIs(keysym, "Escape") {
		ctx.pickEscape = true

		tr.Pick(nil)

		return 1
	}

	if KeysymIs(keysym, "Escape") {
		ctx.pickEscape = false
	}

	return ctx.inputEntry(func() int { return ctx.inKey(text, keysym, mods) })
}

// KeyRelease clears a matching held key and dispatches the release to key handlers.
func (ctx *Context) KeyRelease(keysym string, mods int) int {
	if ctx.pickEscape && KeysymIs(keysym, "Escape") {
		ctx.pickEscape = false

		return 1
	}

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
		if handler, ok := n.Widget.(KeyUpHandler); ok && n.Enabled() {
			e.Lx, e.Ly = ctx.PointerX-n.X, ctx.PointerY-n.Y

			return handler.KeyUp(&e)
		}

		if n.EventsEnabled() {
			Emit(n, EvKeyRelease, "\t"+e.Keysym, float64(mods), 0)

			return 1
		}
	}

	return 0
}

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

	changed := ctx.HideTooltip()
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

	if ctx.Grab.Has(CapPointerGrab) {
		return ctx.pointerMotion(x, y, mods)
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

	ctx.tip.arm(ctx, under, x, y)
	ctx.UpdateCursor()

	return changed
}

func (ctx *Context) pointerMotion(x, y, mods int) int {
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
	if ctx.Grab == nil || ctx.Modal != nil || ctx.Grab.Has(CapPointerGrab) {
		return
	}

	if !ctx.Dragging {
		threshold := max(3, int(0.15*float32(ctx.Unit())))
		if AbsInt(x-ctx.PressX) <= threshold && AbsInt(y-ctx.PressY) <= threshold {
			return
		}

		ctx.Dragging = true
		ctx.UpdateCursor()

		if host, ok := ctx.Host.(pointerLocker); ok && ctx.continuous(mods) {
			ctx.unlockPointer = host.LockPointer(ctx.PressX, ctx.PressY)
		}
	}

	// Only the drag event follows the hidden pointer.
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

// A widget with pointer capture receives other button presses and releases directly.
func (ctx *Context) extraButton(x, y, button int, release bool, mods int) bool {
	g := ctx.Grab
	if !g.Has(CapPointerGrab) || button == ctx.PressButton {
		return false
	}

	e := ctx.makeEvent(g, x, y, mods)

	e.Button = button

	if release {
		if handler, ok := g.Widget.(Releaser); ok {
			handler.Release(&e)
		}
	} else if handler, ok := g.Widget.(Presser); ok {
		handler.Press(&e)
	}

	return true
}

func (ctx *Context) inPress(x, y, mods int) int {
	ctx.text.hide(ctx)

	button := 1
	if ctx.NextButton > 0 {
		button = ctx.NextButton
	}

	ctx.NextButton = 0
	if ctx.extraButton(x, y, button, false, mods) {
		return 1
	}

	ctx.beginPress(x, y, button)

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)

		e.Button = button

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
	if ctx.Focus != nil && target != ctx.Focus && !ctx.text.ownsMenu(target) {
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

func (ctx *Context) beginPress(x, y, button int) {
	ctx.HideTooltip()

	ctx.PointerX, ctx.PointerY = x, y
	ctx.PressX, ctx.PressY = x, y
	ctx.Dragging = false
	ctx.HasSkip = false
	ctx.releasePointer()

	ctx.PressButton = button
	ctx.OffX, ctx.OffY = 0, 0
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
	ctx.PressInteraction = ctx.Interaction

	e := ctx.makeEvent(target, x, y, mods)

	e.Button = ctx.PressButton

	now := ctx.Now()
	dblPx := doubleClickPx

	if mods&FromTouch != 0 {
		dblPx = ctx.Unit() // a finger lands wider
	}

	if ctx.LastClickNode == target && now-ctx.LastClickT < doubleClickInterval &&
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

// Cancellation counts as an outside release and skips release events and menu selection.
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

		e.Button = ctx.PressButton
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
		ctx.releasePopupItem(grab, x, y, mods)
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

func (ctx *Context) releasePopupItem(grab *Base, x, y, mods int) {
	// press a menu button, drag onto an item, release to pick
	for _, p := range slices.Backward(ctx.Popups) {
		if p.Contains(x, y) && p != grab {
			e := ctx.makeEvent(p, x, y, mods)

			e.Button = ctx.PressButton

			if c, ok := p.Widget.(Releaser); ok {
				c.Release(&e)
			}

			return
		}
	}
}

func (ctx *Context) inRelease(x, y, mods int) int {
	button := 1
	if ctx.NextButton > 0 {
		button = ctx.NextButton
	}

	ctx.NextButton = 0
	if ctx.extraButton(x, y, button, true, mods) {
		return 1
	}

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)

		e.Button = button

		if c, ok := ctx.Modal.Widget.(Releaser); ok {
			c.Release(&e)
		}

		return 1
	}

	return ctx.endPress(x, y, mods, false)
}

// cancelDrag restores the pre-drag value on Escape.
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

// Bubbling lets an editor handle button events over interactive descendants.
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

func (ctx *Context) inContextMenu(x, y, mods int) int {
	ctx.text.hide(ctx)

	if ctx.extraButton(x, y, 3, false, mods|Button3) {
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

	ctx.HideTooltip()

	if ctx.Modal != nil {
		ctx.EndModal()

		return 1
	}

	under := ctx.hitAll(x, y)
	if ctx.text.ownsMenu(under) {
		return 1
	}

	if ctx.Focus != nil && (under != ctx.Focus || !textMenuTarget(under)) {
		ctx.EndEdit(true)

		under = ctx.hitAll(x, y)
	}

	if under != nil && under.EventsEnabled() { // <Button-3> first
		e := ctx.makeEvent(under, x, y, mods)
		rawEvent(under, EvPress, mods, &e, 3)
	}

	inPopup := ctx.insidePopup(x, y)
	target := ctx.hitAll(x, y)

	if !inPopup {
		ctx.ClosePopups()
	}

	if target != nil {
		ctx.Deliver(target, PointerEvent{N: target, Kind: EvContextClick, Mods: mods, Button: 3, X: x, Y: y})
		ctx.text.trackMenu(ctx, target)
	}

	return 1
}

// undoKey handles Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y.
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

func (ctx *Context) inKey(text, keysym string, mods int) int {
	ctx.text.hide(ctx)
	ctx.HideTooltip()

	if result, ok := ctx.text.key(ctx, text, keysym, mods); ok {
		return result
	}

	e := ctx.makeEvent(nil, ctx.PointerX, ctx.PointerY, mods)

	e.Text, e.Keysym = text, keysym
	ctx.KeyHeld = keysym
	ctx.Interaction++

	ctx.keyTaken = false

	if ctx.Modal == nil && len(ctx.Popups) > 0 {
		if pl := PopupPlaceOf(ctx.Popups[len(ctx.Popups)-1]); pl != nil && pl.CaptureKeys {
			return ctx.popupKey(&e)
		}
	}

	// Fall back to the node under the pointer if a rebuild removed the hovered widget.
	start := ctx.Hover
	if start == nil {
		start = ctx.viewport.deepest(ctx.Root, ctx.PointerX, ctx.PointerY)
	}

	ctx.dispatchKeyBinding(start, &e, mods)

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

	if f := ctx.Focus; f != nil {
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

func (ctx *Context) dispatchKeyBinding(start *Base, e *InputEvent, mods int) {
	first := ctx.Focus
	if first == nil {
		first = start
	}

	for n := range first.Lineage() {
		if n.EventsEnabled() { // Tk/Qt key bindings see it first
			nodeEvent(n, EvKey, mods, e)

			return
		}
	}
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

// nodeKey uses value shortcuts only when the widget has no key handler.
func (n *Base) nodeKey(e *InputEvent) bool {
	return NodeKey(n, e)
}

// wheelTarget falls back to noninteractive nodes so their containers can scroll.
func (ctx *Context) wheelTarget(x, y int) *Base {
	target := ctx.hitAll(x, y)
	if target == nil {
		return ctx.viewport.deepest(ctx.Root, x, y)
	}

	return target
}

func wheelStart(target *Base, x, y int) *Base {
	// An ancestor listening for raw events can mask padding inside a scrollable child.
	if target != nil && target.EventsEnabled() && target.Meta.Flags&ClsInteractive == 0 {
		for n := range deepest(target, x, y).Lineage() {
			if n == target {
				break
			}

			if _, ok := n.Widget.(WheelHandler); ok && n.Enabled() {
				return n
			}
		}
	}

	return target
}

// pointerTarget honors pointer grabs even when a modal tool blocks hit testing.
func (ctx *Context) pointerTarget(x, y int) *Base {
	if ctx.Grab.Has(CapPointerGrab) {
		return ctx.Grab
	}

	if ctx.Modal != nil {
		return nil
	}

	return ctx.hitAll(x, y)
}

// inWheel offers scrolling to the node, then its ancestors and finally the region.
func (ctx *Context) inWheel(x, y, mods, delta int, dx, dy float32, pixels bool) int {
	ctx.HideTooltip()

	target := ctx.wheelTarget(x, y)
	start := wheelStart(target, x, y)

	if ctx.Grab.Has(CapPointerGrab) {
		start, target = ctx.Grab, ctx.Grab
	}

	var handled int

	for n := range start.Lineage() {
		if !n.Enabled() {
			continue
		}

		if n != start {
			target = nil
		}

		e := ctx.makeEvent(n, x, y, mods)

		e.Delta = delta

		if n.Has(CapPreciseWheel) {
			if offerPrecise(n, target, e, dx, dy, pixels) {
				return 1
			}

			continue
		}

		if dy != 0 && offerStep(n, target, e, dy, pixels) {
			dy, delta, handled = 0, 0, 1
		}

		e.Mods |= Shift

		e.Delta = -signf(dx)

		if dx != 0 && offerStep(n, target, e, -dx, pixels) {
			dx, handled = 0, 1
		}

		if dx == 0 && dy == 0 {
			return handled
		}
	}

	if len(ctx.Popups) != 0 || dy == 0 {
		return handled
	}

	return handled | ctx.scrollViewport(delta, dy, pixels)
}

func (ctx *Context) scrollViewport(delta int, dy float32, pixels bool) int {
	if !pixels {
		dy = 0
	}

	moved, consumed := ctx.viewport.wheel(ctx.WinH, delta, ctx.Unit(), dy)
	if moved {
		ctx.LayoutDirty = true
		ctx.Request()
	}

	return Btoi(consumed)
}

func offerPrecise(n, target *Base, e InputEvent, dx, dy float32, pixels bool) bool {
	e.WheelX, e.WheelY = dx, dy

	if pixels {
		notch := 2 * float32(n.Ctx().Unit())

		e.WheelX, e.WheelY = dx/notch, dy/notch
	}

	return offerWheel(n, target, e)
}

func offerStep(n, target *Base, e InputEvent, distance float32, pixels bool) bool {
	if pixels {
		e.WheelY = distance
	}

	return offerWheel(n, target, e)
}

func offerWheel(n, target *Base, e InputEvent) bool {
	if target != nil {
		raw := e

		raw.Lx, raw.Ly = e.X-target.X, e.Y-target.Y
		nodeEvent(target, EvWheel, raw.Mods, &raw)
	}

	if handler, ok := n.Widget.(WheelHandler); ok {
		return handler.Wheel(&e) != 0
	}

	return n.Meta.Flags&ClsValue != 0 && ValueWheel(n, &e) != 0
}

// Scroll phases distinguish wheel input, direct manipulation, coasting and release.
const (
	ScrollWheel = 1 + iota // a wheel notch or a touchpad
	ScrollDrag             // a finger moves the content
	ScrollFling            // the content coasts on
	ScrollEnd              // the finger lifted
)

// SetScrollPhase records the phase for subsequent scroll events.
func (ctx *Context) SetScrollPhase(phase int) {
	ctx.ScrollPhase = phase
}

// shared: click timestamps need a common monotonic origin.
var timeBase = time.Now()

// Now returns monotonic elapsed time with zero reserved for unset timestamps.
func Now() time.Duration {
	return time.Second + time.Since(timeBase)
}

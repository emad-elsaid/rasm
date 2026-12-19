// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"
	"time"
)

const (
	touchSlopDP     = 8.0
	longPress       = 500 * time.Millisecond
	touchOff        = -100000
	touchMinMagnify = 1e-4 // smaller spread changes are no pinch (a pan's rounding)
	touchMinDegrees = 0.01
)

// Touch phases.
const (
	TouchDown = iota
	TouchMove
	TouchUp
	TouchCancel
)

// Contact roles.
type contactRole int

const (
	contactFree contactRole = iota
	contactLead
	contactPair
	contactRaw
	contactIdle
)

type touchContact struct {
	id   int
	role contactRole
	x, y float32 // its last position, window pixels
	raw  *Base   // contactRaw: the widget it belongs to
}

// TouchState tracks the gesture shared by non-raw contacts.
type TouchState int

// Gesture states from first contact until all fingers lift.
const (
	TouchIdle TouchState = iota
	TouchTap
	TouchPress
	TouchScroll
	TouchPinch
	TouchSpent
	TouchSelection
)

// touch tracks gestures shared by contacts that are not delivered directly to widgets.
type touch struct {
	selection    selectionOverlay
	C            []touchContact
	cancelling   bool
	State        TouchState
	Lead         int     // the one-finger path's contact, else -1
	Pair         [2]int  // TouchPinch: its contacts, else -1
	DownX, DownY float32 // where the lead went down
	LastX, LastY float32 // the scroll's last point
	AnchorX      int     // what scrolls is under here
	AnchorY      int
	Dist, Angle  float32       // TouchPinch: spread and angle at the last update
	Moved        uint          // TouchPinch: bit 0 / 1, that finger moved since the last update
	PinchTarget  *Base         // TouchPinch: magnify / rotate go to it
	LongPressAt  time.Duration // Deadline for a context menu or word selection.
	VT           velocityTracker

	// the fling after a one-finger scroll, per axis
	FlingX, FlingY         fling
	FlingDoneX, FlingDoneY float32
	FlingT0                time.Duration // when it began, 0: no fling
}

func touchInit(t *touch) {
	*t = touch{}
	t.Lead = -1
	t.Pair[0], t.Pair[1] = -1, -1
}

// forget detaches contacts from nodes leaving the tree.
func (t *touch) forget(subtree *Base) {
	if n := t.selection.owner; n != nil && n.IsWithin(subtree) {
		t.selection = selectionOverlay{}
	}

	for i := range t.C {
		c := &t.C[i]
		if c.role == contactRaw && c.raw.IsWithin(subtree) {
			c.role = contactIdle // its node is gone: the rest of the contact is nobody's
			c.raw = nil
		}
	}
	if t.PinchTarget != nil && t.PinchTarget.IsWithin(subtree) {
		t.PinchTarget = nil
	}
}

// find returns the contact slot or -1 for an untracked finger.
func (t *touch) find(id int) int {
	for i := range t.C {
		if t.C[i].role != contactFree && t.C[i].id == id {
			return i
		}
	}

	return -1
}

func (ctx *Context) touchLeave() {
	ctx.Motion(touchOff, touchOff, FromTouch)
}

// touchScroll moves the content under the anchor along with the fingers.
func (ctx *Context) touchScroll(fx, fy float32, phase, mods int) int {
	ctx.SetScrollPhase(phase)
	r := ctx.ScrollPx(ctx.touch.AnchorX, ctx.touch.AnchorY, -fx, fy, mods|FromTouch)
	ctx.SetScrollPhase(ScrollWheel)

	return r
}

// TouchHandler receives individual contacts instead of synthesized pointer gestures.
type TouchHandler interface {
	Touch(e *InputEvent, id, phase int) int
}

func (ctx *Context) touchRaw(c *touchContact, phase, mods int) int {
	if c.raw == nil {
		return 0
	}

	return ctx.inputEntry(func() int {
		n := c.raw
		if phase == TouchDown && ctx.Focus != n {
			ctx.EndEdit(true)
			if n.Ctx() != ctx {
				return 0
			}
			ctx.Focus = n
		}
		e := ctx.makeEvent(n, IRound(c.x), IRound(c.y), mods|FromTouch)

		return n.Widget.(TouchHandler).Touch(&e, c.id, phase)
	})
}

// touchPresses reports whether the contact should act as a pointer immediately.
func (ctx *Context) touchPresses(n *Base, x int) bool {
	if ctx.Modal != nil {
		return true // a tool runs (the eyedropper): the finger is its pointer
	}
	if n == nil || !n.Enabled() {
		return false
	}
	if n.Has(CapPointerGrab | CapCanvas) {
		// a page or an embedded UI scrolls, unless it asked; the strip at
		// its right edge is its scrollbar
		return n.Meta.Flags&ClsDrags != 0 || x >= n.X+n.W-Unit()
	}

	return n.Meta.Flags&ClsDrags != 0
}

func (ctx *Context) touchBeginLead(i int, at time.Duration, mods int) int {
	t := &ctx.touch
	c := &t.C[i]
	x, y := IRound(c.x), IRound(c.y)

	c.role = contactLead
	t.Lead = i
	t.DownX, t.LastX = c.x, c.x
	t.DownY, t.LastY = c.y, c.y
	t.AnchorX, t.AnchorY = x, y

	vtClear(&t.VT)
	vtAdd(&t.VT, at, c.x, c.y)

	if t.FlingT0 > 0 { // caught: the finger holds the content, it clicks nothing
		t.FlingT0 = 0
		t.State = TouchScroll

		return 1
	}
	if ctx.touchPresses(ctx.hitAll(x, y), x) {
		t.State = TouchPress
		ctx.Motion(x, y, mods|FromTouch)
		ctx.Press(x, y, mods|FromTouch|Button1)
		if ctx.touchEditor() != nil {
			ctx.showSelection()
			t.LongPressAt = ctx.Now() + longPress
			ctx.armTimer()
		}

		return 1
	}
	t.State = TouchTap // the kit hears of it once it is known which
	t.LongPressAt = ctx.Now() + longPress
	ctx.armTimer()

	return 0
}

func touchPairMetrics(t *touch) (cx, cy, dist, angle float32) {
	a := &t.C[t.Pair[0]]
	b := &t.C[t.Pair[1]]
	cx = 0.5 * (a.x + b.x)
	cy = 0.5 * (a.y + b.y)
	dx, dy := float64(b.x-a.x), float64(b.y-a.y)
	dist = float32(math.Hypot(dx, dy))
	angle = float32(math.Atan2(dy, dx))

	return cx, cy, dist, angle
}

// touchBeginPinch turns a second contact into a two-finger gesture.
func (ctx *Context) touchBeginPinch(i, mods int) int {
	t := &ctx.touch
	first := t.Lead
	was := t.State
	r := 0
	if was == TouchPress {
		ctx.hideSelection()
		r = ctx.cancelPointer(mods | FromTouch)
		ctx.touchLeave()
	}

	t.C[first].role = contactPair
	t.C[i].role = contactPair
	t.Pair[0] = first
	t.Pair[1] = i
	t.Lead = -1
	t.State = TouchPinch
	t.Moved = 0
	t.LongPressAt = 0

	cx, cy, dist, angle := touchPairMetrics(t)
	t.Dist, t.Angle = dist, angle
	// from the centre now, also mid scroll: the point it followed is not
	// where the centre is
	t.LastX, t.LastY = cx, cy
	if was != TouchScroll {
		t.AnchorX, t.AnchorY = IRound(cx), IRound(cy)
	}
	t.PinchTarget = ctx.gestureTarget(IRound(cx), IRound(cy))

	return r | 1
}

func (ctx *Context) touchPinchUpdate(mods int) int {
	t := &ctx.touch
	cx, cy, dist, angle := touchPairMetrics(t)
	fx := cx - t.LastX
	fy := cy - t.LastY
	magnify := float32(0)
	if t.Dist > 1 {
		magnify = dist/t.Dist - 1
	}

	turn := angle - t.Angle
	for turn > float32(math.Pi) {
		turn -= 2 * float32(math.Pi)
	}

	for turn < -float32(math.Pi) {
		turn += 2 * float32(math.Pi)
	}
	// y points down: a counter-clockwise turn lowers the angle
	degrees := -turn * (180 / float32(math.Pi))
	t.LastX, t.LastY = cx, cy
	t.Dist, t.Angle = dist, angle
	t.Moved = 0
	r := 0
	if fx != 0 || fy != 0 {
		r |= ctx.touchScroll(fx, fy, ScrollDrag, mods)
	}
	x, y := IRound(cx), IRound(cy)
	target := t.PinchTarget
	if target == nil {
		target = ctx.gestureTarget(x, y)
	}
	if FAbs(magnify) > touchMinMagnify {
		r |= ctx.inputEntry(func() int {
			return ctx.inGesture(target, x, y, GestureMagnify, magnify, mods|FromTouch)
		})
	}
	if FAbs(degrees) > touchMinDegrees {
		r |= ctx.inputEntry(func() int {
			return ctx.inGesture(target, x, y, GestureRotate, degrees, mods|FromTouch)
		})
	}

	return r
}

// touchFlingStart continues scrolling at the velocity measured on release.
func (ctx *Context) touchFlingStart(at time.Duration) {
	t := &ctx.touch
	vx, vy, ok := vtVelocity(&t.VT, at)
	if !ok {
		return // it rested before lifting
	}

	scale := settingsNow().scale
	fx, activeX := flingStart(vx, scale)
	fy, activeY := flingStart(vy, scale)
	if !activeX && !activeY {
		return
	}

	if !activeX {
		fx = fling{Duration: time.Millisecond}
	}
	if !activeY {
		fy = fling{Duration: time.Millisecond}
	}
	t.FlingX, t.FlingY = fx, fy
	t.FlingDoneX, t.FlingDoneY = 0, 0
	t.FlingT0 = ctx.Now()
	ctx.Request() // the frames that step it (Animating)
}

func (ctx *Context) touchLeadMove(c *touchContact, at time.Duration, mods int) int {
	t := &ctx.touch
	m := mods | FromTouch

	switch t.State {
	case TouchSelection:
		return ctx.moveSelection(c)
	case TouchPress:
		if !ctx.Dragging && ctx.touchEditor() != nil {
			dx, dy := c.x-t.DownX, c.y-t.DownY
			slop := touchSlopDP * ctx.Scale()
			if dx*dx+dy*dy <= slop*slop {
				return 0
			}
		}
		t.LongPressAt = 0

		return ctx.Motion(IRound(c.x), IRound(c.y), m|Button1)
	case TouchTap:
		dx := c.x - t.DownX
		dy := c.y - t.DownY
		slop := float32(touchSlopDP) * settingsNow().scale
		vtAdd(&t.VT, at, c.x, c.y)
		if dx*dx+dy*dy <= slop*slop {
			return 0
		}
		// not a click: a scroll, from just past the slop
		t.State = TouchScroll
		t.LongPressAt = 0
		t.LastX = t.DownX
		if FAbs(dx) > slop {
			t.LastX += copysignf(slop, dx)
		}
		t.LastY = t.DownY
		if FAbs(dy) > slop {
			t.LastY += copysignf(slop, dy)
		}
	case TouchScroll:
		vtAdd(&t.VT, at, c.x, c.y)
	default:
		return 0
	}
	fx := c.x - t.LastX
	fy := c.y - t.LastY
	t.LastX, t.LastY = c.x, c.y
	if fx != 0 || fy != 0 {
		return ctx.touchScroll(fx, fy, ScrollDrag, mods)
	}

	return 0
}

func copysignf(v, sign float32) float32 {
	return float32(math.Copysign(float64(v), float64(sign)))
}

func (ctx *Context) touchLeadEnd(c *touchContact, phase int, at time.Duration, mods int) int {
	t := &ctx.touch
	m := mods | FromTouch
	x, y := IRound(c.x), IRound(c.y)
	up := phase == TouchUp
	r := 0

	switch t.State {
	case TouchSelection:
		ctx.endSelection(c, up)
		r = 1
	case TouchTap:
		if up { // lifted in place: the click
			ctx.Motion(x, y, m)
			ctx.Press(x, y, m|Button1)
			ctx.Release(x, y, m)
			ctx.touchLeave()
			r = 1
		}
	case TouchPress:
		if n := t.selection.owner; n != nil {
			Invalidate(n)
		}
		if up {
			r = ctx.Release(x, y, m)
		} else {
			ctx.hideSelection()
			r = ctx.cancelPointer(m)
		}
		ctx.touchLeave()
	case TouchScroll:
		r = ctx.touchScroll(0, 0, ScrollEnd, mods) // a list lets go of a stretch
		if up {
			vtAdd(&t.VT, at, c.x, c.y)
			ctx.touchFlingStart(at)
		}
	default: // TouchSpent: a long press opened its menu
	}
	t.Lead = -1
	t.LongPressAt = 0

	return r
}

func (ctx *Context) touchPairEnd(i, phase, mods int) int {
	t := &ctx.touch
	bit := uint(2)
	if i == t.Pair[0] {
		bit = 1
	}
	r := 0
	if phase == TouchUp && t.Moved&bit != 0 {
		r |= ctx.touchPinchUpdate(mods) // the move it held
	}
	r |= ctx.touchScroll(0, 0, ScrollEnd, mods)
	other := t.Pair[0]
	if other == i {
		other = t.Pair[1]
	}
	t.C[other].role = contactIdle
	t.Pair[0], t.Pair[1] = -1, -1
	t.PinchTarget = nil
	t.State = TouchSpent

	return r
}

func (ctx *Context) touchContactDown(id int, x, y float32, at time.Duration, mods int) int {
	t := &ctx.touch

	i := 0
	for i < len(t.C) && t.C[i].role != contactFree {
		i++
	}
	if i == len(t.C) {
		t.C = append(t.C, touchContact{})
	}
	c := &t.C[i]
	c.id = id
	c.x, c.y = x, y
	c.raw = nil
	c.role = contactIdle
	if t.State == TouchIdle && ctx.beginSelection(i) {
		return 1
	}
	if ctx.Modal == nil && len(ctx.Popups) == 0 { // menus and tools take every finger as the pointer's
		hit := ctx.hitAll(IRound(x), IRound(y))
		if hit != nil && hit.Enabled() {
			if _, ok := hit.Widget.(TouchHandler); ok {
				c.role = contactRaw
				c.raw = hit

				return ctx.touchRaw(c, TouchDown, mods)
			}
		}
	}

	switch t.State {
	case TouchIdle:
		return ctx.touchBeginLead(i, at, mods)
	case TouchTap, TouchPress, TouchScroll:
		return ctx.touchBeginPinch(i, mods)
	default:
		return 0 // a third finger, or one after a gesture: followed, unused
	}
}

func (ctx *Context) touchContactUpdate(i, phase int, at time.Duration, mods int) int {
	t := &ctx.touch

	c := &t.C[i]
	switch c.role {
	case contactRaw:
		return ctx.touchRaw(c, phase, mods)
	case contactLead:
		if phase == TouchMove {
			return ctx.touchLeadMove(c, at, mods)
		}

		return ctx.touchLeadEnd(c, phase, at, mods)
	case contactPair:
		if phase != TouchMove {
			return ctx.touchPairEnd(i, phase, mods)
		}
		bit := uint(2)
		if i == t.Pair[0] {
			bit = 1
		}
		again := t.Moved&bit != 0
		t.Moved |= bit
		if again || t.Moved == 3 {
			return ctx.touchPinchUpdate(mods)
		}

		return 0
	default:
		return 0
	}
}

// The pointer becomes available again after the last gesture contact ends.
func (t *touch) contactFree(i int) {
	t.C[i].role = contactFree

	t.C[i].raw = nil
	for k := range t.C {
		role := t.C[k].role
		if role != contactFree && role != contactRaw {
			return
		}
	}
	t.State = TouchIdle
	t.Lead = -1
}

// Touch handles one contact in window pixels with a monotonic timestamp.
func (ctx *Context) Touch(id, phase int, x, y float32, at time.Duration, mods int) int {
	if ctx == nil || ctx.touch.cancelling || phase < TouchDown || phase > TouchCancel {
		return 0
	}
	t := &ctx.touch
	if at <= 0 {
		at = ctx.Now()
	}
	mods &= Shift | Ctrl | Alt // buttons and FromTouch are the kit's to set
	i := t.find(id)
	if phase == TouchDown {
		r := 0
		if i >= 0 { // its lift was lost: what it did is not kept
			r = ctx.touchContactUpdate(i, TouchCancel, at, mods)
			t.contactFree(i)
		}

		return ctx.touchContactDown(id, x, y, at, mods) | r
	}
	if i < 0 {
		return 0
	}
	c := &t.C[i]
	if phase != TouchCancel { // a cancel has no place of its own
		c.x, c.y = x, y
	}
	r := ctx.touchContactUpdate(i, phase, at, mods)
	if phase != TouchMove {
		t.contactFree(i)
	}

	return r
}

// CancelTouches cancels every active contact.
func (ctx *Context) CancelTouches() {
	ctx.touchCancelAll()
}

func (ctx *Context) touchCancelAll() {
	ctx.hideSelection()
	t := &ctx.touch
	if t.cancelling {
		return
	}
	t.cancelling = true
	defer func() { t.cancelling = false }()
	down := false

	for i := range t.C {
		c := &t.C[i]
		switch {
		case c.role == contactRaw:
			ctx.touchRaw(c, TouchCancel, 0)
			c.role = contactIdle
			c.raw = nil
		case c.role == contactLead:
			ctx.touchLeadEnd(c, TouchCancel, 0, 0)
			c.role = contactIdle
		case c.role == contactPair && t.State == TouchPinch:
			ctx.touchPairEnd(i, TouchCancel, 0)
			c.role = contactIdle
		}
		down = down || c.role != contactFree
	}
	// the fingers still down are followed until they lift
	if down {
		t.State = TouchSpent
	} else {
		t.State = TouchIdle
	}
}

func (ctx *Context) touchEditor() DoublePresser {
	n := ctx.Grab
	if n == nil || n != ctx.Focus || !n.Has(CapTextInput|CapMultilineInput) || n.Has(CapNoIme) {
		return nil
	}
	if editor, ok := n.Widget.(SelectionEditor); !ok || !editor.SelectingText() {
		return nil
	}
	editor, _ := n.Widget.(DoublePresser)

	return editor
}

// touchDue returns the deadline for a held finger's long press.
func (ctx *Context) touchDue() time.Duration {
	if ctx.touch.State == TouchTap || ctx.touch.State == TouchPress {
		return ctx.touch.LongPressAt
	}

	return 0
}

// touchTick selects a word in an editor or opens the tap target's context menu.
func (ctx *Context) touchTick() {
	t := &ctx.touch
	if ctx.touchDue() <= 0 || ctx.wakeLimit() < t.LongPressAt {
		return
	}
	t.LongPressAt = 0
	x, y := IRound(t.DownX), IRound(t.DownY)
	if t.State == TouchPress {
		if editor := ctx.touchEditor(); editor != nil {
			t.selection.held = true
			ctx.inputEntry(func() int {
				e := ctx.makeEvent(ctx.Grab, x, y, FromTouch|Button1)
				e.Button = 1

				return editor.Dbl(&e)
			})
		}

		return
	}
	if ctx.ContextMenu(x, y, FromTouch) != 0 {
		ctx.Button(x, y, 3, true, FromTouch)
		t.State = TouchSpent
	}
}

// touchFrame advances long presses and inertial scrolling.
func (ctx *Context) touchFrame() {
	t := &ctx.touch
	ctx.touchTick() // hosts without timers: the long press comes with a render
	if t.FlingT0 <= 0 {
		return
	}
	elapsed := ctx.Now() - t.FlingT0
	x, doneX := flingAt(&t.FlingX, elapsed)
	y, doneY := flingAt(&t.FlingY, elapsed)
	ctx.touchScroll(x-t.FlingDoneX, y-t.FlingDoneY, ScrollFling, 0)
	t.FlingDoneX = x
	t.FlingDoneY = y
	if doneX && doneY {
		t.FlingT0 = 0
	}
}

func (ctx *Context) touchAnimating() bool {
	return ctx.touch.FlingT0 > 0
}

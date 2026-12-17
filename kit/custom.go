// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"
	"slices"
	"sync"
)

// Custom event kinds (BK_CUSTOM_*).
const (
	CustomPress = 1 + iota // button: 1 left, 2 middle, 3 right
	CustomRelease
	CustomMotion
	CustomLeave // the pointer left the node (not sent while grabbed)
	CustomWheel // wheel_x, wheel_y
	CustomKey   // keysym and/or text
	CustomKeyUp // keysym
	CustomFocus // keyboard focus gained
	CustomBlur  // keyboard focus lost
	CustomTouch // one contact (TouchModeRaw): touch_id, touch_phase, x, y
	CustomMagnify
	CustomRotate
)

// Touch modes determine how a custom widget receives finger input.
const (
	TouchModeScroll = iota // tap clicks, drag scrolls (the default)
	TouchModePointer
	TouchModeRaw
)

// CustomEvent is BKCustomEvent.
type CustomEvent struct {
	Type       int
	X, Y       float32 // pointer, relative to the node
	Button     int     // Press / Release
	Mods       int     // Shift | Ctrl | Alt (| Button* on pointer events)
	Clicks     int     // Press: 2 for a double click
	WheelX     float32 // notches; > 0: scroll right
	WheelY     float32 // notches; > 0: scroll up
	Text       string  // Key: UTF-8 text the key typed ("" for none)
	Keysym     string  // Key / KeyUp: X11 keysym name ("" for none)
	TouchID    int     // Touch: the host's id of the contact
	TouchPhase int     // Touch: TouchDown / Move / Up / Cancel
	Magnify    float32 // Magnify: scale change since the last one
	Rotate     float32 // Rotate: degrees since the last one, > 0 counter-clockwise
}

type customTarget interface {
	customState() *CustomState
	HandleCustomEvent(*CustomEvent) int
	RunCustomFrame()
	TouchMode() int
}

// CustomState connects a host-drawn widget to context events and the frame timer.
type CustomState struct {
	node      *Base
	target    customTarget
	wantFrame bool    // frame at the next render
	wakeAt    float64 // frame due at this time (0 = none)
	framed    bool    // frame ran at least once
	lastW     int
	lastH     int
}

// Registered reports whether this widget can still receive frames and input.
func (c *CustomState) Registered() bool {
	return c.node != nil
}

// ResetFrame forces a first frame for new content at the next render.
func (c *CustomState) ResetFrame() {
	c.framed = false
}

// Unregister stops frame delivery when the widget is destroyed.
func (c *CustomState) Unregister() {
	customsMu.Lock()
	for i, p := range customs {
		if p == c {
			copy(customs[i:], customs[i+1:])
			customs[len(customs)-1] = nil // drop the freed node's pointer
			customs = customs[:len(customs)-1]
			break
		}
	}
	customsMu.Unlock()
	*c = CustomState{}
}

// RequestFrame schedules a frame after ms milliseconds, or immediately for nonpositive delays.
func (c *CustomState) RequestFrame(ms int) {
	if c.node == nil {
		return
	}
	ctx := c.node.Ctx()
	if ms <= 0 {
		c.wantFrame = true
		if ctx != nil && ctx.inCustomFrame == 0 {
			ctx.Request()
		}

		return
	}
	at := NowSeconds() + float64(ms)/1000
	if c.wakeAt == 0 || at < c.wakeAt {
		c.wakeAt = at
	}
	if ctx != nil {
		ctx.armTimer()
	}
}

func (c *CustomState) customState() *CustomState {
	return c
}

func (c *CustomState) attachTo(n *Base) {
	target, ok := n.Widget.(customTarget)
	if !ok || target.customState() != c {
		return
	}
	c.node = n
	c.target = target
	customsMu.Lock()
	customs = append([]*CustomState{c}, customs...)
	customsMu.Unlock()
}

// customs is g_customs: every custom node, any context.
var (
	customsMu sync.Mutex
	customs   []*CustomState
)

// ownCustoms preserves registry order without reading nodes owned by other goroutines.
func (ctx *Context) ownCustoms() []*CustomState {
	all := customsSnapshot()
	if len(all) == 0 {
		return nil
	}
	mine := map[*CustomState]bool{}
	var walk func(n *Base)
	walk = func(n *Base) {
		if n == nil {
			return
		}
		if c := customOf(n); c != nil {
			mine[c] = true
		}

		for _, k := range n.Kids {
			walk(k)
		}
	}
	walk(ctx.Root)
	walk(ctx.Header)

	for _, p := range ctx.Popups {
		walk(p)
	}

	own := all[:0]
	for _, c := range all {
		if mine[c] {
			own = append(own, c)
		}
	}

	return own
}

func customsSnapshot() []*CustomState {
	customsMu.Lock()
	defer customsMu.Unlock()

	return append([]*CustomState(nil), customs...)
}

// customOf returns the live custom widget's data.
func customOf(n *Base) *CustomState {
	if n == nil {
		return nil
	}
	target, ok := n.Widget.(customTarget)
	if !ok || !target.customState().Registered() {
		return nil
	}

	return target.customState()
}

// DispatchCustomEvent is bk_custom_event: fills x, y relative to the node.
func DispatchCustomEvent(n *Base, e *CustomEvent, wx, wy int) int {
	c := customOf(n)
	if c == nil {
		return 0
	}
	e.X = float32(wx - n.X)
	e.Y = float32(wy - n.Y)

	return c.target.HandleCustomEvent(e)
}

// CustomTakeFocus sends a focus event when a press moves focus to this widget.
func CustomTakeFocus(n *Base) {
	ctx := n.Ctx()
	if ctx == nil || ctx.Focus == n {
		return
	}
	// inPress already ended the previous focus's edit
	ctx.Focus = n
	ce := CustomEvent{Type: CustomFocus}
	DispatchCustomEvent(n, &ce, n.X, n.Y)
}

// customLive is live: in this context's tree (or a popup), visible, not empty.
func customLive(n *Base, ctx *Context) bool {
	if n.W <= 0 || n.H <= 0 || n.Ctx() != ctx {
		return false
	}

	for p := range n.Lineage() {
		if !p.Visible() || (p.Meta.Flags&ClsCollapsible != 0 && p != n && collapsed(p)) {
			return false
		}
	}

	return true
}

// armTimer is bk_ctx_arm_timer: the context's one frame timer.
func (ctx *Context) armTimer() {
	due := imageNextDue(ctx)
	if editing := ctx.Focus; editing != nil && activeEdit(editing) != nil && activeEdit(editing).blinkT0 > 0 {
		if t := activeEdit(editing).TeNextToggle(); due == 0 || t < due {
			due = t // the caret's next blink
		}
	}

	for _, c := range ctx.ownCustoms() {
		if c.wakeAt > 0 && c.node.Ctx() == ctx && (due == 0 || c.wakeAt < due) {
			due = c.wakeAt
		}
	}
	if press := ctx.touchDue(); press > 0 && (due == 0 || press < due) {
		due = press // a finger held still: its long press
	}
	if due == 0 || !ctx.Host.CanSchedule() {
		ctx.customTimerDue = due

		return
	}
	if ctx.customTimerDue > 0 && ctx.customTimerDue <= due && ctx.customTimerDue > NowSeconds() {
		return // an earlier timer is pending: it re-arms for this one
	}
	ctx.customTimerDue = due
	ms := max(int(math.Ceil((due-NowSeconds())*1000)), 0)
	ctx.Host.After(ms, ctx.customTimer)
}

// customTimer is bk_custom_timer: the host's BK_TIMER_CUSTOM fired.
func (ctx *Context) customTimer() {
	ctx.customTimerDue = 0
	ctx.touchTick()
	redraw := tickImages(ctx)

	now := NowSeconds() + 0.002
	for _, c := range ctx.ownCustoms() {
		if c.wakeAt > 0 && c.wakeAt <= now && c.node.Ctx() == ctx {
			c.wakeAt = 0
			c.wantFrame = true
			redraw = true
		}
	}
	if ctx.Focus != nil && activeEdit(ctx.Focus) != nil { // the caret blinks
		Invalidate(ctx.Focus)
		redraw = true
	}
	ctx.armTimer()
	if redraw {
		ctx.Request()
	}
}

// customFrames is bk_custom_frames: BK_render's frame callbacks.
func (ctx *Context) customFrames() {
	now := NowSeconds() + 0.002

	ctx.inCustomFrame++
	for _, c := range ctx.ownCustoms() {
		if !customRegistered(c) {
			continue // freed by an earlier Frame callback
		}
		n := c.node
		if !customLive(n, ctx) {
			continue
		}
		if c.wakeAt > 0 && c.wakeAt <= now {
			c.wakeAt = 0
			c.wantFrame = true
		}
		if !c.wantFrame && c.framed && c.lastW == n.W && c.lastH == n.H {
			continue
		}
		c.wantFrame = false
		c.framed = true
		c.lastW, c.lastH = n.W, n.H
		c.target.RunCustomFrame()
	}
	ctx.inCustomFrame--
}

// customRegistered reports whether c is still in the registry.
func customRegistered(c *CustomState) bool {
	return slices.Contains(customsSnapshot(), c)
}

// customAnimating is bk_custom_animating.
func customAnimating(ctx *Context) bool {
	for _, c := range ctx.ownCustoms() {
		if c.wantFrame && customLive(c.node, ctx) {
			return true
		}
	}

	return false
}

// customTouchMode is bk_custom_touch_mode.
func customTouchMode(n *Base) int {
	c := customOf(n)
	if c == nil {
		return TouchModeScroll
	}

	return c.target.TouchMode()
}

// customTouch is bk_custom_touch: one contact of a raw node.
func customTouch(n *Base, id, phase, x, y, mods int) int {
	if phase == TouchDown {
		ctx := n.Ctx()
		if ctx != nil && ctx.Focus != n { // as a click does (custom_press)
			ctx.EndEdit(true)
			CustomTakeFocus(n)
		}
	}
	ce := CustomEvent{Type: CustomTouch, Mods: mods, TouchID: id, TouchPhase: phase}

	return DispatchCustomEvent(n, &ce, x, y)
}

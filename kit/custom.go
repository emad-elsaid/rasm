// Custom nodes ("custom"): drawing and input implemented by the host
// through CustomClass callbacks. Used to embed other UI systems, e.g.
// Dear ImGui. Faithful port of upstream kit/intern/kit_custom.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"sync"

	"math"

	"github.com/emad-elsaid/bui-go/gpu"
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

// Touch modes (BK_TOUCH_MODE_*): what a finger that lands on a custom
// node does.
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

// CustomClass is BKCustomClass: every callback optional.
type CustomClass struct {
	// Event returns 1 when it used the event (keys it ignores reach the
	// kit's shortcuts).
	Event func(data any, n *Node, e *CustomEvent) int
	Frame func(data any, n *Node)
	// Draw's rect is node x, y, w, h in raster pixels; the raster's clip
	// is already set.
	Draw func(data any, n *Node, r *gpu.Raster, rect [4]int)
	Free func(data any, n *Node) // the node is being freed
	// natural size (0: 8 x 8 widget units)
	NaturalW, NaturalH int
}

// customData is BKCustom.
type customData struct {
	cls       CustomClass
	data      any
	node      *Node
	wantFrame bool    // frame at the next render
	wakeAt    float64 // frame due at this time (0 = none)
	framed    bool    // frame ran at least once
	lastW     int
	lastH     int
	touchMode int // TouchMode*
}

// customs is g_customs: every custom node, any context.
var (
	customsMu sync.Mutex
	customs   []*customData
)

func customsSnapshot() []*customData {
	customsMu.Lock()
	defer customsMu.Unlock()
	return append([]*customData(nil), customs...)
}

// customOf is cust(): the class-specific data of a custom node.
func customOf(n *Node) *customData {
	if n == nil || !SameClass(n, customClass) {
		return nil
	}
	c, _ := n.Ext.(*customData)
	return c
}

func customInit(n *Node) {
	c := &customData{node: n}
	customsMu.Lock()
	customs = append([]*customData{c}, customs...)
	customsMu.Unlock()
	n.Ext = c
}

func customFree(n *Node) {
	c := customOf(n)
	if c == nil {
		return
	}
	if c.cls.Free != nil {
		c.cls.Free(c.data, n)
	}
	customsMu.Lock()
	for i, p := range customs {
		if p == c {
			customs = append(customs[:i], customs[i+1:]...)
			break
		}
	}
	customsMu.Unlock()
	n.Ext = nil
}

// customMeasure is custom_measure.
func (rd *Renderer) customMeasure(n *Node) (int, int) {
	c := customOf(n)
	w, h := 8*Unit(), 8*Unit()
	if c != nil {
		if c.cls.NaturalW > 0 {
			w = c.cls.NaturalW
		}
		if c.cls.NaturalH > 0 {
			h = c.cls.NaturalH
		}
	}
	return w, h
}

// customDraw is custom_draw.
func (rd *Renderer) customDraw(n *Node) {
	c := customOf(n)
	if c == nil || c.cls.Draw == nil || rd.R == nil {
		return
	}
	rect := [4]int{n.X, n.Y, n.W, n.H}
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	if rd.Clip[2] > rd.Clip[0] && rd.Clip[3] > rd.Clip[1] {
		c.cls.Draw(c.data, n, rd.R, rect)
	}
	rd.ClipPop()
}

// customEvent is bk_custom_event: fills x, y relative to the node.
func customEvent(n *Node, e *CustomEvent, wx, wy int) int {
	c := customOf(n)
	if c == nil || c.cls.Event == nil {
		return 0
	}
	e.X = float32(wx - n.X)
	e.Y = float32(wy - n.Y)
	return c.cls.Event(c.data, n, e)
}

// customPointer is pointer().
func customPointer(n *Node, typ, button int, e *InputEvent, clicks int) int {
	ce := CustomEvent{Type: typ, Button: button, Mods: e.Mods, Clicks: clicks}
	return customEvent(n, &ce, e.X, e.Y)
}

// customTakeFocus is take_focus.
func customTakeFocus(n *Node) {
	ctx := n.Ctx()
	if ctx == nil || ctx.Focus == n {
		return
	}
	// inPress already ended the previous focus's edit
	ctx.Focus = n
	ce := CustomEvent{Type: CustomFocus}
	customEvent(n, &ce, n.X, n.Y)
}

// customPressButton is press_button.
func customPressButton(n *Node) int {
	if ctx := n.Ctx(); ctx != nil && ctx.PressButton > 0 {
		return ctx.PressButton
	}
	return 1
}

func customPress(n *Node, e *InputEvent) int {
	customTakeFocus(n)
	customPointer(n, CustomPress, customPressButton(n), e, 1)
	return 1
}

func customDbl(n *Node, e *InputEvent) int {
	customTakeFocus(n)
	customPointer(n, CustomPress, customPressButton(n), e, 2)
	return 1
}

func customRelease(n *Node, e *InputEvent) int {
	customPointer(n, CustomRelease, customPressButton(n), e, 0)
	return 1
}

func customMove(n *Node, e *InputEvent) int {
	customPointer(n, CustomMotion, 0, e, 0)
	return 0
}

func customLeave(n *Node) int {
	if ctx := n.Ctx(); ctx != nil && ctx.Grab == n {
		return 0 // still grabbed: motion keeps coming
	}
	ce := CustomEvent{Type: CustomLeave}
	customEvent(n, &ce, n.X-100000, n.Y-100000)
	return 0
}

func customKey(n *Node, e *InputEvent) int {
	ce := CustomEvent{Type: CustomKey, Mods: e.Mods, Text: e.Text, Keysym: e.Keysym}
	return customEvent(n, &ce, e.X, e.Y)
}

func customWheel(n *Node, e *InputEvent) int {
	ce := CustomEvent{Type: CustomWheel, Mods: e.Mods}
	if e.WheelX != 0 || e.WheelY != 0 {
		ce.WheelX = e.WheelX
		ce.WheelY = e.WheelY
	} else {
		ce.WheelY = float32(e.Delta)
	}
	customEvent(n, &ce, e.X, e.Y)
	return 1 // never scroll the region under an embedded UI
}

func customGesture(n *Node, e *InputEvent, kind int, amount float32) int {
	ce := CustomEvent{Type: CustomRotate, Mods: e.Mods}
	if kind == GestureMagnify {
		ce.Type = CustomMagnify
		ce.Magnify = amount
	} else {
		ce.Rotate = amount
	}
	customEvent(n, &ce, e.X, e.Y)
	return 1 // as the wheel: nothing under an embedded UI zooms
}

func customFinishEdit(n *Node, confirm bool) {
	ce := CustomEvent{Type: CustomBlur}
	customEvent(n, &ce, n.X, n.Y)
}

func customCursorAt(n *Node, x, y int) int {
	if n.CursorOverride > 0 {
		return n.CursorOverride - 1
	}
	return CursorDefault
}

// customBehaviour is the embedded-UI class.
type customBehaviour struct{}

func (customBehaviour) ClassName() string { return "custom" }
func (customBehaviour) Init(n *Node)      { customInit(n) }
func (customBehaviour) Free(n *Node)      { customFree(n) }
func (customBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.customMeasure(n)
}
func (customBehaviour) Draw(rd *Renderer, n *Node)         { rd.customDraw(n) }
func (customBehaviour) Press(n *Node, e *InputEvent) int   { return customPress(n, e) }
func (customBehaviour) Dbl(n *Node, e *InputEvent) int     { return customDbl(n, e) }
func (customBehaviour) Release(n *Node, e *InputEvent) int { return customRelease(n, e) }
func (customBehaviour) Move(n *Node, e *InputEvent) int    { return customMove(n, e) }
func (customBehaviour) Leave(n *Node) int                  { return customLeave(n) }
func (customBehaviour) Key(n *Node, e *InputEvent) int     { return customKey(n, e) }
func (customBehaviour) Wheel(n *Node, e *InputEvent) int   { return customWheel(n, e) }
func (customBehaviour) Gesture(n *Node, e *InputEvent, kind int, amount float32) int {
	return customGesture(n, e, kind, amount)
}
func (customBehaviour) CursorAt(n *Node, x, y int) int { return customCursorAt(n, x, y) }
func (customBehaviour) FinishEdit(n *Node, confirm bool) {
	customFinishEdit(n, confirm)
}

var customClass *Class

func init() {
	customClass = NewClass(customBehaviour{}, ClassMeta{
		Flags: ClsInteractive | ClsButtons,
	})
	RegisterClass(customClass)
}

// -- frames ------------------------------------------------------------

// customLive is live: in this context's tree (or a popup), visible, not empty.
func customLive(n *Node, ctx *Context) bool {
	if n.W <= 0 || n.H <= 0 || n.Ctx() != ctx {
		return false
	}
	for p := n; p != nil; p = p.Parent {
		if !p.Visible() || (p.Class.Flags&ClsCollapsible != 0 && p != n && p.Flags&NFCollapsed != 0) {
			return false
		}
	}
	return true
}

// imageNextDue is bk_image_next_due: animated images' next frame. The
// animated image player is synchronous upstream here, so nothing is due.
func imageNextDue(ctx *Context) float64 {
	if !AnimationsEnabled() { // nothing plays: no clock read
		return 0
	}
	imageMu.Lock()
	defer imageMu.Unlock()
	due := 0.0
	for _, s := range imageCache.sources {
		if s.anim == nil || s.animFrame == nil || s.animDue <= 0 {
			continue
		}
		w, ok := s.waiters[ctx]
		if !ok || w.gen+1 < imageCache.gen {
			continue // this context does not show it
		}
		if due == 0 || s.animDue < due {
			due = s.animDue
		}
	}
	return due
}

// armTimer is bk_ctx_arm_timer: the context's one frame timer.
func (ctx *Context) armTimer() {
	due := imageNextDue(ctx)
	if editing := ctx.Focus; editing != nil && editing.Edit != nil && editing.Edit.blinkT0 > 0 {
		if t := editing.Edit.TeNextToggle(); due == 0 || t < due {
			due = t // the caret's next blink
		}
	}
	for _, c := range customsSnapshot() {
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
	ms := int(math.Ceil((due - NowSeconds()) * 1000))
	if ms < 0 {
		ms = 0
	}
	ctx.Host.After(ms, ctx.customTimer)
}

// customTimer is bk_custom_timer: the host's BK_TIMER_CUSTOM fired.
func (ctx *Context) customTimer() {
	ctx.customTimerDue = 0
	ctx.touchTick()    // a long press that is due
	any := ImageTick() // animated images whose frame is due
	now := NowSeconds() + 0.002
	for _, c := range customsSnapshot() {
		if c.wakeAt > 0 && c.wakeAt <= now && c.node.Ctx() == ctx {
			c.wakeAt = 0
			c.wantFrame = true
			any = true
		}
	}
	if ctx.Focus != nil && ctx.Focus.Edit != nil { // the caret blinks
		Invalidate(ctx.Focus)
		any = true
	}
	ctx.armTimer()
	if any {
		ctx.Request()
	}
}

// customFrames is bk_custom_frames: BK_render's frame callbacks.
func (ctx *Context) customFrames() {
	now := NowSeconds() + 0.002
	ctx.inCustomFrame++
	snapshot := append([]*customData(nil), customs...)
	for _, c := range snapshot {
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
		if c.cls.Frame != nil {
			c.cls.Frame(c.data, n)
		} else {
			Invalidate(n)
		}
	}
	ctx.inCustomFrame--
}

// customRegistered reports whether c is still in the registry.
func customRegistered(c *customData) bool {
	for _, x := range customsSnapshot() {
		if x == c {
			return true
		}
	}
	return false
}

// customAnimating is bk_custom_animating.
func customAnimating(ctx *Context) bool {
	for _, c := range customsSnapshot() {
		if c.wantFrame && customLive(c.node, ctx) {
			return true
		}
	}
	return false
}

// -- public API --------------------------------------------------------

// CustomSet is BK_custom_set: attaches the callbacks (copied) and data.
func CustomSet(n *Node, cls *CustomClass, data any) bool {
	c := customOf(n)
	if c == nil {
		return false
	}
	c.cls = CustomClass{}
	if cls != nil {
		c.cls = *cls
	}
	c.data = data
	c.framed = false // the first render calls frame
	Relayout(n)
	return true
}

// CustomData is BK_custom_data.
func CustomData(n *Node) any {
	if c := customOf(n); c != nil {
		return c.data
	}
	return nil
}

// CustomRequestFrame is BK_custom_request_frame.
func CustomRequestFrame(n *Node, ms int) {
	c := customOf(n)
	if c == nil {
		return
	}
	ctx := n.Ctx()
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

// CustomSetCursor is BK_custom_set_cursor.
func CustomSetCursor(n *Node, cursor int) {
	if customOf(n) == nil || n.CursorOverride == cursor+1 {
		return
	}
	n.CursorOverride = cursor + 1
	if ctx := n.Ctx(); ctx != nil && (ctx.Hover == n || ctx.Grab == n) {
		ctx.updateCursor()
	}
}

// CustomSetTouch is BK_custom_set_touch.
func CustomSetTouch(n *Node, mode int) {
	if c := customOf(n); c != nil && mode >= TouchModeScroll && mode <= TouchModeRaw {
		c.touchMode = mode
	}
}

// customTouchMode is bk_custom_touch_mode.
func customTouchMode(n *Node) int {
	c := customOf(n)
	// raw contacts need someone to take them
	if c != nil && (c.touchMode != TouchModeRaw || c.cls.Event != nil) {
		return c.touchMode
	}
	return TouchModeScroll
}

// customTouch is bk_custom_touch: one contact of a raw node.
func customTouch(n *Node, id, phase, x, y, mods int) int {
	if phase == TouchDown {
		ctx := n.Ctx()
		if ctx != nil && ctx.Focus != n { // as a click does (custom_press)
			ctx.EndEdit(true)
			customTakeFocus(n)
		}
	}
	ce := CustomEvent{Type: CustomTouch, Mods: mods, TouchID: id, TouchPhase: phase}
	return customEvent(n, &ce, x, y)
}

// CustomHasFocus is BK_custom_has_focus.
func CustomHasFocus(n *Node) bool {
	ctx := n.Ctx()
	return ctx != nil && customOf(n) != nil && ctx.Focus == n
}

// NodeContext is BK_node_context.
func NodeContext(n *Node) *Context {
	if n == nil {
		return nil
	}
	return n.Ctx()
}

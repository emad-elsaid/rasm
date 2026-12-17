// Custom nodes implement host drawing and input (kit/intern/kit_custom.c).
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"
	"slices"
	"sync"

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

// CustomEventHandler handles input; return 1 when the event was used.
type CustomEventHandler interface {
	Event(data any, n *Node, e *CustomEvent) int
}

// CustomFramer optionally updates custom content before drawing.
type CustomFramer interface {
	Frame(data any, n *Node)
}

// CustomDrawer optionally paints into the raster; its clip is already set.
type CustomDrawer interface {
	Draw(data any, n *Node, r *gpu.Raster, rect [4]int)
}

// CustomFreer optionally releases custom data when the node is freed.
type CustomFreer interface {
	Free(data any, n *Node)
}

// CustomContent supplies the natural size; nonpositive dimensions use eight widget units.
type CustomContent interface {
	NaturalSize() (width, height int)
}

// customData is BKCustom.
type customData struct {
	content   CustomContent
	data      any
	node      *Node
	wantFrame bool    // frame at the next render
	wakeAt    float64 // frame due at this time (0 = none)
	framed    bool    // frame ran at least once
	lastW     int
	lastH     int
	touchMode int // TouchMode*
}

// Custom hosts embedded content and forwards widget events to it.
type Custom struct {
	Base
	data customData
}

// WidgetInfo marks the widget as interactive and able to handle extra buttons.
func (*Custom) WidgetInfo() Metadata {
	return Metadata{Name: "custom", Flags: ClsInteractive | ClsButtons}
}

// customs is g_customs: every custom node, any context.
var (
	customsMu sync.Mutex
	customs   []*customData
)

// ownCustoms is the snapshot of the custom nodes in ctx's own trees, in
// registry order. It walks only nodes ctx owns, so contexts on different
// goroutines never read each other's nodes; with no custom nodes it costs
// one lock and no walk.
func (ctx *Context) ownCustoms() []*customData {
	all := customsSnapshot()
	if len(all) == 0 {
		return nil
	}
	mine := map[*customData]bool{}
	var walk func(n *Node)
	walk = func(n *Node) {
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

func customsSnapshot() []*customData {
	customsMu.Lock()
	defer customsMu.Unlock()

	return append([]*customData(nil), customs...)
}

// customOf returns the live custom widget's data.
func customOf(n *Node) *customData {
	if n == nil {
		return nil
	}
	c, _ := n.Widget.(*Custom)
	if c == nil || c.data.node == nil {
		return nil
	}

	return &c.data
}

// Destroy frees the embedded content before unregistering the widget.
func (w *Custom) Destroy() {
	c := &w.data
	if c.node == nil {
		return
	}
	if freer, ok := c.content.(CustomFreer); ok {
		freer.Free(c.data, c.node)
	}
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
	*c = customData{}
}

// Measure is custom_measure.
func (w *Custom) Measure(rd *Renderer) (int, int) {
	n := w.BaseWidget()
	c := customOf(n)
	width, height := 8*rd.Unit(), 8*rd.Unit()
	if c != nil && c.content != nil {
		naturalW, naturalH := c.content.NaturalSize()
		if naturalW > 0 {
			width = naturalW
		}
		if naturalH > 0 {
			height = naturalH
		}
	}

	return width, height
}

// Draw is custom_draw.
func (w *Custom) Draw(rd *Renderer) {
	n := w.BaseWidget()
	c := customOf(n)
	if c == nil || rd.R == nil {
		return
	}
	drawer, ok := c.content.(CustomDrawer)
	if !ok {
		return
	}
	rect := [4]int{n.X, n.Y, n.W, n.H}
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	if rd.Clip[2] > rd.Clip[0] && rd.Clip[3] > rd.Clip[1] {
		drawer.Draw(c.data, n, rd.R, rect)
	}
	rd.ClipPop()
}

// customEvent is bk_custom_event: fills x, y relative to the node.
func customEvent(n *Node, e *CustomEvent, wx, wy int) int {
	c := customOf(n)
	if c == nil {
		return 0
	}
	handler, ok := c.content.(CustomEventHandler)
	if !ok {
		return 0
	}
	e.X = float32(wx - n.X)
	e.Y = float32(wy - n.Y)

	return handler.Event(c.data, n, e)
}

// customPointer is pointer().
func customPointer(n *Node, typ, button int, e *InputEvent, clicks int) {
	ce := CustomEvent{Type: typ, Button: button, Mods: e.Mods, Clicks: clicks}
	customEvent(n, &ce, e.X, e.Y)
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

// Press takes focus and forwards a single click.
func (w *Custom) Press(e *InputEvent) int {
	n := w.BaseWidget()
	customTakeFocus(n)
	customPointer(n, CustomPress, customPressButton(n), e, 1)

	return 1
}

// Dbl takes focus and forwards a double click.
func (w *Custom) Dbl(e *InputEvent) int {
	n := w.BaseWidget()
	customTakeFocus(n)
	customPointer(n, CustomPress, customPressButton(n), e, 2)

	return 1
}

// Release forwards the release with the button that started the press.
func (w *Custom) Release(e *InputEvent) int {
	n := w.BaseWidget()
	customPointer(n, CustomRelease, customPressButton(n), e, 0)

	return 1
}

// PointerMove forwards motion without consuming it.
func (w *Custom) PointerMove(e *InputEvent) int {
	n := w.BaseWidget()
	customPointer(n, CustomMotion, 0, e, 0)

	return 0
}

// Leave reports a pointer exit unless the widget still has the grab.
func (w *Custom) Leave() int {
	n := w.BaseWidget()
	if ctx := n.Ctx(); ctx != nil && ctx.Grab == n {
		return 0 // still grabbed: motion keeps coming
	}
	ce := CustomEvent{Type: CustomLeave}
	customEvent(n, &ce, n.X-100000, n.Y-100000)

	return 0
}

// Key forwards text and key symbols and returns the handler's result.
func (w *Custom) Key(e *InputEvent) int {
	n := w.BaseWidget()
	ce := CustomEvent{Type: CustomKey, Mods: e.Mods, Text: e.Text, Keysym: e.Keysym}

	return customEvent(n, &ce, e.X, e.Y)
}

// Wheel consumes scrolling so the surrounding region stays put.
func (w *Custom) Wheel(e *InputEvent) int {
	n := w.BaseWidget()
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

// Gesture consumes magnification and rotation over the embedded content.
func (w *Custom) Gesture(e *InputEvent, kind int, amount float32) int {
	n := w.BaseWidget()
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

// FinishEdit sends a blur event on both confirmation and cancellation.
func (w *Custom) FinishEdit(confirm bool) {
	n := w.BaseWidget()
	ce := CustomEvent{Type: CustomBlur}
	customEvent(n, &ce, n.X, n.Y)
}

// CursorAt uses the default cursor throughout the widget.
func (w *Custom) CursorAt(x, y int) int {
	return CursorDefault
}

// -- frames ------------------------------------------------------------

// customLive is live: in this context's tree (or a popup), visible, not empty.
func customLive(n *Node, ctx *Context) bool {
	if n.W <= 0 || n.H <= 0 || n.Ctx() != ctx {
		return false
	}

	for p := range n.Lineage() {
		if !p.Visible() || (p.Meta.Flags&ClsCollapsible != 0 && p != n && p.Flags&NFCollapsed != 0) {
			return false
		}
	}

	return true
}

// armTimer is bk_ctx_arm_timer: the context's one frame timer.
func (ctx *Context) armTimer() {
	due := imageNextDue(ctx)
	if editing := ctx.Focus; editing != nil && editing.Edit != nil && editing.Edit.blinkT0 > 0 {
		if t := editing.Edit.TeNextToggle(); due == 0 || t < due {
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
	if ctx.Focus != nil && ctx.Focus.Edit != nil { // the caret blinks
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
		if framer, ok := c.content.(CustomFramer); ok {
			framer.Frame(c.data, n)
		} else {
			Invalidate(n)
		}
	}
	ctx.inCustomFrame--
}

// customRegistered reports whether c is still in the registry.
func customRegistered(c *customData) bool {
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

// -- public API --------------------------------------------------------

// CustomSet is BK_custom_set: attaches the implementation and its payload.
func CustomSet(n *Node, content CustomContent, data any) bool {
	c := customOf(n)
	if c == nil {
		return false
	}
	c.content = content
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
		ctx.UpdateCursor()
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
	if c == nil {
		return TouchModeScroll
	}
	// raw contacts need someone to take them
	_, handlesEvents := c.content.(CustomEventHandler)
	if c.touchMode != TouchModeRaw || handlesEvents {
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

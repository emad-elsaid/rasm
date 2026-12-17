// SPDX-License-Identifier: GPL-3.0-or-later

// Package custom embeds host-drawn content with input and frame callbacks.
package custom

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// CustomEventHandler handles input; return 1 when the event was used.
type CustomEventHandler interface {
	Event(n *Custom, e *kit.CustomEvent) int
}

// CustomFramer optionally updates custom content before drawing.
type CustomFramer interface {
	Frame(n *Custom)
}

// CustomDrawer optionally paints into the raster; its clip is already set.
type CustomDrawer interface {
	Draw(n *Custom, r *gpu.Raster, rect [4]int)
}

// CustomFreer optionally releases custom data when the node is freed.
type CustomFreer interface {
	Free(n *Custom)
}

// CustomContent supplies the natural size; nonpositive dimensions use eight widget units.
type CustomContent interface {
	NaturalSize() (width, height int)
}

// Custom hosts embedded content and forwards widget events to it.
type Custom struct {
	kit.Base
	kit.CustomState
	content   CustomContent
	touchMode int
}

// New creates an empty host-drawn widget.
func New() *Custom {
	w := &Custom{}
	kit.InitBase(w, &w.CustomState)

	return w
}

// WidgetInfo marks the widget as interactive and able to handle extra buttons.
func (*Custom) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "custom", Flags: kit.ClsInteractive | kit.ClsButtons}
}

// Destroy frees the embedded content before unregistering the widget.
func (w *Custom) Destroy() {
	if !w.Registered() {
		return
	}
	if freer, ok := w.content.(CustomFreer); ok {
		freer.Free(w)
	}
	w.Unregister()
	w.content = nil
	w.touchMode = 0
}

// HandleCustomEvent forwards a local input event to the embedded content.
func (w *Custom) HandleCustomEvent(e *kit.CustomEvent) int {
	handler, ok := w.content.(CustomEventHandler)
	if !ok {
		return 0
	}

	return handler.Event(w, e)
}

// RunCustomFrame updates the content or requests a redraw if it has no frame callback.
func (w *Custom) RunCustomFrame() {
	if framer, ok := w.content.(CustomFramer); ok {
		framer.Frame(w)
	} else {
		kit.Invalidate(w)
	}
}

// Measure uses the content's natural size, defaulting each dimension to eight units.
func (w *Custom) Measure(rd *kit.Renderer) (int, int) {
	width, height := 8*rd.Unit(), 8*rd.Unit()
	if w.content != nil {
		naturalW, naturalH := w.content.NaturalSize()
		if naturalW > 0 {
			width = naturalW
		}
		if naturalH > 0 {
			height = naturalH
		}
	}

	return width, height
}

// Draw paints the custom content within the widget bounds.
func (w *Custom) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	if rd.R == nil {
		return
	}
	drawer, ok := w.content.(CustomDrawer)
	if !ok {
		return
	}
	rect := [4]int{n.X, n.Y, n.W, n.H}
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	if rd.Clip[2] > rd.Clip[0] && rd.Clip[3] > rd.Clip[1] {
		drawer.Draw(w, rd.R, rect)
	}
	rd.ClipPop()
}

func customPointer(n *kit.Base, typ, button int, e *kit.InputEvent, clicks int) {
	ce := kit.CustomEvent{Type: typ, Button: button, Mods: e.Mods, Clicks: clicks}
	kit.DispatchCustomEvent(n, &ce, e.X, e.Y)
}

func customPressButton(n *kit.Base) int {
	if ctx := n.Ctx(); ctx != nil && ctx.PressButton > 0 {
		return ctx.PressButton
	}

	return 1
}

// Press takes focus and forwards a single click.
func (w *Custom) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	kit.CustomTakeFocus(n)
	customPointer(n, kit.CustomPress, customPressButton(n), e, 1)

	return 1
}

// Dbl takes focus and forwards a double click.
func (w *Custom) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()
	kit.CustomTakeFocus(n)
	customPointer(n, kit.CustomPress, customPressButton(n), e, 2)

	return 1
}

// Release forwards the release with the button that started the press.
func (w *Custom) Release(e *kit.InputEvent) int {
	n := w.BaseWidget()
	customPointer(n, kit.CustomRelease, customPressButton(n), e, 0)

	return 1
}

// PointerMove forwards motion without consuming it.
func (w *Custom) PointerMove(e *kit.InputEvent) int {
	n := w.BaseWidget()
	customPointer(n, kit.CustomMotion, 0, e, 0)

	return 0
}

// Leave reports a pointer exit unless the widget still has the grab.
func (w *Custom) Leave() int {
	n := w.BaseWidget()
	if ctx := n.Ctx(); ctx != nil && ctx.Grab == n {
		return 0 // still grabbed: motion keeps coming
	}
	ce := kit.CustomEvent{Type: kit.CustomLeave}
	kit.DispatchCustomEvent(n, &ce, n.X-100000, n.Y-100000)

	return 0
}

// Key forwards text and key symbols and returns the handler's result.
func (w *Custom) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	ce := kit.CustomEvent{Type: kit.CustomKey, Mods: e.Mods, Text: e.Text, Keysym: e.Keysym}

	return kit.DispatchCustomEvent(n, &ce, e.X, e.Y)
}

// Wheel consumes scrolling so the surrounding region stays put.
func (w *Custom) Wheel(e *kit.InputEvent) int {
	n := w.BaseWidget()
	ce := kit.CustomEvent{Type: kit.CustomWheel, Mods: e.Mods}
	if e.WheelX != 0 || e.WheelY != 0 {
		ce.WheelX = e.WheelX
		ce.WheelY = e.WheelY
	} else {
		ce.WheelY = float32(e.Delta)
	}
	kit.DispatchCustomEvent(n, &ce, e.X, e.Y)

	return 1 // never scroll the region under an embedded UI
}

// Gesture consumes magnification and rotation over the embedded content.
func (w *Custom) Gesture(e *kit.InputEvent, kind int, amount float32) int {
	n := w.BaseWidget()
	ce := kit.CustomEvent{Type: kit.CustomRotate, Mods: e.Mods}
	if kind == kit.GestureMagnify {
		ce.Type = kit.CustomMagnify
		ce.Magnify = amount
	} else {
		ce.Rotate = amount
	}
	kit.DispatchCustomEvent(n, &ce, e.X, e.Y)

	return 1 // as the wheel: nothing under an embedded UI zooms
}

// FinishEdit sends a blur event on both confirmation and cancellation.
func (w *Custom) FinishEdit(confirm bool) {
	n := w.BaseWidget()
	ce := kit.CustomEvent{Type: kit.CustomBlur}
	kit.DispatchCustomEvent(n, &ce, n.X, n.Y)
}

// CursorAt uses the default cursor throughout the widget.
func (w *Custom) CursorAt(x, y int) int {
	return kit.CursorDefault
}

// SetContent installs the implementation and schedules its initial frame.
func (n *Custom) SetContent(content CustomContent) bool {
	if n == nil || !n.Registered() {
		return false
	}
	n.content = content
	n.ResetFrame()
	n.Relayout()

	return true
}

// Content returns the current implementation, or nil after destruction.
func (n *Custom) Content() CustomContent {
	if n == nil {
		return nil
	}

	return n.content
}

// SetCursor updates the host cursor immediately when the pointer is over the content.
func (n *Custom) SetCursor(cursor int) {
	if !n.Registered() || n.CursorOverride == cursor+1 {
		return
	}
	n.CursorOverride = cursor + 1
	if ctx := n.Ctx(); ctx != nil && (ctx.Hover == &n.Base || ctx.Grab == &n.Base) {
		ctx.UpdateCursor()
	}
}

// SetTouch selects scrolling, pointer emulation or raw contact delivery.
func (n *Custom) SetTouch(mode int) {
	if n.Registered() && mode >= kit.TouchModeScroll && mode <= kit.TouchModeRaw {
		n.touchMode = mode
	}
}

// TouchMode falls back to scrolling when raw contacts have no handler.
func (w *Custom) TouchMode() int {
	_, handlesEvents := w.content.(CustomEventHandler)
	if w.touchMode != kit.TouchModeRaw || handlesEvents {
		return w.touchMode
	}

	return kit.TouchModeScroll
}

// HasFocus reports whether the custom widget owns keyboard focus.
func (n *Custom) HasFocus() bool {
	ctx := n.Ctx()

	return ctx != nil && n.Registered() && ctx.Focus == &n.Base
}

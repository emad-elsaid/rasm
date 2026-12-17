// Event handlers: the typed callback set a node carries and the
// context-level dispatcher Bind installs.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
)

// handler is the callbacks a node carries in its Facade slot. User, Ref and
// the kit Ext stay the caller's. Every field follows one event kind of upstream's Component._on_event.
type handler struct {
	click      func()
	change     func(*kit.Node)
	changeArgs func(*kit.Node, float64, float64) // the raw A/B of EvChange
	toggle     func(bool)
	pin        func(bool)
	move       func(from, to int)
	treeToggle func(*kit.Node, any, int, bool)
	rename     func(*kit.Node, int, string)
	activate   func(*kit.Node, int)
	submit     func(*kit.Node, float64, float64)
	browse     func(*kit.Node)
	view       func(*kit.Node)
	scroll     func(*kit.Node, int, float64)
	configure  func(*kit.Node, int, int)
	area       func(*kit.Node, int, int)
	resize     func(*kit.Node, int, bool)
	gesture    func(*kit.Node, int, float64)
	key        func(*kit.Node, string, string, int)
	wheel      func(*kit.Node, float64, int)
	press      func(*kit.Node, int, int, int, int)
	release    func(*kit.Node, int, int, int, int)
	double     func(*kit.Node, int, int, int, int)
	motion     func(*kit.Node, int, int, int)
	enter      func(*kit.Node, int)
	leave      func(*kit.Node, int)
	keyRelease func(*kit.Node, string, int)
	motionMeta *Motion
	ext        any // package data, see Ext and SetExt
}

// Handlers is the typed event set On installs on a node; the shape of the
// upstream's Component._on_event and its subclasses.
type Handlers struct {
	Click      func()                               // EvClick
	Change     func(*kit.Node)                      // EvChange
	ChangeArgs func(*kit.Node, float64, float64)    // EvChange with A/B
	Toggle     func(bool)                           // EvChange's open state (panels)
	Pin        func(bool)                           // EvToggle with A < 0
	Move       func(from, to int)                   // EvMove
	TreeToggle func(*kit.Node, any, int, bool)      // EvToggle's column
	Rename     func(*kit.Node, int, string)         // EvRename
	Activate   func(*kit.Node, int)                 // EvActivate
	Submit     func(*kit.Node, float64, float64)    // EvSubmit
	Browse     func(*kit.Node)                      // EvBrowse
	View       func(*kit.Node)                      // EvView
	Scroll     func(*kit.Node, int, float64)        // EvScroll
	Configure  func(*kit.Node, int, int)            // EvConfigure
	Area       func(*kit.Node, int, int)            // EvArea
	Resize     func(*kit.Node, int, bool)           // EvResize
	Gesture    func(*kit.Node, int, float64)        // EvGesture
	Key        func(*kit.Node, string, string, int) // EvKey's text, keysym and mods
	Wheel      func(*kit.Node, float64, int)        // EvWheel's delta and mods
	Press      func(*kit.Node, int, int, int, int)  // EvPress: mods, button, x, y
	Release    func(*kit.Node, int, int, int, int)  // EvRelease
	Double     func(*kit.Node, int, int, int, int)  // EvDouble
	Motion     func(*kit.Node, int, int, int)       // EvMotion: mods, x, y
	Enter      func(*kit.Node, int)                 // EvEnter: mods
	Leave      func(*kit.Node, int)                 // EvLeave: mods
	KeyRelease func(*kit.Node, string, int)         // EvKeyRelease: keysym, mods
}

// On adds h to the node's callbacks, as upstream's Component._on_event does.
// A later call merges: the callbacks and the component's internal handler
// state stay. Set any raw On before the first On, which chains it once.
// A nil node is ignored.
func On(n *kit.Node, h Handlers) {
	if n == nil {
		return
	}
	attach(n, &handler{
		click: h.Click, change: h.Change, changeArgs: h.ChangeArgs, toggle: h.Toggle,
		pin: h.Pin, move: h.Move, treeToggle: h.TreeToggle, rename: h.Rename,
		activate: h.Activate, submit: h.Submit, browse: h.Browse, view: h.View,
		scroll: h.Scroll, configure: h.Configure, area: h.Area, resize: h.Resize,
		gesture: h.Gesture, key: h.Key, wheel: h.Wheel,
		press: h.Press, release: h.Release, double: h.Double, motion: h.Motion,
		enter: h.Enter, leave: h.Leave, keyRelease: h.KeyRelease,
	})
}

// Callbacks is the callback set attached to n, zero when it has none.
func Callbacks(n *kit.Node) Handlers {
	h := handlerOf(n)
	if h == nil {
		return Handlers{}
	}

	return Handlers{
		Click: h.click, Change: h.change, ChangeArgs: h.changeArgs, Toggle: h.toggle,
		Pin: h.pin, Move: h.move, TreeToggle: h.treeToggle, Rename: h.rename,
		Activate: h.activate, Submit: h.submit, Browse: h.browse, View: h.view,
		Scroll: h.scroll, Configure: h.configure, Area: h.area, Resize: h.resize,
		Gesture: h.gesture, Key: h.key, Wheel: h.wheel,
		Press: h.press, Release: h.release, Double: h.double, Motion: h.motion,
		Enter: h.enter, Leave: h.leave, KeyRelease: h.keyRelease,
	}
}

// Ext returns the package data stored on n's handler.
func Ext(n *kit.Node) any {
	if h := handlerOf(n); h != nil {
		return h.ext
	}

	return nil
}

// SetExt stores v as n's package data, creating its handler when needed.
func SetExt(n *kit.Node, v any) {
	if n == nil {
		return
	}
	if h := handlerOf(n); h != nil {
		h.ext = v

		return
	}
	attach(n, &handler{ext: v})
}

// attach stores the component's handler and binds the node's typed
// events to it. A later On() merges into the same handler. A raw-kit On
// already on the node is chained after the component's dispatcher.
func attach(n *kit.Node, h *handler) {
	if n == nil {
		return
	}
	if old := handlerOf(n); old != nil && old != h {
		mergeHandler(old, h)

		return
	}
	prev := n.On
	n.Facade = h
	n.On = func(e kit.Event) {
		dispatch(h, e)
		if prev != nil {
			prev(e)
		}
	}
}

// mergeHandler copies the fields src set over dst.
func mergeHandler(dst, src *handler) {
	if src.click != nil {
		dst.click = src.click
	}
	if src.change != nil {
		dst.change = src.change
	}
	if src.changeArgs != nil {
		dst.changeArgs = src.changeArgs
	}
	if src.toggle != nil {
		dst.toggle = src.toggle
	}
	if src.pin != nil {
		dst.pin = src.pin
	}
	if src.move != nil {
		dst.move = src.move
	}
	if src.treeToggle != nil {
		dst.treeToggle = src.treeToggle
	}
	if src.rename != nil {
		dst.rename = src.rename
	}
	if src.activate != nil {
		dst.activate = src.activate
	}
	if src.submit != nil {
		dst.submit = src.submit
	}
	mergeViewHandlers(dst, src)
}

func mergeViewHandlers(dst, src *handler) {
	if src.browse != nil {
		dst.browse = src.browse
	}
	if src.view != nil {
		dst.view = src.view
	}
	if src.scroll != nil {
		dst.scroll = src.scroll
	}
	if src.configure != nil {
		dst.configure = src.configure
	}
	if src.area != nil {
		dst.area = src.area
	}
	if src.resize != nil {
		dst.resize = src.resize
	}
	mergeInputHandlers(dst, src)
}

func mergeInputHandlers(dst, src *handler) {
	if src.gesture != nil {
		dst.gesture = src.gesture
	}
	if src.key != nil {
		dst.key = src.key
	}
	if src.wheel != nil {
		dst.wheel = src.wheel
	}
	if src.press != nil {
		dst.press = src.press
	}
	if src.release != nil {
		dst.release = src.release
	}
	if src.double != nil {
		dst.double = src.double
	}
	if src.motion != nil {
		dst.motion = src.motion
	}
	if src.enter != nil {
		dst.enter = src.enter
	}
	if src.leave != nil {
		dst.leave = src.leave
	}
	if src.keyRelease != nil {
		dst.keyRelease = src.keyRelease
	}
	if src.motionMeta != nil {
		dst.motionMeta = src.motionMeta
	}
	if src.ext != nil {
		dst.ext = src.ext
	}
}

// MotionOf is the motion metadata Opts stored on n, or nil when it has
// none. The kit engine already runs the tween mountMotion started.
func MotionOf(n *kit.Node) *Motion {
	if h := handlerOf(n); h != nil {
		return h.motionMeta
	}

	return nil
}

func setMotion(n *kit.Node, m *Motion) {
	if n == nil {
		return
	}
	if h := handlerOf(n); h != nil {
		h.motionMeta = m

		return
	}
	attach(n, &handler{motionMeta: m})
}

func handlerOf(n *kit.Node) *handler {
	if n == nil {
		return nil
	}
	h, _ := n.Facade.(*handler)

	return h
}

// binding is what Bind installed on a context and what it displaced.
type binding struct {
	prev   func(kit.Event)
	active atomic.Bool
	on     func(kit.Event)
}

// bindingProbe asks a ctx.On whether it is the dispatcher of binding b.
type bindingProbe struct {
	b   *binding
	hit *bool
}

func (bindingProbe) EventKind() kit.EventKind {
	return kit.EvCall
}

var (
	bindingsMu sync.Mutex
	bindings   = map[weak.Pointer[kit.Context]]*binding{}
)

// Bind installs the context-level dispatcher (menu callables and
// hotkeys) and enables event delivery. A ctx.On already set stays: it runs
// after the dispatcher. Bind on a bound context only re-enables delivery.
// Component callbacks ride their node's On handler, so Bind is only needed
// for the context-level events.
func Bind(ctx *kit.Context) {
	if ctx == nil {
		return
	}
	if ctx.ContextMenuOpener == nil {
		ctx.ContextMenuOpener = menus.OpenMenu
	}
	ctx.Events = true
	key := weak.Make(ctx)
	bindingsMu.Lock()
	defer bindingsMu.Unlock()
	if bindings[key] != nil {
		return
	}
	b := &binding{prev: ctx.On}
	b.active.Store(true)
	b.on = func(e kit.Event) {
		if p, ok := e.(bindingProbe); ok {
			*p.hit = p.b == b

			return
		}
		if b.active.Load() {
			dispatchContext(e)
		}
		if b.prev != nil {
			b.prev(e)
		}
	}
	bindings[key] = b
	ctx.On = b.on
	runtime.AddCleanup(ctx, func(k weak.Pointer[kit.Context]) {
		bindingsMu.Lock()
		delete(bindings, k)
		bindingsMu.Unlock()
	}, key)
}

// Unbind stops context-level event delivery for ctx and restores the
// ctx.On that Bind displaced. A ctx.On the caller set after Bind is kept.
func Unbind(ctx *kit.Context) {
	if ctx == nil {
		return
	}
	ctx.Events = false
	key := weak.Make(ctx)
	bindingsMu.Lock()
	defer bindingsMu.Unlock()
	b := bindings[key]
	if b == nil {
		return
	}
	delete(bindings, key)
	b.active.Store(false)
	if ctx.On == nil || reflect.ValueOf(ctx.On).Pointer() != reflect.ValueOf(b.on).Pointer() {
		return
	}
	hit := false
	ctx.On(bindingProbe{b: b, hit: &hit})
	if hit {
		ctx.On = b.prev
	}
}

// dispatchContext handles the events that carry no node: a menu item or
// a hotkey invoking a callable.
func dispatchContext(e kit.Event) {
	if c, ok := e.(kit.CallEvent); ok {
		switch fn := c.Fn.(type) {
		case func():
			if fn != nil {
				fn()
			}
		case func(any):
			if fn != nil {
				fn(c.N)
			}
		}
	}
}

// dispatch runs the node's typed event through its component callbacks.
func dispatch(h *handler, e kit.Event) {
	if h == nil {
		return
	}
	switch ev := e.(type) {
	case kit.ClickEvent:
		if h.click != nil {
			h.click()
		}
	case kit.ChangeEvent:
		if h.change != nil {
			h.change(ev.N)
		}
		if h.changeArgs != nil {
			h.changeArgs(ev.N, ev.A, ev.B)
		}
		if h.toggle != nil {
			h.toggle(ev.A != 0)
		}
	case kit.ToggleEvent:
		if ev.Column < 0 && h.pin != nil {
			h.pin(ev.On)
			break
		}
		if h.treeToggle != nil {
			h.treeToggle(ev.N, ev.Item, ev.Column, ev.On)
		}
	case kit.MoveEvent:
		if h.move != nil {
			h.move(ev.From, ev.To)
		}
	case kit.RenameEvent:
		if h.rename != nil {
			h.rename(ev.N, ev.Row, ev.Text)
		}
	case kit.ActivateEvent:
		if h.activate != nil {
			h.activate(ev.N, ev.Index)
		}
	case kit.SubmitEvent:
		if h.submit != nil {
			h.submit(ev.N, ev.A, ev.B)
		}
	default:
		h.dispatchView(e)
	}
}

func (h *handler) dispatchView(e kit.Event) {
	switch ev := e.(type) {
	case kit.BrowseEvent:
		if h.browse != nil {
			h.browse(ev.N)
		}
	case kit.ViewEvent:
		if h.view != nil {
			h.view(ev.N)
		}
	case kit.ScrollEvent:
		if h.scroll != nil {
			h.scroll(ev.N, ev.Mode, ev.Amount)
		}
	case kit.ConfigureEvent:
		if h.configure != nil {
			h.configure(ev.N, ev.W, ev.H)
		}
	case kit.AreaEvent:
		if h.area != nil {
			h.area(ev.N, ev.A, ev.B)
		}
	case kit.ResizeEvent:
		if h.resize != nil {
			h.resize(ev.N, ev.Side, ev.Active)
		}
	default:
		h.dispatchInput(e)
	}
}

func (h *handler) dispatchInput(e kit.Event) {
	switch ev := e.(type) {
	case kit.GestureEvent:
		if h.gesture != nil {
			h.gesture(ev.N, ev.Kind, float64(ev.Amount))
		}
	case kit.KeyEvent:
		if ev.Down {
			if h.key != nil {
				h.key(ev.N, ev.Text, ev.Keysym, ev.Mods)
			}
			break
		}
		if h.keyRelease != nil {
			h.keyRelease(ev.N, ev.Keysym, ev.Mods)
		}
	case kit.KeyReleaseEvent:
		if h.keyRelease != nil {
			h.keyRelease(ev.N, ev.Keysym, ev.Mods)
		}
	case kit.WheelEvent:
		if h.wheel != nil {
			h.wheel(ev.N, ev.Delta, ev.Mods)
		}
	case kit.PointerEvent:
		h.dispatchPointer(ev)
	}
}

func (h *handler) dispatchPointer(ev kit.PointerEvent) {
	switch ev.Kind {
	case kit.EvPress:
		if h.press != nil {
			h.press(ev.N, ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case kit.EvRelease:
		if h.release != nil {
			h.release(ev.N, ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case kit.EvDouble:
		if h.double != nil {
			h.double(ev.N, ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case kit.EvMotion:
		if h.motion != nil {
			h.motion(ev.N, ev.Mods, ev.X, ev.Y)
		}
	case kit.EvEnter:
		if h.enter != nil {
			h.enter(ev.N, ev.Mods)
		}
	case kit.EvLeave:
		if h.leave != nil {
			h.leave(ev.N, ev.Mods)
		}
	}
}

// Replace swaps old for replacement and returns the inserted node, or nil on failure.
func Replace(parent, old, replacement *kit.Node) *kit.Node {
	if parent == nil || old == nil || replacement == nil {
		return nil
	}
	if old == replacement || replacement == parent {
		return nil
	}

	for p := parent.Parent; p != nil; p = p.Parent {
		if p == replacement {
			return nil
		}
	}
	index, at := -1, 0

	for _, c := range parent.Kids {
		if c == replacement {
			continue
		}
		if c == old {
			index = at
		}
		at++
	}
	if index < 0 {
		return nil
	}
	if replacement.Parent != nil {
		replacement.Parent.Remove(replacement)
	}
	parent.Remove(old)
	parent.AddAt(replacement, index)

	return replacement
}

// Click invokes n's OnClick as the upstream Button.click does, when n is
// enabled.
func Click(n *kit.Node) {
	if n == nil || !n.Enabled() {
		return
	}
	if h := handlerOf(n); h != nil && h.click != nil {
		h.click()
	}
}

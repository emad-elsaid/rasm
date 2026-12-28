// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"maps"
	"slices"
)

// Handlers receives events on the concrete widget that owns each callback.
type Handlers struct {
	Click      func()                            // EvClick
	Change     func(Widget)                      // EvChange
	ChangeArgs func(Widget, float64, float64)    // EvChange with A/B
	Toggle     func(bool)                        // EvChange's open state (panels)
	Pin        func(bool)                        // EvToggle with A < 0
	Move       func(from, to int)                // EvMove
	TreeToggle func(Widget, any, int, bool)      // EvToggle's column
	Rename     func(Widget, int, string)         // EvRename
	Activate   func(Widget, int)                 // EvActivate
	Submit     func(Widget, float64, float64)    // EvSubmit
	View       func(Widget)                      // EvView
	Scroll     func(Widget, int, float64)        // EvScroll
	Configure  func(Widget, int, int)            // EvConfigure
	Area       func(Widget, int, int)            // EvArea
	Resize     func(Widget, int, bool)           // EvResize
	Gesture    func(Widget, int, float64)        // EvGesture
	Key        func(Widget, string, string, int) // EvKey's text, keysym and mods
	Wheel      func(Widget, float64, int)        // EvWheel's delta and mods
	Press      func(Widget, int, int, int, int)  // EvPress: mods, button, x, y
	Release    func(Widget, int, int, int, int)  // EvRelease
	Double     func(Widget, int, int, int, int)  // EvDouble
	Motion     func(Widget, int, int, int)       // EvMotion: mods, x, y
	Enter      func(Widget, int)                 // EvEnter: mods
	Leave      func(Widget, int)                 // EvLeave: mods
	KeyRelease func(Widget, string, int)         // EvKeyRelease: keysym, mods
}

type handlerBinding struct {
	Handlers

	owner *Base
}

// ClickAction binds a live action without allocating a table of event handlers.
type ClickAction func()

type eventHandlers map[EventKind]func(Event)

// On merges non-nil callbacks without displacing the widget's raw event handler.
func On(w Widget, h Handlers) {
	attach(BaseOf(w), &h)
}

// Callbacks returns the current callbacks, or zero when none are installed.
func Callbacks(w Widget) Handlers {
	h, action := callbackState(w)
	if action != nil {
		h.Click = action.invoke
	}

	return h
}

// AttachTo connects the action during InitBase, preserving explicit click overrides.
func (a *ClickAction) AttachTo(n *Base) {
	if n == nil || n.children != attachingComponents {
		return
	}

	n.click = a
	a.bind(n.handler)
}

func (a *ClickAction) bind(h *handlerBinding) {
	if a != nil && h != nil && h.Click == nil {
		h.Click = a.invoke
	}
}

func (a *ClickAction) invoke() {
	if *a != nil {
		(*a)()
	}
}

// Bind enables delivery and dispatches callables before the context's On callback.
func Bind(ctx *Context) {
	BindEvent(ctx, BuiltinKind(EvCall), dispatchContext)
}

// BindEvent installs the first handler for kind until Unbind and ignores closed contexts.
func BindEvent(ctx *Context, kind EventKind, handle func(Event)) {
	if ctx == nil || kind == (EventKind{}) || handle == nil {
		return
	}

	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	if ctx.closed {
		return
	}

	for {
		old := ctx.handlers.Load()
		next := eventHandlers{BuiltinKind(EvCall): dispatchContext}

		if old != nil {
			if (*old)[kind] != nil {
				return
			}

			maps.Copy(next, *old)
		}

		next[kind] = handle
		if ctx.handlers.CompareAndSwap(old, &next) {
			return
		}
	}
}

// Unbind disables delivery and clears registered handlers without changing ctx.On.
func Unbind(ctx *Context) {
	if ctx != nil {
		ctx.handlers.Store(nil)
	}
}

// Replace swaps old for replacement and returns the inserted node, or nil on failure.
func Replace(p, previous, next Widget) Widget {
	parent, old, replacement := BaseOf(p), BaseOf(previous), BaseOf(next)
	if parent == nil || old == nil || replacement == nil {
		return nil
	}

	if old == replacement || old.parent != parent || old.ordinaryList() == nil {
		return nil
	}

	index := slices.Index(parent.list.nodes, old)
	if from := slices.Index(parent.list.nodes, replacement); from >= 0 && from < index {
		index--
	}

	if index < 0 || !parent.list.AddAt(next, index) {
		return nil
	}

	parent.list.Remove(old)

	return replacement.widget
}

// Click invokes the click handler if the widget is enabled.
func Click(w Widget) {
	n := BaseOf(w)
	if n == nil || !n.Enabled() {
		return
	}

	if click := Callbacks(n).Click; click != nil {
		click()
	}
}

// Run typed handlers before the widget's raw event handler.
func attach(n *Base, h *Handlers) {
	if n == nil {
		return
	}

	if n.handler != nil {
		mergeHandler(&n.handler.Handlers, h)

		return
	}

	binding := &handlerBinding{Handlers: *h, owner: n}
	n.click.bind(binding)

	n.handler = binding

	prev := n.On

	n.On = func(e Event) {
		owner := binding.owner

		var ctx *Context

		if _, change := e.(ChangeEvent); change || prev != nil {
			ctx = owner.Ctx()
		}

		current := func() bool { return ctx == nil || !ctx.closed && owner.Ctx() == ctx }

		dispatch(&binding.Handlers, e, current)

		if prev != nil && current() {
			prev(e)
		}
	}
}

// mergeHandler copies the fields src set over dst.
func mergeHandler(dst, src *Handlers) {
	if src.Click != nil {
		dst.Click = src.Click
	}

	if src.Change != nil {
		dst.Change = src.Change
	}

	if src.ChangeArgs != nil {
		dst.ChangeArgs = src.ChangeArgs
	}

	if src.Toggle != nil {
		dst.Toggle = src.Toggle
	}

	if src.Pin != nil {
		dst.Pin = src.Pin
	}

	if src.Move != nil {
		dst.Move = src.Move
	}

	if src.TreeToggle != nil {
		dst.TreeToggle = src.TreeToggle
	}

	if src.Rename != nil {
		dst.Rename = src.Rename
	}

	if src.Activate != nil {
		dst.Activate = src.Activate
	}

	if src.Submit != nil {
		dst.Submit = src.Submit
	}

	mergeViewHandlers(dst, src)
}

func mergeViewHandlers(dst, src *Handlers) {
	if src.View != nil {
		dst.View = src.View
	}

	if src.Scroll != nil {
		dst.Scroll = src.Scroll
	}

	if src.Configure != nil {
		dst.Configure = src.Configure
	}

	if src.Area != nil {
		dst.Area = src.Area
	}

	if src.Resize != nil {
		dst.Resize = src.Resize
	}

	mergeInputHandlers(dst, src)
}

func mergeInputHandlers(dst, src *Handlers) {
	if src.Gesture != nil {
		dst.Gesture = src.Gesture
	}

	if src.Key != nil {
		dst.Key = src.Key
	}

	if src.Wheel != nil {
		dst.Wheel = src.Wheel
	}

	if src.Press != nil {
		dst.Press = src.Press
	}

	if src.Release != nil {
		dst.Release = src.Release
	}

	if src.Double != nil {
		dst.Double = src.Double
	}

	if src.Motion != nil {
		dst.Motion = src.Motion
	}

	if src.Enter != nil {
		dst.Enter = src.Enter
	}

	if src.Leave != nil {
		dst.Leave = src.Leave
	}

	if src.KeyRelease != nil {
		dst.KeyRelease = src.KeyRelease
	}
}

func callbackState(w Widget) (Handlers, *ClickAction) {
	n := BaseOf(w)
	if n == nil {
		return Handlers{}, nil
	}

	if n.handler != nil {
		return n.handler.Handlers, nil
	}

	return Handlers{}, n.click
}

// dispatchContext handles the events that carry no node: a menu item or
// a hotkey invoking a callable.
func dispatchContext(e Event) {
	if c, ok := e.(CallEvent); ok {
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
func dispatch(h *Handlers, e Event, current func() bool) {
	switch ev := e.(type) {
	case ClickEvent:
		if h.Click != nil {
			h.Click()
		}
	case ChangeEvent:
		if h.Change != nil {
			h.Change(ev.N.Widget())
		}

		if h.ChangeArgs != nil && current() {
			h.ChangeArgs(ev.N.Widget(), ev.A, ev.B)
		}

		if h.Toggle != nil && current() {
			h.Toggle(ev.A != 0)
		}
	case ToggleEvent:
		if ev.Column < 0 && h.Pin != nil {
			h.Pin(ev.On)

			break
		}

		if h.TreeToggle != nil {
			h.TreeToggle(ev.N.Widget(), ev.Item, ev.Column, ev.On)
		}
	case MoveEvent:
		if h.Move != nil {
			h.Move(ev.From, ev.To)
		}
	case RenameEvent:
		if h.Rename != nil {
			h.Rename(ev.N.Widget(), ev.Row, ev.Text)
		}
	case ActivateEvent:
		if h.Activate != nil {
			h.Activate(ev.N.Widget(), ev.Index)
		}
	case SubmitEvent:
		if h.Submit != nil {
			h.Submit(ev.N.Widget(), ev.A, ev.B)
		}
	default:
		h.dispatchView(e)
	}
}

func (h *Handlers) dispatchView(e Event) {
	switch ev := e.(type) {
	case ViewEvent:
		if h.View != nil {
			h.View(ev.N.Widget())
		}
	case ScrollEvent:
		if h.Scroll != nil {
			h.Scroll(ev.N.Widget(), ev.Mode, ev.Amount)
		}
	case ConfigureEvent:
		if h.Configure != nil {
			h.Configure(ev.N.Widget(), ev.W, ev.H)
		}
	case AreaEvent:
		if h.Area != nil {
			h.Area(ev.N.Widget(), ev.A, ev.B)
		}
	case ResizeEvent:
		if h.Resize != nil {
			h.Resize(ev.N.Widget(), ev.Side, ev.Active)
		}
	default:
		h.dispatchInput(e)
	}
}

func (h *Handlers) dispatchInput(e Event) {
	switch ev := e.(type) {
	case GestureEvent:
		if h.Gesture != nil {
			h.Gesture(ev.N.Widget(), ev.Kind, float64(ev.Amount))
		}
	case KeyEvent:
		if ev.Down {
			if h.Key != nil {
				h.Key(ev.N.Widget(), ev.Text, ev.Keysym, ev.Mods)
			}

			break
		}

		if h.KeyRelease != nil {
			h.KeyRelease(ev.N.Widget(), ev.Keysym, ev.Mods)
		}
	case KeyReleaseEvent:
		if h.KeyRelease != nil {
			h.KeyRelease(ev.N.Widget(), ev.Keysym, ev.Mods)
		}
	case WheelEvent:
		if h.Wheel != nil {
			h.Wheel(ev.N.Widget(), ev.Delta, ev.Mods)
		}
	case PointerEvent:
		h.dispatchPointer(ev)
	}
}

func (h *Handlers) dispatchPointer(ev PointerEvent) {
	switch ev.Kind {
	case EvPress:
		if h.Press != nil {
			h.Press(ev.N.Widget(), ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case EvRelease:
		if h.Release != nil {
			h.Release(ev.N.Widget(), ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case EvDouble:
		if h.Double != nil {
			h.Double(ev.N.Widget(), ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case EvMotion:
		if h.Motion != nil {
			h.Motion(ev.N.Widget(), ev.Mods, ev.X, ev.Y)
		}
	case EvEnter:
		if h.Enter != nil {
			h.Enter(ev.N.Widget(), ev.Mods)
		}
	case EvLeave:
		if h.Leave != nil {
			h.Leave(ev.N.Widget(), ev.Mods)
		}
	}
}

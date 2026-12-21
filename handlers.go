// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"maps"

	"github.com/emad-elsaid/rasm/anim"
)

type handler struct {
	Handlers
	motionMeta *Motion
}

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
	Browse     func(Widget)                      // EvBrowse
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

// On merges non-nil callbacks without displacing the widget's raw event handler.
func On(w Widget, h Handlers) {
	attach(BaseOf(w), &handler{Handlers: h})
}

// Callbacks returns the current callbacks, or zero when none are installed.
func Callbacks(w Widget) Handlers {
	if h := handlerOf(BaseOf(w)); h != nil {
		return h.Handlers
	}

	return Handlers{}
}

// attach stores the component's handler and binds the node's typed
// events to it. A later On() merges into the same handler. A raw-rasm On
// already on the node is chained after the component's dispatcher.
func attach(n *Base, h *handler) {
	if n == nil {
		return
	}

	if old := handlerOf(n); old != nil && old != h {
		mergeHandler(old, h)

		return
	}

	prev := n.On

	n.handler = h
	n.On = func(e Event) {
		dispatch(h, e)

		if prev != nil {
			prev(e)
		}
	}
}

// mergeHandler copies the fields src set over dst.
func mergeHandler(dst, src *handler) {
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

func mergeViewHandlers(dst, src *handler) {
	if src.Browse != nil {
		dst.Browse = src.Browse
	}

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

func mergeInputHandlers(dst, src *handler) {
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

	if src.motionMeta != nil {
		dst.motionMeta = src.motionMeta
	}
}

// MotionOf is the motion metadata Opt stored on n, or nil when it has
// none. Rasm engine already runs the tween mountMotion started.
func MotionOf(w Widget) *Motion {
	n := BaseOf(w)
	if h := handlerOf(n); h != nil {
		return h.motionMeta
	}

	return nil
}

func setMotion(n *Base, m *Motion) {
	if n == nil {
		return
	}

	if h := handlerOf(n); h != nil {
		h.motionMeta = m

		return
	}

	attach(n, &handler{motionMeta: m})
}

func handlerOf(n *Base) *handler {
	if n == nil {
		return nil
	}

	return n.handler
}

type eventHandlers map[EventKind]func(Event)

// EventsEnabled reports whether the context accepts events.
func (ctx *Context) EventsEnabled() bool {
	return ctx.handlers.Load() != nil
}

// Bind enables delivery and dispatches callables before the context's On callback.
func Bind(ctx *Context) {
	BindEvent(ctx, BuiltinKind(EvCall), dispatchContext)
}

// BindEvent enables dispatch and installs the first context handler for kind until Unbind.
func BindEvent(ctx *Context, kind EventKind, handle func(Event)) {
	if ctx == nil || kind == (EventKind{}) || handle == nil {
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
func dispatch(h *handler, e Event) {
	if h == nil {
		return
	}

	switch ev := e.(type) {
	case ClickEvent:
		if h.Click != nil {
			h.Click()
		}
	case ChangeEvent:
		if h.Change != nil {
			h.Change(ev.N.owner())
		}

		if h.ChangeArgs != nil {
			h.ChangeArgs(ev.N.owner(), ev.A, ev.B)
		}

		if h.Toggle != nil {
			h.Toggle(ev.A != 0)
		}
	case ToggleEvent:
		if ev.Column < 0 && h.Pin != nil {
			h.Pin(ev.On)

			break
		}

		if h.TreeToggle != nil {
			h.TreeToggle(ev.N.owner(), ev.Item, ev.Column, ev.On)
		}
	case MoveEvent:
		if h.Move != nil {
			h.Move(ev.From, ev.To)
		}
	case RenameEvent:
		if h.Rename != nil {
			h.Rename(ev.N.owner(), ev.Row, ev.Text)
		}
	case ActivateEvent:
		if h.Activate != nil {
			h.Activate(ev.N.owner(), ev.Index)
		}
	case SubmitEvent:
		if h.Submit != nil {
			h.Submit(ev.N.owner(), ev.A, ev.B)
		}
	default:
		h.dispatchView(e)
	}
}

func (h *handler) dispatchView(e Event) {
	switch ev := e.(type) {
	case BrowseEvent:
		if h.Browse != nil {
			h.Browse(ev.N.owner())
		}
	case ViewEvent:
		if h.View != nil {
			h.View(ev.N.owner())
		}
	case ScrollEvent:
		if h.Scroll != nil {
			h.Scroll(ev.N.owner(), ev.Mode, ev.Amount)
		}
	case ConfigureEvent:
		if h.Configure != nil {
			h.Configure(ev.N.owner(), ev.W, ev.H)
		}
	case AreaEvent:
		if h.Area != nil {
			h.Area(ev.N.owner(), ev.A, ev.B)
		}
	case ResizeEvent:
		if h.Resize != nil {
			h.Resize(ev.N.owner(), ev.Side, ev.Active)
		}
	default:
		h.dispatchInput(e)
	}
}

func (h *handler) dispatchInput(e Event) {
	switch ev := e.(type) {
	case GestureEvent:
		if h.Gesture != nil {
			h.Gesture(ev.N.owner(), ev.Kind, float64(ev.Amount))
		}
	case KeyEvent:
		if ev.Down {
			if h.Key != nil {
				h.Key(ev.N.owner(), ev.Text, ev.Keysym, ev.Mods)
			}

			break
		}

		if h.KeyRelease != nil {
			h.KeyRelease(ev.N.owner(), ev.Keysym, ev.Mods)
		}
	case KeyReleaseEvent:
		if h.KeyRelease != nil {
			h.KeyRelease(ev.N.owner(), ev.Keysym, ev.Mods)
		}
	case WheelEvent:
		if h.Wheel != nil {
			h.Wheel(ev.N.owner(), ev.Delta, ev.Mods)
		}
	case PointerEvent:
		h.dispatchPointer(ev)
	}
}

func (h *handler) dispatchPointer(ev PointerEvent) {
	switch ev.Kind {
	case EvPress:
		if h.Press != nil {
			h.Press(ev.N.owner(), ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case EvRelease:
		if h.Release != nil {
			h.Release(ev.N.owner(), ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case EvDouble:
		if h.Double != nil {
			h.Double(ev.N.owner(), ev.Mods, ev.Button, ev.X, ev.Y)
		}
	case EvMotion:
		if h.Motion != nil {
			h.Motion(ev.N.owner(), ev.Mods, ev.X, ev.Y)
		}
	case EvEnter:
		if h.Enter != nil {
			h.Enter(ev.N.owner(), ev.Mods)
		}
	case EvLeave:
		if h.Leave != nil {
			h.Leave(ev.N.owner(), ev.Mods)
		}
	}
}

// MoveHandlers transfers callbacks and their attached state when a widget takes over a template.
func (n *Base) MoveHandlers(from Widget) {
	src := BaseOf(from)
	if src == nil || n == src {
		return
	}

	if MotionOf(n) != nil {
		anim.KillTarget(n, -1)
	}

	n.On, src.On = src.On, nil
	n.handler, src.handler = src.handler, nil

	if m := MotionOf(n); m != nil {
		anim.KillTarget(src, -1)
		mountMotion(n, m)
	}
}

// Replace swaps old for replacement and returns the inserted node, or nil on failure.
func Replace(p, previous, next Widget) Widget {
	parent, old, replacement := BaseOf(p), BaseOf(previous), BaseOf(next)
	if parent == nil || old == nil || replacement == nil {
		return nil
	}

	if old == replacement || old.Parent != parent {
		return nil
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

	if index < 0 || !parent.AddAt(replacement, index) {
		return nil
	}

	parent.Remove(old)

	return replacement.Widget
}

// Click invokes the click handler if the widget is enabled.
func Click(w Widget) {
	n := BaseOf(w)
	if n == nil || !n.Enabled() {
		return
	}

	if h := handlerOf(n); h != nil && h.Click != nil {
		h.Click()
	}
}

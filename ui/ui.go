// Package ui is the declarative facade over kit: constructor functions
// return kit.Node trees the kit lays out, draws and handles input.
//
// Build a tree, make a context, then Bind the context so component
// callbacks receive the kit's events:
//
//	root := ui.Column(ui.StackOpts{},
//	    ui.Label("Name", ui.LabelOpts{Bold: true}),
//	    ui.TextField("", "Cube", ui.TextOpts{OnChange: func(s string) {
//	        log.Println(s)
//	    }}),
//	)
//	ctx := kit.NewContext(root)
//	ui.Bind(ctx)
//
// # Options
//
// Every component takes an option struct with a zero value that means
// "the kit's defaults". Opts carries the common properties (tooltip,
// weight, fill). A component starts enabled and visible; Disabled and
// Hidden turn those off. A zero Weight means the kit's default of 1, so
// a child shares its row's width; Fixed asks for its natural width
// instead (the kit's weight 0). Optional numeric properties take a
// pointer (Ptr) so the zero value itself stays reachable.
//
// # Callbacks
//
// OnClick, OnChange and OnToggle map the Python binding's EV_CLICK,
// EV_CHANGE and EV_TOGGLE subscriptions. Value components pass their
// typed value to OnChange; a panel's OnToggle gets its open state and
// OnPin gets the pinned state. Each component installs a typed handler
// on its node, so its lifetime follows the tree. Bind enables delivery
// and installs the context-level dispatcher for menu items and hotkeys;
// call it once after NewContext and before NewWindow. Unbind turns
// delivery off again.
//
// # Components
//
// Beyond the widgets and containers, the facade carries the Python
// binding's data views (ListView, TreeView, GridView, FileBrowser), the
// node editor (GraphNode, NodeEditor), the data editors (ColorRamp,
// CurveMapping, NormalBall, Histogram), the templates (IDSelector,
// PathField), Image, Video, Popover, ColorPicker and App. Handlers
// carries every event kind a node can receive, and wrappers install the
// typed callbacks their Python component defines.
//
// # Screens
//
// Screen and Area lay out Blender's areas on kit's screen subsystem:
// splits, joins, docks, the editor name, headers and named regions with
// their size, side, hotkey, overlap, resizability and resize callbacks.
// Screen's OnArea reports the area notices, and OnChange returns the
// layout text to store and restore.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
)

// Ptr returns a pointer to v, for the optional option fields.
func Ptr[T any](v T) *T { return new(v) }

// Align is a label's text alignment.
type Align string

const (
	AlignLeft   Align = "left"
	AlignCenter Align = "center"
	AlignRight  Align = "right"
)

// Color is RGBA in 0..1.
type Color = kit.Color

// Color3 is an opaque RGB color.
func Color3(r, g, b float32) Color { return Color{r, g, b, 1} }

// Opts is the property set every component shares.
type Opts struct {
	Desc     string  // tooltip (the kit's description)
	Weight   float64 // row share; 0 keeps the kit default of 1
	Fixed    bool    // natural width in a row (weight 0)
	Fill     bool    // grow into the spare height of a column
	Disabled bool    // start disabled
	Hidden   bool    // start hidden

	// Events forwards raw press/release/motion/key/wheel/gesture events.
	Events bool
	// ViewEvents reports scroll position changes (Tk's yscrollcommand).
	ViewEvents bool

	// Python's motion props, mounted on the kit engine at construction
	// (see mountMotion); MotionOf still returns the metadata.
	Initial    map[string]any
	Animate    map[string]any
	Transition map[string]any

	// Registry builds this component's class; nil uses kit.DefaultRegistry.
	Registry *kit.Registry
}

// Motion is the metadata Opts stores for a component's motion props.
type Motion struct {
	Initial    map[string]any
	Animate    map[string]any
	Transition map[string]any
}

// Apply mounts the shared options and motion props on n.
func (o Opts) Apply(n *kit.Node) {
	if o.Desc != "" {
		n.SetDescription(o.Desc)
	}
	if o.Fixed {
		n.SetWeight(float32(0))
	} else if o.Weight != 0 {
		n.SetWeight(float32(o.Weight))
	}
	if o.Fill {
		n.SetFill(true)
	}
	if o.Disabled {
		n.SetEnabled(false)
	}
	if o.Hidden {
		n.SetVisible(false)
	}
	if o.Events {
		n.SetEvents(true)
	}
	if o.ViewEvents {
		n.SetViewEvents(true)
	}
	if o.Initial != nil || o.Animate != nil || o.Transition != nil {
		m := &Motion{Initial: o.Initial, Animate: o.Animate, Transition: o.Transition}
		setMotion(n, m)
		mountMotion(n, m)
	}
}

// StackOpts is Column, Row, Split and Box.
type StackOpts struct {
	Opts
	Align   bool // join the children into one block
	Spacing *int // gap in px; nil keeps the theme gap
	Padding int  // inside padding in px
}

// newNode constructs a class from o's registry, or the default one.
func newNode(o Opts, typ string) *kit.Node {
	var n *kit.Node
	if o.Registry != nil {
		n = o.Registry.NewNode(typ)
	} else {
		n = kit.NewNode(typ)
	}
	if n == nil {
		panic(fmt.Sprintf("ui: class %q missing from registry", typ))
	}
	return n
}

func newStack(typ string, o StackOpts, children []*kit.Node) *kit.Node {
	n := newNode(o.Opts, typ)
	o.Apply(n)
	if o.Align {
		n.SetAlign(true)
	}
	if o.Spacing != nil {
		n.SetSpacing(*o.Spacing)
	}
	if o.Padding != 0 {
		n.SetPadding(o.Padding)
	}
	for _, c := range children {
		n.Add(c)
	}
	return n
}

// -- events ------------------------------------------------------------

// handler is the callbacks a node carries in its Ref slot. Every field
// follows one event kind of the Python binding's _on_event.
type handler struct {
	click        func()
	change       func(*kit.Node)
	changeArgs   func(*kit.Node, float64, float64) // the raw A/B of EvChange
	toggle       func(bool)
	pin          func(bool)
	move         func(from, to int)
	treeToggle   func(*kit.Node, any, int, bool)
	rename       func(*kit.Node, int, string)
	activate     func(*kit.Node, int)
	submit       func(*kit.Node, float64, float64)
	browse       func(*kit.Node)
	view         func(*kit.Node)
	scroll       func(*kit.Node, int, float64)
	configure    func(*kit.Node, int, int)
	area         func(*kit.Node, int, int)
	resize       func(*kit.Node, int, bool)
	gesture      func(*kit.Node, int, float64)
	key          func(*kit.Node, string, string, int)
	wheel        func(*kit.Node, float64, int)
	press        func(*kit.Node, int, int, int, int)
	release      func(*kit.Node, int, int, int, int)
	double       func(*kit.Node, int, int, int, int)
	motion       func(*kit.Node, int, int, int)
	enter        func(*kit.Node, int)
	leave        func(*kit.Node, int)
	keyRelease   func(*kit.Node, string, int)
	motionMeta   *Motion
	video        *videoMeta
	treeColumns  []string // the TreeView's toggle column names
	vectorNotify func()   // the VectorField's OnChange

	rampNotify    func()   // ColorRamp's sync-and-report path
	curveNotify   func()   // CurveMapping's report path
	curveChannels []string // CurveMapping's channel names
	idIcon        string   // IDSelector's data-block icon
	idNew         func(string)
	idUnlink      func()
	pathDir       bool
	pathBrowse    func() string
}

// Handlers is the typed event set On installs on a node; the shape of
// the Python binding's Component._on_event and its subclasses.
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

// On adds h to the node's callbacks, as the Python binding's
// Component._on_event does. A later call merges: the callbacks and the
// component's internal handler state (ramp/curve/ID/path/columns) stay.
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

// attach stores the component's handler and binds the node's typed
// events to it. A later On() merges into the same handler.
func attach(n *kit.Node, h *handler) {
	if n == nil {
		return
	}
	if old, ok := n.RefOf().(*handler); ok && old != nil && old != h {
		mergeHandler(old, h)
		n.On = func(e kit.Event) { dispatch(old, e) }
		return
	}
	n.SetRef(h)
	n.On = func(e kit.Event) { dispatch(h, e) }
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
	if src.video != nil {
		dst.video = src.video
	}
	if src.treeColumns != nil {
		dst.treeColumns = src.treeColumns
	}
	if src.vectorNotify != nil {
		dst.vectorNotify = src.vectorNotify
	}
	if src.rampNotify != nil {
		dst.rampNotify = src.rampNotify
	}
	if src.curveNotify != nil {
		dst.curveNotify = src.curveNotify
	}
	if src.curveChannels != nil {
		dst.curveChannels = src.curveChannels
	}
	if src.idIcon != "" {
		dst.idIcon = src.idIcon
	}
	if src.idNew != nil {
		dst.idNew = src.idNew
	}
	if src.idUnlink != nil {
		dst.idUnlink = src.idUnlink
	}
	if src.pathDir {
		dst.pathDir = true
	}
	if src.pathBrowse != nil {
		dst.pathBrowse = src.pathBrowse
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
	if h, ok := n.RefOf().(*handler); ok && h != nil {
		h.motionMeta = m
		return
	}
	attach(n, &handler{motionMeta: m})
}

func handlerOf(n *kit.Node) *handler {
	if n == nil {
		return nil
	}
	h, _ := n.RefOf().(*handler)
	return h
}

// Bind installs the context-level dispatcher (menu callables and
// hotkeys). Component callbacks ride their node's On handler, so Bind is
// only needed for those.
func Bind(ctx *kit.Context) {
	if ctx == nil {
		return
	}
	ctx.On = dispatchContext
	ctx.Events = true
}

// Unbind stops context-level event delivery for ctx.
func Unbind(ctx *kit.Context) {
	if ctx == nil {
		return
	}
	ctx.On = nil
	ctx.Events = false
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
		// real toggle columns mirror into the item; Column -1 is
		// expand/collapse and must not flip the last column
		if ev.Column >= 0 {
			if it := itemOfRef(ev.Item); it != nil {
				if it.Toggles == nil {
					it.Toggles = map[string]bool{}
				}
				it.Toggles[colName(treeColumnsOf(ev.N), ev.Column)] = ev.On
			}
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
}

// Replace puts new where old is among parent's children and returns new,
// or nil when old is not a child. A new node already in the tree moves
// here, so the index is counted without it first: Python's
// Component.replace.
func Replace(parent, old, new *kit.Node) *kit.Node {
	if parent == nil || old == nil || new == nil || old == new || new == parent {
		return nil
	}
	for p := parent.Parent; p != nil; p = p.Parent {
		if p == new {
			return nil
		}
	}
	index, at := -1, 0
	for _, c := range parent.Kids {
		if c == new {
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
	if new.Parent != nil {
		new.Parent.Remove(new)
	}
	parent.Remove(old)
	parent.AddAt(new, index)
	return new
}

// Click invokes n's OnClick as the Python Button.click does, when n is
// enabled.
func Click(n *kit.Node) {
	if n == nil || !n.Enabled() {
		return
	}
	if h := handlerOf(n); h != nil && h.click != nil {
		h.click()
	}
}

func emitClick(n *kit.Node, cb func()) {
	if cb != nil {
		attach(n, &handler{click: cb})
	}
}

// -- small helpers -----------------------------------------------------

func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

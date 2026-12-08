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
// OnPin gets the pinned state. Bind installs one dispatcher on the
// context, so call it once after NewContext and before NewWindow; the
// window host chains to it. Unbind stops delivery and drops the
// context from the registry; bind again to resume. Handlers live on
// their node's Ref slot, so their lifetime follows the tree.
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
	"strconv"
	"strings"
	"sync"

	"github.com/emad-elsaid/bui-go/kit"
)

// Ptr returns a pointer to v, for the optional option fields.
func Ptr[T any](v T) *T { return &v }

// Align is a label's text alignment.
type Align string

const (
	AlignLeft   Align = "left"
	AlignCenter Align = "center"
	AlignRight  Align = "right"
)

// Color is RGBA in 0..1.
type Color [4]float32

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
}

// Motion is the metadata Opts stores for a component's motion props.
type Motion struct {
	Initial    map[string]any
	Animate    map[string]any
	Transition map[string]any
}

func (o Opts) apply(n *kit.Node) {
	if o.Desc != "" {
		kit.SetStr(n, "description", o.Desc)
	}
	if o.Fixed {
		kit.SetNum(n, "weight", 0)
	} else if o.Weight != 0 {
		kit.SetNum(n, "weight", o.Weight)
	}
	if o.Fill {
		kit.SetNum(n, "fill", 1)
	}
	if o.Disabled {
		kit.SetNum(n, "enabled", 0)
	}
	if o.Hidden {
		kit.SetNum(n, "visible", 0)
	}
	if o.Events {
		kit.SetNum(n, "events", 1)
	}
	if o.ViewEvents {
		kit.SetNum(n, "viewevents", 1)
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

func newStack(typ string, o StackOpts, children []*kit.Node) *kit.Node {
	n := kit.NewNode(typ)
	o.apply(n)
	if o.Align {
		kit.SetNum(n, "align", 1)
	}
	if o.Spacing != nil {
		kit.SetNum(n, "spacing", float64(*o.Spacing))
	}
	if o.Padding != 0 {
		kit.SetNum(n, "padding", float64(o.Padding))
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

type binding struct {
	active bool
	prev   func(*kit.Node, int, any, float64, float64)
}

var (
	boundMu  sync.Mutex
	bindings = map[*kit.Context]*binding{}
)

func attach(n *kit.Node, h *handler) {
	if n == nil {
		return
	}
	// On() adds callbacks; a component's internal state lives in the same
	// handler, so merge non-zero fields instead of replacing it.
	if old, ok := n.RefOf().(*handler); ok && old != nil && old != h {
		mergeHandler(old, h)
		return
	}
	n.SetRef(h)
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
	n.SetRef(&handler{motionMeta: m})
}

func handlerOf(n *kit.Node) *handler {
	if n == nil {
		return nil
	}
	h, _ := n.RefOf().(*handler)
	return h
}

// Bind installs the ui event dispatcher on ctx. Calling it while bound
// only makes sure the dispatcher is active.
// Bind must run before the window loop starts, on the loop's thread;
// Unbind follows the same rule.
func Bind(ctx *kit.Context) {
	if ctx == nil {
		return
	}
	boundMu.Lock()
	if b, ok := bindings[ctx]; ok {
		b.active = true
		boundMu.Unlock()
		return
	}
	b := &binding{active: true, prev: ctx.Host.Emit}
	bindings[ctx] = b
	ctx.Host.Emit = func(n *kit.Node, kind int, ref any, a, c float64) {
		boundMu.Lock()
		active := b.active
		boundMu.Unlock()
		if active {
			dispatch(n, kind, ref, a, c)
		}
		if b.prev != nil {
			b.prev(n, kind, ref, a, c)
		}
	}
	boundMu.Unlock()
}

// Unbind stops event delivery for ctx and drops it from the registry.
// A window host installed after Bind keeps the inactive forwarder in
// its chain; bind again to resume.
func Unbind(ctx *kit.Context) {
	if ctx == nil {
		return
	}
	boundMu.Lock()
	if b, ok := bindings[ctx]; ok {
		b.active = false
		delete(bindings, ctx)
	}
	boundMu.Unlock()
}

func dispatch(n *kit.Node, kind int, ref any, a, b float64) {
	if kind == kit.EvCall {
		// a Bind hotkey or a menu item's Ref is the callable itself
		switch fn := ref.(type) {
		case func():
			if fn != nil {
				fn()
			}
		case func(any):
			if fn != nil {
				fn(n)
			}
		}
	}
	if kind == kit.EvArea && n != nil && n.Type() == "area" {
		if s := kit.ScreenOf(n); s != nil {
			if sh := handlerOf(s); sh != nil && sh.area != nil {
				sh.area(n, int(a), int(b))
			}
		}
	}
	h := handlerOf(n)
	if h == nil {
		return
	}
	switch kind {
	case kit.EvClick:
		if h.click != nil {
			h.click()
		}
	case kit.EvChange:
		if h.change != nil {
			h.change(n)
		}
		if h.changeArgs != nil {
			h.changeArgs(n, a, b)
		}
		if h.toggle != nil {
			h.toggle(a != 0)
		}
	case kit.EvToggle:
		if a < 0 && h.pin != nil {
			h.pin(b != 0)
			break
		}
		// real toggle columns mirror into the item; a = -1 is expand/collapse
		// and must not flip the last column
		if a >= 0 {
			if item := itemOfRef(ref); item != nil {
				if item.Toggles == nil {
					item.Toggles = map[string]bool{}
				}
				item.Toggles[colName(treeColumnsOf(n), int(a))] = b != 0
			}
		}
		if h.treeToggle != nil {
			h.treeToggle(n, ref, int(a), b != 0)
		}
	case kit.EvMove:
		if h.move != nil {
			h.move(int(a), int(b))
		}
	case kit.EvRename:
		if h.rename != nil {
			i := int(a)
			h.rename(n, i, eventText(n, i))
		}
	case kit.EvActivate:
		if h.activate != nil {
			h.activate(n, int(a))
		}
	case kit.EvSubmit:
		if h.submit != nil {
			h.submit(n, a, b)
		}
	case kit.EvBrowse:
		if h.browse != nil {
			h.browse(n)
		}
	case kit.EvView:
		if h.view != nil {
			h.view(n)
		}
	case kit.EvScroll:
		if h.scroll != nil {
			h.scroll(n, int(a), b)
		}
	case kit.EvConfigure:
		if h.configure != nil {
			h.configure(n, int(a), int(b))
		}
	case kit.EvArea:
		if h.area != nil {
			h.area(n, int(a), int(b))
		}
	case kit.EvResize:
		if h.resize != nil {
			h.resize(n, int(a), b != 0)
		}
	case kit.EvGesture:
		if h.gesture != nil {
			h.gesture(n, gestureKind(ref), a)
		}
	case kit.EvKey:
		if h.key != nil && n != nil {
			text, keysym := splitRaw(ref, "\t")
			h.key(n, text, keysym, int(a))
		}
	case kit.EvWheel:
		if h.wheel != nil {
			h.wheel(n, a, rawMods(ref))
		}
	case kit.EvPress:
		if h.press != nil {
			mods, button := rawParts(ref)
			h.press(n, mods, button, int(a), int(b))
		}
	case kit.EvRelease:
		if h.release != nil {
			mods, button := rawParts(ref)
			h.release(n, mods, button, int(a), int(b))
		}
	case kit.EvDouble:
		if h.double != nil {
			mods, button := rawParts(ref)
			h.double(n, mods, button, int(a), int(b))
		}
	case kit.EvMotion:
		if h.motion != nil {
			mods, _ := rawParts(ref)
			h.motion(n, mods, int(a), int(b))
		}
	case kit.EvEnter:
		if h.enter != nil {
			mods, _ := rawParts(ref)
			h.enter(n, mods)
		}
	case kit.EvLeave:
		if h.leave != nil {
			mods, _ := rawParts(ref)
			h.leave(n, mods)
		}
	case kit.EvKeyRelease:
		if h.keyRelease != nil && n != nil {
			_, keysym := splitRaw(ref, "\t")
			h.keyRelease(n, keysym, int(a))
		}
	}
}

// eventText is the text a rename reports: a tree row's label or the
// list item already renamed in the node.
func eventText(n *kit.Node, index int) string {
	if n == nil {
		return ""
	}
	if n.Type() == "tree" {
		if it := kit.TreeRow(n, index); it != nil {
			return it.Label()
		}
		return ""
	}
	if index >= 0 && index < len(n.Items.V) {
		return n.Items.V[index]
	}
	return ""
}

// splitRaw is the "text\tkeysym" raw-key ref.
func splitRaw(ref any, sep string) (string, string) {
	s, _ := ref.(string)
	if i := strings.Index(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):]
	}
	return "", s
}

// rawMods is the first field of a raw event's ref ("mods button ...").
func rawMods(ref any) int {
	s, _ := ref.(string)
	if f := strings.Fields(s); len(f) > 0 {
		v, _ := strconv.Atoi(f[0])
		return v
	}
	return 0
}

// rawParts is a raw pointer event's "mods button" ref.
func rawParts(ref any) (mods, button int) {
	s, _ := ref.(string)
	f := strings.Fields(s)
	if len(f) > 0 {
		mods, _ = strconv.Atoi(f[0])
	}
	if len(f) > 1 {
		button, _ = strconv.Atoi(f[1])
	}
	return mods, button
}

// gestureKind is EvGesture's ref "mods kind x y" -> kind.
func gestureKind(ref any) int {
	s, _ := ref.(string)
	if f := strings.Fields(s); len(f) > 1 {
		v, _ := strconv.Atoi(f[1])
		return v
	}
	return 0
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

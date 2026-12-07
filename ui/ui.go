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
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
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

type handler struct {
	click  func()
	change func(*kit.Node)
	toggle func(bool)
	pin    func(bool)
	move   func(from, to int)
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
	if n != nil {
		n.SetRef(h)
	}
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
			dispatch(n, kind, a, c)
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

func dispatch(n *kit.Node, kind int, a, b float64) {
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
		if h.toggle != nil {
			h.toggle(a != 0)
		}
	case kit.EvToggle:
		if h.pin != nil && a < 0 {
			h.pin(b != 0)
		}
	case kit.EvMove:
		if h.move != nil {
			h.move(int(a), int(b))
		}
	}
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

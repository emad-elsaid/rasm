// The core package: the shared foundation of the ui packages: options,
// event handlers and dispatcher, motion props and structural containers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// OneOption returns the zero value for none, the value for one, and panics for more.
func OneOption[T any](opts []T) T {
	if len(opts) > 1 {
		panic("bui: at most one options value")
	}
	if len(opts) == 1 {
		return opts[0]
	}
	var zero T

	return zero
}

// Align is a label's text alignment.
type Align string

// Label text alignments.
const (
	AlignLeft   Align = "left"
	AlignCenter Align = "center"
	AlignRight  Align = "right"
)

// Color is RGBA in 0..1.
type Color = kit.Color

// Color3 is an opaque RGB color.
func Color3(r, g, b float32) Color {
	return Color{r, g, b, 1}
}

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

	// Upstream's motion props, mounted on the kit engine at construction
	// (see mountMotion); MotionOf still returns the metadata.
	Initial    map[string]any
	Animate    map[string]any
	Transition map[string]any
}

// Motion is the metadata Opts stores for a component's motion props.
// Strings keep their relative op ("+=2"); units are not converted, because
// kit nodes store plain numbers. A track's units must agree (unitless
// matches any), else the property is not animated.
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

// NewStack builds one of the stack classes: column, row, split, box, grid.
func NewStack[T kit.Widget](create func() T, o StackOpts, children []*kit.Node) *kit.Node {
	n := create().BaseWidget()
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

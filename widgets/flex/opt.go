// SPDX-License-Identifier: GPL-3.0-or-later

package flex

import "github.com/emad-elsaid/rasm"

// Direction selects the main axis and its starting edge.
type Direction int

// Rows use the horizontal axis and columns use the vertical axis.
const (
	Row Direction = iota
	Column
	RowReverse
	ColumnReverse
)

// Wrapping controls line breaks and the cross-axis starting edge.
type Wrapping int

// WrapReverse starts lines at the opposite cross edge.
const (
	NoWrap Wrapping = iota
	Wrap
	WrapReverse
)

// Alignment positions items or distributes spare space between them.
type Alignment int

// Auto inherits the container alignment, which defaults to stretch for children.
const (
	Auto Alignment = iota
	Start
	End
	Center
	Stretch
	SpaceBetween
	SpaceAround
	SpaceEvenly
)

// Insets describes physical edge distances in pixels.
type Insets struct{ Top, Right, Bottom, Left float32 }

// ResolveItem adjusts a child’s rules for the current renderer and visible neighbors.
// The resolver must not mutate the tree or the supplied basis.
type ResolveItem func(rd *rasm.Renderer, prev, child, next *rasm.Base, item Item) Item

// Opt configures a horizontal, single-line container by default.
type Opt struct {
	rasm.Opt
	Resolve                           ResolveItem
	DefaultItem                       Item   // Rules for children without an override.
	Items                             []Item // Initial overrides in child order.
	Direction                         Direction
	Wrap                              Wrapping
	Justify, AlignItems, AlignContent Alignment
	Gap                               *int    // nil uses the theme gap; zero removes it.
	GapUnits                          float32 // Optional gap in layout units when Gap is nil.
	Padding                           Insets
	Join                              bool // Join adjacent controls and round only the exposed corners.
}

// Item describes a direct child. Zero grow and shrink keep its preferred size.
type Item struct {
	Grow, Shrink                             float32
	Basis                                    *float32 // nil uses the natural size; zero starts at zero pixels.
	MinWidth, MaxWidth, MinHeight, MaxHeight float32  // Zero maximum means unlimited.
	Margin                                   Insets
	AlignSelf                                Alignment
	Collapsed                                bool // Remove the item from sizing and leave an empty rectangle at its position.
	AutoStart                                bool // Absorb spare space before this item.
	Order                                    int
}

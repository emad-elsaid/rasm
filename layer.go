// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// LayerGroup identifies a group only by its address; use new(LayerGroup) or &group.
type LayerGroup byte

// Layer describes a mounted widget tree and its composable behavior.
type Layer struct {
	Widget   Widget
	Position LayerPosition
	Bounds   Rect
	Anchor   Widget
	Group    *LayerGroup
	// KeepAboveAnchor enforces anchor order among participating peers in the same group.
	KeepAboveAnchor bool

	// Active controls participation in layout, drawing and hit testing.
	Active func(*Base) bool
	// NotifyReady delays notification delivery until it returns true.
	NotifyReady func(*Base) bool
	// FramePriority stably orders layers through nonzero priority slots.
	FramePriority int
	Place         func(*Base, *Renderer)
	// Clip returns a clip rectangle in window coordinates.
	Clip func(*Context) image.Rectangle
	// AfterDraw runs after the layer's clip is popped.
	AfterDraw func(*Base, *Renderer)
	// OwnDamage opts out of layout damage tracking and automatic mount layout.
	OwnDamage bool

	// Passive excludes the layer from pointer hit testing.
	Passive bool
	// BlockInput blocks input behind the layer within its bounds.
	BlockInput bool
	// GrabOnly restricts input to an existing grab within the layer.
	GrabOnly bool

	// BeforeDetach runs once before unlinking, including recursive removal.
	BeforeDetach func(*Base)
	// OnDetach runs after the layer is unlinked and detached.
	OnDetach func(*Base)
}

func (l *Layer) root() *Base {
	return l.Widget.embeddedBase()
}

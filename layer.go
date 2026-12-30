// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// LayerGroup identifies a group only by its address; use new(LayerGroup) or &group.
type LayerGroup byte

// Layer describes a mounted widget tree and its composable behavior.
type Layer struct {
	Widget          Widget
	Position        LayerPosition
	Bounds          Rect
	Anchor          Widget
	Passive         bool
	Place           func(*Base, *Renderer)
	AfterDraw       func(*Base, *Renderer)
	OnDetach        func(*Base)
	Group           *LayerGroup
	Clip            func(*Context) image.Rectangle
	BlockInput      bool
	GrabOnly        bool
	OwnDamage       bool
	FramePriority   int
	KeepAboveAnchor bool
	// BeforeDetach runs once before unlinking, including recursive removal.
	BeforeDetach func(*Base)
	// Active determines whether the layer participates in layout and drawing.
	Active func(*Base) bool
	// NotifyReady reports whether notifications can be sent.
	NotifyReady func(*Base) bool
}

func (l *Layer) root() *Base {
	return BaseOf(l.Widget)
}

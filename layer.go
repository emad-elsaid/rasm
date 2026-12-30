// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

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
	Group           any
	Clip            func(*Context) image.Rectangle
	BlockInput      bool
	GrabOnly        bool
	WaitForBounds   bool
	OwnDamage       bool
	FramePriority   int
	KeepAboveAnchor bool
	OnRemove        func(*Base)
	Ready           func(*Base) bool
	AfterAnchor     bool
}

func (l *Layer) root() *Base { return BaseOf(l.Widget) }

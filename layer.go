// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LayerGroup identifies a group only by its address; use new(LayerGroup) or &group.
type LayerGroup byte

// LayerInput determines how a layer participates in input.
type LayerInput int

// Layer describes a mounted widget tree and its composable behavior.
type Layer struct {
	Widget       Widget
	Position     LayerPosition
	Anchor       Widget
	Group        *LayerGroup
	Input        LayerInput
	Bounds       Rect
	Place        func(*Base, *Renderer)
	BeforeDetach func(*Base)
	OnDetach     func(*Base)
}

// Layer input modes control hit testing and input capture.
const (
	LayerInteractive LayerInput = iota
	LayerPassive
	LayerBlock
	LayerGrab
	LayerModal
)

func (l *Layer) root() *Base {
	return l.Widget.embeddedBase()
}

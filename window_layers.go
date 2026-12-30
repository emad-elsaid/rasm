// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"slices"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

type windowLayers struct {
	Root         *Base
	viewport     rootViewport
	touchOverlay *Base
	Popups       PopupStack
	hoverLayer   HoverLayer
}

type layerKind int

const (
	rootLayer layerKind = iota
	headerLayer
	touchLayer
	hoverLayer
	popupLayer
)

// Layers draw independently of their anchors' clips.
func (l *windowLayers) layerRoot(n *Base) bool {
	return n == l.touchOverlay || n == BaseOf(l.hoverLayer) || slices.Contains(l.Popups.items, n)
}

// mounted preserves frame order, with passive hover before the popup stack.
func (l *windowLayers) mounted(yield func(*Base, layerKind) bool) {
	if l.Root != nil && !yield(l.Root, rootLayer) {
		return
	}

	if header := l.viewport.header; header != nil && !yield(header, headerLayer) {
		return
	}

	if l.touchOverlay != nil && !yield(l.touchOverlay, touchLayer) {
		return
	}

	if hover := BaseOf(l.hoverLayer); hover != nil && !yield(hover, hoverLayer) {
		return
	}

	for p := range l.Popups.active {
		if !yield(p, popupLayer) {
			return
		}
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	rd := frame.renderer
	l.viewport.draw(l.Root, frame.width, frame.height, rd)

	if layer := rd.Ctx.touchLayer(); layer != nil {
		DrawTree(layer, rd)
	}

	for p := range l.Popups.active {
		DrawTree(p, rd)
	}

	if l.hoverLayer != nil {
		DrawTree(l.hoverLayer, rd)
	}
}

func (l *windowLayers) hitAt(x, y int, lift DragOverlay) *Base {
	for _, p := range slices.Backward(l.Popups.items) {
		if p.Contains(x, y) {
			return Hit(p, x, y)
		}
	}

	if lift.Node == nil || y < scalar.IRound(l.viewport.headerH) && !lift.Node.IsWithin(l.viewport.header) {
		return l.viewport.hit(l.Root, x, y)
	}

	if hit := lift.hit(x, y); hit != nil {
		return hit
	}

	under := l.viewport.hit(l.Root, x, y)
	if under.IsWithin(lift.Node) {
		return nil
	}

	return under
}

func (l *windowLayers) inspectAt(x, y int) *Base {
	for _, p := range slices.Backward(l.Popups.items) {
		if n := deepest(p, x, y); n != nil {
			return n
		}
	}

	if header := l.viewport.header; header != nil && header.Contains(x, y) {
		return deepest(header, x, y)
	}

	return l.viewport.deepest(l.Root, x, y)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "slices"

// LayerStack orders the widget trees of a window. Use it through Context.Layers.
type LayerStack struct {
	ctx   *Context
	items []*Layer
}

// LayerPosition names a paint position.
type LayerPosition int

// Positions paint from back to front.
const (
	BeforeRoot LayerPosition = iota
	LayerRoot
	AfterRoot
	LayerHeader
	AfterHeader
	LayerTouch
	AfterTouch
	LayerPopup
	AfterPopups
	LayerHover
	AfterHover
	positionCount
)

// GroupAt returns the i-th widget in group in paint order.
func (s *LayerStack) GroupAt(group *LayerGroup, i int) *Base {
	if i < 0 {
		return nil
	}

	for _, item := range s.items {
		if item.Group == group {
			if i == 0 {
				return item.root()
			}

			i--
		}
	}

	return nil
}

// Bounds returns the window-relative placement override, or zero for automatic placement.
func (s *LayerStack) Bounds(w Widget) Rect {
	if item := s.entry(w); item != nil {
		return item.Bounds
	}

	return Rect{}
}

// Position returns the widget's position and absolute stack index, or -1 if absent.
func (s *LayerStack) Position(w Widget) (LayerPosition, int) {
	n := BaseOf(w)
	if n != nil {
		for i, item := range s.items {
			if item.root() == n {
				return item.Position, i
			}
		}
	}

	return 0, -1
}

// All visits initial roots and positions back to front, skipping departures.
func (s *LayerStack) All(yield func(*Base, LayerPosition) bool) {
	s.walk(func(item *Layer) bool { return yield(item.root(), item.Position) })
}

// Mount registers and mounts a copy of layer.
func (s *LayerStack) Mount(l Layer) bool {
	if !s.bound() || l.Position < 0 || l.Position >= positionCount || !l.Bounds.IsValid() {
		return false
	}

	n := InitWidget(l.Widget)
	if !s.bound() || n == nil {
		return false
	}

	if n.parent != nil || n.ctxRoot != nil || n.freed {
		return false
	}

	owner := BaseOf(l.Anchor)
	if l.Anchor != nil && (owner == nil || !s.live(owner)) {
		return false
	}

	if !s.order(&l, l.Position, owner) {
		return false
	}

	i := s.insertIndex(l.Position, true)

	s.items = slices.Concat(s.items[:i], []*Layer{&l}, s.items[i:])

	if owner == nil {
		n.ctxRoot = s.ctx
	} else {
		n.parent = owner
	}

	s.ctx.mountTree(n)

	if !s.bound() || s.entry(n) != &l || !s.live(n) {
		return false
	}

	s.changed(false)

	return s.bound() && s.entry(n) == &l && s.live(n)
}

// Remove unlinks and detaches the widget.
func (s *LayerStack) Remove(w Widget) bool {
	item := s.entry(w)
	if !s.owned() || item == nil {
		return false
	}

	n := item.root()
	if before := item.BeforeDetach; before != nil {
		item.BeforeDetach = nil

		before(n)

		if s.entry(n) != item {
			return true
		}
	}

	s.unlink(n)
	s.ctx.detachRoot(n)

	if item.OnDetach != nil {
		item.OnDetach(n)
	}

	s.changed(false)

	return true
}

// Raise moves a widget to the front of its position without crossing its descendants.
func (s *LayerStack) Raise(w Widget) bool {
	return s.move(w, -1, true)
}

// Lower moves a widget to the back of its position without crossing its ancestors.
func (s *LayerStack) Lower(w Widget) bool {
	return s.move(w, -1, false)
}

// SetPosition changes paint order without changing behavior or anchor.
func (s *LayerStack) SetPosition(w Widget, to LayerPosition) bool {
	if to < 0 || to >= positionCount {
		return false
	}

	return s.move(w, to, true)
}

// SetBounds overrides placement in window pixels. A zero rectangle restores automatic placement.
func (s *LayerStack) SetBounds(w Widget, bounds Rect) bool {
	item := s.entry(w)
	if !s.bound() || item == nil || !bounds.IsValid() {
		return false
	}

	if item.Bounds != bounds {
		item.Bounds = bounds

		s.changed(false)
	}

	return true
}

func (s *LayerStack) entry(w Widget) *Layer {
	_, i := s.Position(w)
	if i < 0 {
		return nil
	}

	return s.items[i]
}

func (s *LayerStack) owned() bool {
	return s.ctx != nil && &s.ctx.Layers == s
}

func (s *LayerStack) bound() bool {
	return s.owned() && !s.ctx.closed
}

func (s *LayerStack) automatic(group *LayerGroup) *Base {
	if n := s.GroupAt(group, 0); n != nil && s.Bounds(n) == (Rect{}) {
		return n
	}

	return nil
}

func (s *LayerStack) containing(n *Base) *Base {
	for ; n != nil; n = n.parent {
		if _, i := s.Position(n); i >= 0 {
			return n
		}
	}

	return nil
}

func (s *LayerStack) live(n *Base) bool {
	for ; n != nil; n = n.parent {
		if n.freed || n.Detaching() {
			return false
		}

		_, i := s.Position(n)
		if n.parent == nil {
			return i >= 0 && n.ctxRoot == s.ctx
		}

		if i < 0 && n != s.ctx.Modal && n.parent.ChildIndex(n) < 0 {
			return false
		}
	}

	return false
}

func (s *LayerStack) changed(full bool) {
	if s.bound() {
		if full {
			s.ctx.FullDirty = true
		}

		s.ctx.LayoutDirty = true
		s.ctx.reflow = true
		s.ctx.Request()
	}
}

func (s *LayerStack) unlink(n *Base) {
	_, i := s.Position(n)
	if i < 0 {
		return
	}

	if i == len(s.items)-1 {
		s.items[i] = nil
		s.items = s.items[:i:i]
	} else {
		s.items = slices.Concat(s.items[:i], s.items[i+1:])
	}
}

func (s *LayerStack) walk(yield func(*Layer) bool) {
	for i, item := range s.items {
		if item == nil {
			continue
		}

		if i < len(s.items) && s.items[i] == item || s.entry(item.Widget) == item {
			if !yield(item) {
				return
			}
		}
	}
}

func (s *LayerStack) order(item *Layer, to LayerPosition, owner *Base) bool {
	if item.Group == nil {
		return true
	}

	for _, peer := range s.items {
		if peer == item || peer.Group != item.Group {
			continue
		}

		if peer.Position < to && peer.root().IsWithin(item.root()) ||
			peer.Position > to && owner.IsWithin(peer.root()) {
			return false
		}
	}

	return true
}

func (s *LayerStack) insertIndex(pos LayerPosition, front bool) int {
	i := 0
	for i < len(s.items) && (s.items[i].Position < pos || front && s.items[i].Position == pos) {
		i++
	}

	return i
}

func (s *LayerStack) move(w Widget, to LayerPosition, front bool) bool {
	from, i := s.Position(w)
	if !s.bound() || i < 0 {
		return false
	}

	item := s.items[i]

	if to < 0 {
		to = from
	}

	target := s.insertIndex(to, front)
	if to == from && (target == i || target == i+1) {
		return true
	}

	if !s.order(item, to, item.root().parent) {
		return false
	}

	for _, peer := range s.items {
		if peer == item || peer.Position != to {
			continue
		}

		if front && peer.root().IsWithin(item.root()) || !front && item.root().IsWithin(peer.root()) {
			return false
		}
	}

	if target < i {
		s.items = slices.Concat(s.items[:target], s.items[i:i+1], s.items[target:i], s.items[i+1:])
	} else if target > i+1 {
		s.items = slices.Concat(s.items[:i], s.items[i+1:target], s.items[i:i+1], s.items[target:])
	}

	item.Position = to

	s.changed(true)

	return true
}

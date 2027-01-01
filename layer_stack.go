// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"iter"
	"slices"
)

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
	if item := s.groupEntry(group, i); item != nil {
		return item.root()
	}

	return nil
}

// Modal returns the frontmost modal layer root, or nil.
func (s *LayerStack) Modal() *Base {
	if s.owned() {
		for _, item := range slices.Backward(s.items) {
			if item.Input == LayerModal {
				return item.root()
			}
		}
	}

	return nil
}

// Bounds returns the window-relative placement override, or zero for automatic placement.
func (s *LayerStack) Bounds(w Widget) Rect {
	if _, i := s.Position(w); i >= 0 {
		return s.items[i].Bounds
	}

	return Rect{}
}

// Position returns the widget's position and absolute stack index, or -1 if absent.
func (s *LayerStack) Position(w Widget) (LayerPosition, int) {
	n := BaseOf(w)
	if s.owned() && n != nil {
		for i, item := range s.items {
			if item.root() == n {
				return item.Position, i
			}
		}
	}

	return 0, -1
}

// All visits surviving roots in initial paint order with their current positions.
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
	if l.Input == LayerModal && s.ctx.Focus != nil && !s.acquireModal(&l, owner) {
		return false
	}

	if l.Anchor != nil && !s.live(owner) {
		return false
	}

	i := s.insertIndex(&l, l.Position, true, owner)
	if i < 0 {
		return false
	}

	s.items = slices.Concat(s.items[:i], []*Layer{&l}, s.items[i:])

	if owner == nil {
		n.ctxRoot = s.ctx
	} else {
		n.parent = owner
	}

	s.ctx.mountTree(n)

	if !s.bound() || !s.contains(i, &l) || !s.live(n) {
		return false
	}

	if l.Input == LayerModal {
		s.ctx.Cancel(0)

		if !s.bound() || !s.contains(i, &l) || !s.live(n) {
			return false
		}
	}

	s.changed(false)

	return s.bound() && s.contains(i, &l) && s.live(n)
}

// Remove unlinks and detaches the widget.
func (s *LayerStack) Remove(w Widget) bool {
	_, i := s.Position(w)
	if i < 0 {
		return false
	}

	item := s.items[i]
	n := item.root()

	if before := item.BeforeDetach; before != nil {
		item.BeforeDetach = nil

		before(n)

		_, i = s.Position(n)
		if i < 0 || s.items[i] != item {
			return true
		}
	}

	if i == len(s.items)-1 {
		s.items[i] = nil
		s.items = s.items[:i:i]
	} else {
		s.items = slices.Concat(s.items[:i], s.items[i+1:])
	}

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
	_, i := s.Position(w)
	if !s.bound() || i < 0 || !bounds.IsValid() {
		return false
	}

	item := s.items[i]
	if item.Bounds != bounds {
		item.Bounds = bounds

		s.changed(false)
	}

	return true
}

func (s *LayerStack) groupEntry(group *LayerGroup, i int) *Layer {
	if !s.owned() || i < 0 {
		return nil
	}

	for _, item := range s.items {
		if item.Group == group {
			if i == 0 {
				return item
			}

			i--
		}
	}

	return nil
}

func (s *LayerStack) allows(n *Base) bool {
	modal := s.Modal()

	return modal == nil || n.IsWithin(modal)
}

func (s *LayerStack) inputLineage(n *Base) iter.Seq[*Base] {
	modal := s.Modal()
	if modal == nil {
		return n.Lineage()
	}

	return func(yield func(*Base) bool) {
		for p := range n.Lineage() {
			if !p.IsWithin(modal) || !yield(p) {
				return
			}
		}
	}
}

func (s *LayerStack) acquireModal(l *Layer, owner *Base) bool {
	if l.Anchor != nil && (!s.live(owner) || s.insertIndex(l, l.Position, true, owner) < 0) {
		return false
	}

	modal, tool := s.Modal(), s.ctx.Modal
	s.ctx.EndEdit(true)

	if !s.bound() || s.ctx.Focus != nil || s.Modal() != modal || s.ctx.Modal != tool {
		return false
	}

	n := l.root()

	return n.parent == nil && n.ctxRoot == nil && !n.freed
}

func (s *LayerStack) owned() bool {
	return s.ctx != nil && &s.ctx.Layers == s
}

func (s *LayerStack) bound() bool {
	return s.owned() && !s.ctx.closed
}

func (s *LayerStack) automatic(group *LayerGroup) *Base {
	if item := s.groupEntry(group, 0); item != nil && item.Bounds == (Rect{}) {
		return item.root()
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

func (s *LayerStack) walk(yield func(*Layer) bool) {
	if !s.owned() {
		return
	}

	for i, item := range s.items {
		if s.contains(i, item) && !yield(item) {
			return
		}
	}
}

func (s *LayerStack) contains(i int, item *Layer) bool {
	return item != nil && (i < len(s.items) && s.items[i] == item || slices.Contains(s.items, item))
}

func (s *LayerStack) insertIndex(item *Layer, pos LayerPosition, front bool, owner *Base) int {
	i := 0

	for _, peer := range s.items {
		behind := peer.Position < pos || front && peer.Position == pos
		if behind {
			i++
		}

		if peer == item || peer.Position != pos && (item.Group == nil || peer.Group != item.Group) {
			continue
		}

		if behind && peer.root().IsWithin(item.root()) || !behind && owner.IsWithin(peer.root()) {
			return -1
		}
	}

	return i
}

func (s *LayerStack) move(w Widget, to LayerPosition, front bool) bool {
	from, i := s.Position(w)
	if !s.bound() || i < 0 {
		return false
	}

	if from == to {
		return true
	}

	item := s.items[i]

	if to < 0 {
		to = from
	}

	target := s.insertIndex(item, to, front, item.root().parent)
	if target < 0 {
		return false
	}

	if to == from && (target == i || target == i+1) {
		return true
	}

	if target > i {
		target--
	}

	items := slices.Clone(s.items)

	items = slices.Delete(items, i, i+1)
	s.items = slices.Insert(items, target, item)
	item.Position = to

	s.changed(true)

	return true
}

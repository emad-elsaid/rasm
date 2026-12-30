// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"iter"
	"slices"
)

// LayerStack orders the widget trees of a window. Use it through Context.Layers.
type LayerStack struct {
	ctx    *Context
	groups [positionCount][]*Layer
}

// LayerPosition names a paint position.
type LayerPosition int

// Positions paint from back to front. Add and AddPassive default to AfterHeader.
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

// Len returns the number of registered widgets at pos.
func (s *LayerStack) Len(pos LayerPosition) int {
	if pos < 0 || pos >= positionCount {
		return 0
	}

	return len(s.groups[pos])
}

// At returns the widget at index i from the back of pos, or nil outside the stack.
func (s *LayerStack) At(pos LayerPosition, i int) *Base {
	if i < 0 || i >= s.Len(pos) {
		return nil
	}

	return s.groups[pos][i].root()
}

// GroupAt returns the i-th widget in group in paint order.
func (s *LayerStack) GroupAt(group *LayerGroup, i int) *Base {
	if item := s.findGroup(group, i); item != nil {
		return item.root()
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

// Lookup returns a copy of the registered layer with Group omitted.
func (s *LayerStack) Lookup(w Widget) (Layer, bool) {
	if item := s.entry(w); item != nil {
		result := *item

		result.Group = nil

		return result, true
	}

	return Layer{}, false
}

// Position returns the widget's position and index, or an index of -1 if absent.
func (s *LayerStack) Position(w Widget) (LayerPosition, int) {
	n := BaseOf(w)
	if n == nil {
		return 0, -1
	}

	for pos := range positionCount {
		for i, item := range s.groups[pos] {
			if item.root() == n {
				return pos, i
			}
		}
	}

	return 0, -1
}

// All visits initial roots and positions back to front, skipping departures.
func (s *LayerStack) All(yield func(*Base, LayerPosition) bool) {
	s.walk(func(item *Layer, pos LayerPosition) bool { return yield(item.root(), pos) })
}

// Add mounts a detached widget after the header.
func (s *LayerStack) Add(w Widget) bool {
	return s.AddAt(w, AfterHeader)
}

// AddPassive mounts a widget after the header without intercepting pointer input.
func (s *LayerStack) AddPassive(w Widget) bool {
	return s.AddPassiveAt(w, AfterHeader)
}

// AddAt mounts a widget, optionally tying its lifetime to an anchor.
func (s *LayerStack) AddAt(w Widget, pos LayerPosition, anchor ...Widget) bool {
	return s.addLayer(w, pos, false, anchor)
}

// AddPassiveAt mounts a pointer-transparent widget.
func (s *LayerStack) AddPassiveAt(w Widget, pos LayerPosition, anchor ...Widget) bool {
	return s.addLayer(w, pos, true, anchor)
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

	if !s.groupOrder(&l, l.Position, owner) {
		return false
	}

	s.groups[l.Position] = append(s.groups[l.Position], &l)
	if owner == nil {
		n.ctxRoot = s.ctx
	} else {
		n.parent = owner
	}

	s.ctx.mountTree(n)

	if !s.bound() || s.entry(n) != &l || !s.live(n) {
		return false
	}

	if l.OwnDamage {
		s.ctx.Request()
	} else {
		s.changed(l.AfterDraw != nil)
	}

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

	if item.OwnDamage && s.bound() {
		s.ctx.Request()
	} else if !item.OwnDamage {
		s.changed(true)
	}

	return true
}

// Raise moves a widget to the front of its position without crossing its descendants.
func (s *LayerStack) Raise(w Widget) bool {
	return s.move(w, true)
}

// Lower moves a widget to the back of its position without crossing its ancestors.
func (s *LayerStack) Lower(w Widget) bool {
	return s.move(w, false)
}

// SetPosition changes paint order without changing behavior or anchor.
func (s *LayerStack) SetPosition(w Widget, to LayerPosition) bool {
	from, i := s.Position(w)
	if !s.bound() || i < 0 || to < 0 || to >= positionCount {
		return false
	}

	if from == to {
		return s.Raise(w)
	}

	item := s.groups[from][i]
	if !s.canMove(item, to, true) {
		return false
	}

	items := s.groups[from]

	s.groups[from] = slices.Concat(items[:i], items[i+1:])
	item.Position = to
	s.groups[to] = append(s.groups[to], item)
	s.changed(true)

	return true
}

// SetBounds overrides placement in window pixels. A zero rectangle restores automatic placement.
func (s *LayerStack) SetBounds(w Widget, bounds Rect) bool {
	item := s.entry(w)
	if !s.bound() || item == nil || !bounds.IsValid() {
		return false
	}

	if item.Bounds != bounds {
		item.Bounds = bounds

		s.changed(item.AfterDraw != nil && !item.OwnDamage)
	}

	return true
}

func (s *LayerStack) addLayer(w Widget, pos LayerPosition, passive bool, anchor []Widget) bool {
	if len(anchor) > 1 {
		return false
	}

	l := Layer{Widget: w, Position: pos, Passive: passive}
	if len(anchor) == 1 {
		l.Anchor = anchor[0]
		if BaseOf(l.Anchor) == nil {
			return false
		}
	}

	return s.Mount(l)
}

func (s *LayerStack) entry(w Widget) *Layer {
	pos, i := s.Position(w)
	if i < 0 {
		return nil
	}

	return s.groups[pos][i]
}

func (s *LayerStack) owned() bool {
	return s.ctx != nil && &s.ctx.Layers == s
}

func (s *LayerStack) bound() bool {
	return s.owned() && !s.ctx.closed
}

func (s *LayerStack) byGroup(group *LayerGroup) iter.Seq2[*Layer, LayerPosition] {
	return func(yield func(*Layer, LayerPosition) bool) {
		s.walk(func(item *Layer, pos LayerPosition) bool { return item.Group != group || yield(item, pos) })
	}
}

func (s *LayerStack) findGroup(group *LayerGroup, i int) *Layer {
	if i < 0 {
		return nil
	}

	for pos := range positionCount {
		for _, item := range s.groups[pos] {
			if item.Group == group {
				if i == 0 {
					return item
				}

				i--
			}
		}
	}

	return nil
}

func (s *LayerStack) automatic(group *LayerGroup) *Base {
	if item := s.findGroup(group, 0); item != nil && item.Bounds == (Rect{}) {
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

func (s *LayerStack) unlink(n *Base) {
	pos, i := s.Position(n)
	if i >= 0 {
		items := s.groups[pos]
		if i == len(items)-1 {
			items[i] = nil
			s.groups[pos] = items[:i:i]
		} else {
			s.groups[pos] = slices.Concat(items[:i], items[i+1:])
		}
	}
}

func (s *LayerStack) walk(yield func(*Layer, LayerPosition) bool) {
	groups := s.groups

	for pos := range positionCount {
		for i, item := range groups[pos] {
			if item != nil && s.present(item, pos, i) && !yield(item, pos) {
				return
			}
		}
	}
}

func (s *LayerStack) interactive(yield func(*Layer) bool) {
	groups := s.groups

	for pos := positionCount - 1; pos >= 0; pos-- {
		for i, item := range slices.Backward(groups[pos]) {
			if item != nil && !item.Passive && s.present(item, pos, i) && !yield(item) {
				return
			}
		}
	}
}

func (s *LayerStack) present(item *Layer, pos LayerPosition, i int) bool {
	return i < len(s.groups[pos]) && s.groups[pos][i] == item || s.entry(item.Widget) == item
}

func (s *LayerStack) canMove(item *Layer, to LayerPosition, front bool) bool {
	for _, peer := range s.groups[to] {
		if peer == item {
			continue
		}

		if front && peer.root().IsWithin(item.root()) || !front && item.root().IsWithin(peer.root()) {
			return false
		}
	}

	return s.groupOrder(item, to, item.root().parent)
}

func (s *LayerStack) groupOrder(item *Layer, to LayerPosition, owner *Base) bool {
	if !item.KeepAboveAnchor {
		return true
	}

	for peer, pos := range s.byGroup(item.Group) {
		if peer == item || !peer.KeepAboveAnchor {
			continue
		}

		aboveDescendant := pos < to && peer.root().IsWithin(item.root())
		belowAnchor := pos > to && owner.IsWithin(peer.root())

		if aboveDescendant || belowAnchor {
			return false
		}
	}

	return true
}

func (s *LayerStack) move(w Widget, front bool) bool {
	pos, from := s.Position(w)
	if !s.bound() || from < 0 {
		return false
	}

	to := 0
	if front {
		to = s.Len(pos) - 1
	}

	if from != to {
		if !s.canMove(s.groups[pos][from], pos, front) {
			return false
		}

		items := slices.Clone(s.groups[pos])
		item := items[from]

		s.groups[pos] = slices.Insert(slices.Delete(items, from, from+1), to, item)
		s.changed(true)
	}

	return true
}

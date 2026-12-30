// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "slices"

// LayerStack orders the widget trees of a window. Use it through Context.Layers.
type LayerStack struct {
	ctx    *Context
	groups [positionCount][]layer
}

type layer struct {
	root    *Base
	bounds  Rect
	passive bool
}

// LayerPosition identifies a stable position even when its neighbors are absent.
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

	return s.groups[pos][i].root
}

// Position returns the widget's position and index, or an index of -1 if absent.
func (s *LayerStack) Position(w Widget) (LayerPosition, int) {
	n := BaseOf(w)

	for pos := range positionCount {
		for i, item := range s.groups[pos] {
			if item.root == n {
				return pos, i
			}
		}
	}

	return 0, -1
}

// All visits registered roots from back to front, including passive layers.
func (s *LayerStack) All(yield func(*Base, LayerPosition) bool) {
	s.walk(nil, func(item layer, pos LayerPosition) bool { return yield(item.root, pos) })
}

// AppRoots visits app widgets from back to front, including passive layers.
func (s *LayerStack) AppRoots(yield func(*Base) bool) {
	for root, pos := range s.All {
		if pos.custom() && !yield(root) {
			return
		}
	}
}

// Add mounts a detached widget after the header.
func (s *LayerStack) Add(w Widget) bool {
	return s.AddAt(w, AfterHeader)
}

// AddPassive mounts a widget after the header without intercepting pointer input.
func (s *LayerStack) AddPassive(w Widget) bool {
	return s.AddPassiveAt(w, AfterHeader)
}

// AddAt mounts a widget in front of its peers, optionally tying its lifetime to an anchor.
func (s *LayerStack) AddAt(w Widget, pos LayerPosition, anchor ...Widget) bool {
	return s.mount(w, pos, false, anchor)
}

// AddPassiveAt mounts a pointer-transparent widget. A hover layer takes its provider as anchor.
func (s *LayerStack) AddPassiveAt(w Widget, pos LayerPosition, anchor ...Widget) bool {
	return s.mount(w, pos, true, anchor)
}

// Remove detaches app widgets for reuse and dismisses built-in overlays.
func (s *LayerStack) Remove(w Widget) bool {
	pos, i := s.Position(w)
	if !s.bound() || i < 0 {
		return false
	}

	n := s.At(pos, i)
	if n.parent != nil && !pos.custom() {
		s.ctx.releaseLayer(n)
	} else {
		s.unlink(n)
		s.ctx.detachRoot(n)
		s.changed()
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

// SetPosition moves an app widget in front of its new peers.
func (s *LayerStack) SetPosition(w Widget, to LayerPosition) bool {
	from, i := s.Position(w)
	if !s.bound() || i < 0 || !from.custom() || !to.custom() {
		return false
	}

	if from == to {
		return s.Raise(w)
	}

	item := s.groups[from][i]
	if !s.canMove(item.root, to, true) {
		return false
	}

	s.unlink(item.root)

	s.groups[to] = append(s.groups[to], item)
	s.changed()

	return true
}

// SetBounds sets window-relative pixel bounds. The zero rectangle restores full-window layout.
func (s *LayerStack) SetBounds(w Widget, bounds Rect) bool {
	pos, i := s.Position(w)
	if !s.bound() || i < 0 || !pos.custom() || !bounds.IsValid() {
		return false
	}

	item := &s.groups[pos][i]
	if item.bounds != bounds {
		item.bounds = bounds
		s.ctx.LayoutDirty = true
		s.ctx.reflow = true
		s.ctx.Request()
	}

	return true
}

func (p LayerPosition) custom() bool {
	switch p {
	case BeforeRoot, AfterRoot, AfterHeader, AfterTouch, AfterPopups, AfterHover:
		return true
	default:
		return false
	}
}

func (s *LayerStack) bound() bool {
	return s.ctx != nil && !s.ctx.closed && &s.ctx.Layers == s
}

func (s *LayerStack) hasApps() bool {
	for pos := range positionCount {
		if pos.custom() && s.Len(pos) != 0 {
			return true
		}
	}

	return false
}

func (s *LayerStack) appRoot(n *Base) *Base {
	for ; n != nil; n = n.parent {
		if pos, i := s.Position(n); i >= 0 {
			if pos.custom() {
				return n
			}

			return nil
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

func (s *LayerStack) changed() {
	if s.bound() {
		s.ctx.LayoutDirty = true
		s.ctx.FullDirty = true
		s.ctx.reflow = true
		s.ctx.Request()
	}
}

func (s *LayerStack) mount(w Widget, pos LayerPosition, passive bool, anchor []Widget) bool {
	if !s.bound() || pos < 0 || pos >= positionCount || len(anchor) > 1 {
		return false
	}

	ctx := s.ctx
	n := InitWidget(w)

	if ctx.closed || n == nil || n.parent != nil || n.ctxRoot != nil {
		return false
	}

	var owner *Base

	if len(anchor) == 1 {
		owner = BaseOf(anchor[0])
		if !s.live(owner) {
			return false
		}
	}

	if !ctx.acceptsLayer(pos, n, owner, passive) {
		return false
	}

	s.groups[pos] = append(s.groups[pos], layer{root: n, passive: passive})
	if owner == nil {
		n.ctxRoot = ctx
	} else {
		n.parent = owner
	}

	ctx.mountTree(n)

	if current, i := s.Position(n); current != pos || i < 0 {
		return false
	}

	ctx.layerMounted(pos, n)

	current, i := s.Position(n)

	return current == pos && i >= 0
}

func (s *LayerStack) unlink(n *Base) {
	pos, i := s.Position(n)
	if i < 0 {
		return
	}

	items := s.groups[pos]
	if pos.custom() {
		s.groups[pos] = slices.Concat(items[:i], items[i+1:])
	} else {
		s.groups[pos] = slices.Delete(items, i, i+1)
	}
}

// Snapshot app order across callbacks; built-in slots can be replaced during a walk.
func (s *LayerStack) walk(order func(LayerPosition) LayerPosition, yield func(layer, LayerPosition) bool) {
	groups := s.groups

	for pos := range positionCount {
		if order != nil {
			pos = order(pos)
		}

		items := groups[pos]
		if !pos.custom() {
			items = s.groups[pos]
		}

		for i, item := range items {
			if item.root != s.At(pos, i) {
				if current, index := s.Position(item.root); current != pos || index < 0 {
					continue
				}
			}

			if item.root != nil && !yield(item, pos) {
				return
			}
		}
	}
}

func (s *LayerStack) interactive(yield func(*Base, LayerPosition) bool) {
	ctx := s.ctx
	for pos := AfterHover; pos >= BeforeRoot && s.ctx != nil; pos-- {
		for _, item := range slices.Backward(s.groups[pos]) {
			if item.passive || item.root == nil || item.root.Ctx() != ctx {
				continue
			}

			if !yield(item.root, pos) {
				return
			}
		}
	}
}

func (s *LayerStack) canMove(root *Base, pos LayerPosition, front bool) bool {
	for _, item := range s.groups[pos] {
		if item.root == root {
			continue
		}

		if front && item.root.IsWithin(root) || !front && root.IsWithin(item.root) {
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
		if !s.canMove(s.At(pos, from), pos, front) {
			return false
		}

		items := slices.Clone(s.groups[pos])
		item := items[from]

		s.groups[pos] = slices.Insert(slices.Delete(items, from, from+1), to, item)
		s.changed()
	}

	return true
}

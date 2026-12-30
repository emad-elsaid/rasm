// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"iter"
	"slices"
)

// LayerStack orders the widget trees of a window. Use it through Context.Layers.
type LayerStack struct {
	ctx    *Context
	groups [positionCount][]layer
}

type layer struct {
	root    *Base
	role    LayerRole
	bounds  Rect
	passive bool
}

// LayerPosition names a paint position.
type LayerPosition int

// LayerRole selects a layer's lifecycle and automatic placement behavior.
type LayerRole int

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

// Roles select lifecycle and automatic placement behavior independently of position.
const (
	FillRole LayerRole = iota
	RootRole
	HeaderRole
	TouchRole
	PopupRole
	HoverRole
	roleCount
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

// RoleAt returns the i-th widget registered for role in current paint order.
func (s *LayerStack) RoleAt(role LayerRole, i int) *Base {
	item := s.findRole(role, i)
	if item != nil {
		return item.root
	}

	return nil
}

// Bounds returns the window-relative placement override, or zero for automatic placement.
func (s *LayerStack) Bounds(w Widget) Rect {
	if pos, i := s.Position(w); i >= 0 {
		return s.groups[pos][i].bounds
	}

	return Rect{}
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

// All visits initial roots and positions back to front, including passive layers, skipping departures.
func (s *LayerStack) All(yield func(*Base, LayerPosition) bool) {
	s.walk(func(item layer, pos LayerPosition) bool { return yield(item.root, pos) })
}

// Add mounts a detached widget after the header.
func (s *LayerStack) Add(w Widget) bool {
	return s.AddAt(w, AfterHeader, FillRole)
}

// AddPassive mounts a widget after the header without intercepting pointer input.
func (s *LayerStack) AddPassive(w Widget) bool {
	return s.AddPassiveAt(w, AfterHeader, FillRole)
}

// AddAt mounts a widget for a role, optionally tying its lifetime to an anchor.
func (s *LayerStack) AddAt(w Widget, pos LayerPosition, role LayerRole, anchor ...Widget) bool {
	return s.mount(w, pos, role, false, anchor)
}

// AddPassiveAt mounts a pointer-transparent widget. A hover layer takes its provider as anchor.
func (s *LayerStack) AddPassiveAt(w Widget, pos LayerPosition, role LayerRole, anchor ...Widget) bool {
	return s.mount(w, pos, role, true, anchor)
}

// Remove detaches the widget or runs the dismissal behavior of its registered role.
func (s *LayerStack) Remove(w Widget) bool {
	pos, i := s.Position(w)
	if !s.bound() || i < 0 {
		return false
	}

	s.ctx.removeLayer(s.groups[pos][i])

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

// SetPosition changes paint order without changing the registered role or anchor.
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

	s.groups[from] = slices.Concat(s.groups[from][:i], s.groups[from][i+1:])

	s.groups[to] = append(s.groups[to], item)
	s.changed()

	return true
}

// SetBounds overrides placement in window pixels. A zero rectangle restores automatic placement.
func (s *LayerStack) SetBounds(w Widget, bounds Rect) bool {
	pos, i := s.Position(w)
	if !s.bound() || i < 0 || !bounds.IsValid() {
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

func (s *LayerStack) bound() bool {
	return s.ctx != nil && !s.ctx.closed && &s.ctx.Layers == s
}

func (s *LayerStack) findRole(role LayerRole, i int) *layer {
	if i < 0 {
		return nil
	}

	for pos := range positionCount {
		for j := range s.groups[pos] {
			item := &s.groups[pos][j]
			if item.role == role {
				if i == 0 {
					return item
				}

				i--
			}
		}
	}

	return nil
}

func (s *LayerStack) byRole(role LayerRole) iter.Seq2[layer, LayerPosition] {
	return func(yield func(layer, LayerPosition) bool) {
		s.walk(func(item layer, pos LayerPosition) bool {
			return item.role != role || yield(item, pos)
		})
	}
}

func (s *LayerStack) automatic(role LayerRole) *Base {
	item := s.findRole(role, 0)
	if item != nil && item.bounds == (Rect{}) {
		return item.root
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

func (s *LayerStack) changed() {
	if s.bound() {
		s.ctx.LayoutDirty = true
		s.ctx.FullDirty = true
		s.ctx.reflow = true
		s.ctx.Request()
	}
}

func (s *LayerStack) mount(w Widget, pos LayerPosition, role LayerRole, passive bool, anchor []Widget) bool {
	if !s.bound() || len(anchor) > 1 {
		return false
	}

	if pos < 0 || pos >= positionCount || role < 0 || role >= roleCount {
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

	if !ctx.acceptsLayer(pos, role, n, owner, passive) {
		return false
	}

	s.groups[pos] = append(s.groups[pos], layer{root: n, role: role, passive: passive})

	if owner == nil {
		n.ctxRoot = ctx
	} else {
		n.parent = owner
	}

	ctx.mountTree(n)

	if _, i := s.Position(n); i < 0 {
		return false
	}

	ctx.layerMounted(role, n)

	_, i := s.Position(n)

	return i >= 0
}

func (s *LayerStack) unlink(n *Base) {
	pos, i := s.Position(n)
	if i < 0 {
		return
	}

	items := s.groups[pos]
	if i == len(items)-1 {
		items[i] = layer{}
		s.groups[pos] = items[:i:i]

		return
	}

	s.groups[pos] = slices.Concat(items[:i], items[i+1:])
}

// Preserve the starting order across callbacks and skip departed entries.
func (s *LayerStack) walk(yield func(layer, LayerPosition) bool) {
	groups := s.groups

	for pos := range positionCount {
		for i, item := range groups[pos] {
			if s.present(item.root, pos, i) && !yield(item, pos) {
				return
			}
		}
	}
}

func (s *LayerStack) present(n *Base, pos LayerPosition, i int) bool {
	if n == nil || n == s.At(pos, i) {
		return n != nil
	}

	_, index := s.Position(n)

	return index >= 0
}

func (s *LayerStack) interactive(yield func(layer) bool) {
	groups := s.groups

	for pos := positionCount - 1; pos >= 0; pos-- {
		for i, item := range slices.Backward(groups[pos]) {
			if !item.passive && s.present(item.root, pos, i) && !yield(item) {
				return
			}
		}
	}
}

func (s *LayerStack) canMove(item layer, to LayerPosition, front bool) bool {
	for _, peer := range s.groups[to] {
		if peer.root == item.root {
			continue
		}

		if front && peer.root.IsWithin(item.root) || !front && item.root.IsWithin(peer.root) {
			return false
		}
	}

	return s.ctx.canMoveLayer(item, to)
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
		s.changed()
	}

	return true
}

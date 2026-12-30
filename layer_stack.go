// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "slices"

// LayerStack orders the widget trees of a window. Use it through Context.Layers.
type LayerStack struct {
	ctx     *Context
	groups  [positionCount][]*Base
	policy  map[*Base]layerPolicy
	opening *Base
}

type layerPolicy struct {
	bounds   Rect
	passive  bool
	position LayerPosition
}

// LayerPosition identifies a stable position even when the neighboring widget is absent.
type LayerPosition int

// Layers paint from back to front. The default position is AfterHeader.
const (
	BeforeRoot LayerPosition = iota
	rootLayer
	AfterRoot
	headerLayer
	AfterHeader
	touchLayer
	AfterTouch
	popupLayer
	AfterPopups
	hoverLayer
	AfterHover
	positionCount
)

// Add mounts a detached widget after the header, using ordinary widget hit testing.
func (s *LayerStack) Add(w Widget) bool {
	return s.AddAt(w, AfterHeader)
}

// AddPassive mounts a widget after the header without intercepting pointer input.
func (s *LayerStack) AddPassive(w Widget) bool {
	return s.AddPassiveAt(w, AfterHeader)
}

// AddAt mounts a widget in front of its peers at position.
func (s *LayerStack) AddAt(w Widget, position LayerPosition) bool {
	return s.mount(w, position, false)
}

// AddPassiveAt mounts a pointer-transparent widget at position.
func (s *LayerStack) AddPassiveAt(w Widget, position LayerPosition) bool {
	return s.mount(w, position, true)
}

// AppRoots visits app widgets from back to front, including passive layers.
func (s *LayerStack) AppRoots(yield func(*Base) bool) {
	for pos := range positionCount {
		if !pos.custom() {
			continue
		}

		for _, root := range s.groups[pos] {
			if root.ctxRoot == s.ctx && !yield(root) {
				return
			}
		}
	}
}

// Remove detaches an app widget for reuse. Built-in layers use their normal dismissal rules.
func (s *LayerStack) Remove(w Widget) bool {
	n := BaseOf(w)
	pos, i := s.find(n)

	if !s.bound() || i < 0 {
		return false
	}

	ctx := s.ctx

	switch pos {
	case rootLayer:
		return false
	case headerLayer:
		ctx.SetHeader(nil)
	case touchLayer, hoverLayer, popupLayer:
		ctx.releaseLayer(n)
	default:
		s.unlink(n)
		ctx.detachRoot(n)
		s.changed()
	}

	return true
}

// Raise moves an app widget to the front of its position.
func (s *LayerStack) Raise(w Widget) bool {
	return s.move(w, true)
}

// Lower moves an app widget to the back of its position.
func (s *LayerStack) Lower(w Widget) bool {
	return s.move(w, false)
}

// SetPosition moves a registered app widget in front of its new peers.
func (s *LayerStack) SetPosition(w Widget, to LayerPosition) bool {
	n := BaseOf(w)
	from, i := s.find(n)

	if !s.bound() || i < 0 || !from.custom() || !to.custom() {
		return false
	}

	if from == to {
		return s.Raise(w)
	}

	items := s.groups[from]

	s.groups[from] = slices.Concat(items[:i], items[i+1:])
	s.groups[to] = append(s.groups[to], n)

	p := s.policy[n]

	p.position = to
	s.policy[n] = p
	s.changed()

	return true
}

// SetBounds sets window-relative pixel bounds. The zero rectangle restores full-window layout.
func (s *LayerStack) SetBounds(w Widget, bounds Rect) bool {
	n := BaseOf(w)
	p, ok := s.policy[n]

	if !s.bound() || !ok || !p.position.custom() || !bounds.IsValid() {
		return false
	}

	if p.bounds != bounds {
		p.bounds = bounds
		s.policy[n] = p
		s.ctx.LayoutDirty = true
		s.ctx.reflow = true
		s.ctx.Request()
	}

	return true
}

func (p LayerPosition) custom() bool {
	return p >= BeforeRoot && p <= AfterHover && p%2 == 0
}

func (s *LayerStack) bound() bool {
	return s.ctx != nil && !s.ctx.closed && &s.ctx.Layers == s
}

func (s *LayerStack) appRoot(n *Base) *Base {
	if n == nil || len(s.policy) == 0 {
		return nil
	}

	for n.parent != nil {
		if s.ctx.layerRoot(n) {
			return nil
		}

		n = n.parent
	}

	if _, ok := s.policy[n]; ok {
		return n
	}

	return nil
}

func (s *LayerStack) changed() {
	if s.bound() {
		s.ctx.LayoutDirty = true
		s.ctx.FullDirty = true
		s.ctx.reflow = true
		s.ctx.Request()
	}
}

func (s *LayerStack) mount(w Widget, pos LayerPosition, passive bool) bool {
	if !s.bound() {
		return false
	}

	ctx := s.ctx
	n := InitWidget(w)

	if ctx.closed || n == nil || n.ctxRoot != nil {
		return false
	}

	if pos.custom() && n.parent != nil || !pos.custom() && !s.reserved(n, pos) {
		return false
	}

	if pos.custom() || passive {
		if s.policy == nil {
			s.policy = make(map[*Base]layerPolicy)
		}

		s.policy[n] = layerPolicy{passive: passive, position: pos}
	}

	if pos == popupLayer {
		s.opening = nil
	}

	if n.parent == nil {
		n.ctxRoot = ctx
	}

	s.groups[pos] = append(s.groups[pos], n)
	ctx.mountTree(n)

	if pos.custom() {
		s.changed()
	}

	return n.Ctx() == ctx
}

func (s *LayerStack) reserved(n *Base, position LayerPosition) bool {
	switch position {
	case rootLayer:
		return n == s.ctx.Root
	case headerLayer:
		return n == s.ctx.Header()
	case touchLayer:
		return n == s.ctx.touchOverlay && len(s.groups[position]) == 0
	case hoverLayer:
		return n == s.ctx.HoverLayer() && len(s.groups[position]) == 0
	case popupLayer:
		return n == s.opening && s.ctx.Popups.Index(n) < 0
	default:
		return false
	}
}

func (s *LayerStack) find(n *Base) (LayerPosition, int) {
	for pos, roots := range s.groups {
		if i := slices.Index(roots, n); i >= 0 {
			return LayerPosition(pos), i
		}
	}

	return 0, -1
}

func (s *LayerStack) unlink(n *Base) {
	pos, i := s.find(n)
	if i < 0 {
		return
	}

	items := s.groups[pos]
	delete(s.policy, n)

	if pos.custom() {
		s.groups[pos] = slices.Concat(items[:i], items[i+1:])
	} else {
		s.groups[pos] = slices.Delete(items, i, i+1)
	}
}

func (s *LayerStack) visit(pos LayerPosition, yield func(*Base, LayerPosition) bool) bool {
	if pos == popupLayer {
		for p := range s.ctx.Popups.active {
			if !yield(p, pos) {
				return false
			}
		}

		return true
	}

	for _, root := range s.groups[pos] {
		if pos.custom() && s.policy[root].position != pos {
			continue
		}

		if root != nil && root.Ctx() == s.ctx && !yield(root, pos) {
			return false
		}
	}

	return true
}

func (s *LayerStack) interactive(yield func(*Base, LayerPosition) bool) {
	ctx := s.ctx
	for pos := AfterHover; pos >= BeforeRoot && s.ctx != nil; pos-- {
		for _, root := range slices.Backward(s.groups[pos]) {
			if root == nil || root.Ctx() != ctx || s.policy[root].passive {
				continue
			}

			if !yield(root, pos) {
				return
			}
		}
	}
}

func (s *LayerStack) move(w Widget, front bool) bool {
	pos, from := s.find(BaseOf(w))
	if !s.bound() || from < 0 || !pos.custom() {
		return false
	}

	to := 0
	if front {
		to = len(s.groups[pos]) - 1
	}

	if from != to {
		items := slices.Clone(s.groups[pos])
		item := items[from]

		s.groups[pos] = slices.Insert(slices.Delete(items, from, from+1), to, item)
		s.changed()
	}

	return true
}

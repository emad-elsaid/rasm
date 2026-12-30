// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"slices"

	"github.com/emad-elsaid/rasm/input"
)

// PopupStack manages popup behavior in the window's layer order.
type PopupStack struct {
	unplaced      []*Base
	ctx           *Context
	contextTarget *Base
	contextMenu   *Base
	removing      *Base
	group         LayerGroup
}

// Open adds a detached popup above its parent using an anchor in this context.
func (s *PopupStack) Open(w, anchor, parent Widget) {
	if s.ctx != nil && s != &s.ctx.Popups {
		return
	}

	popup, owner, parentPopup := InitWidget(w), BaseOf(anchor), BaseOf(parent)

	body, ok := s.validateOpen(popup, owner)
	if !ok {
		return
	}

	if parentPopup == nil {
		parentPopup = s.containing(owner)
	}

	s.CloseAfter(parentPopup)

	if s.ctx == nil {
		return
	}

	pos := LayerPopup

	if top := s.At(s.Len() - 1); top != nil {
		position, _ := s.ctx.Layers.Position(top)

		pos = max(pos, position)
	}

	s.mountPopup(popup, pos, owner, body)
}

// AddAt registers a popup at pos without dismissing other popups.
func (s *PopupStack) AddAt(w Widget, pos LayerPosition, anchor Widget) bool {
	if s.ctx != nil && s != &s.ctx.Popups {
		return false
	}

	popup, owner := InitWidget(w), BaseOf(anchor)
	if owner == nil || pos < 0 || pos >= positionCount {
		return false
	}

	body, ok := s.validateOpen(popup, owner)
	if !ok {
		return false
	}

	return s.mountPopup(popup, pos, owner, body)
}

// CloseAfter closes everything above widget, or all popups if widget is absent.
func (s *PopupStack) CloseAfter(widget Widget) {
	s.closeTo(s.Index(widget)+1, nil)
}

// CloseAll closes the entire stack, topmost first.
func (s *PopupStack) CloseAll() {
	s.closeTo(0, nil)
}

// Index returns the widget's stack index or -1 if absent.
func (s *PopupStack) Index(widget Widget) int {
	root := BaseOf(widget)
	for i, popup := range s.all {
		if popup == root {
			return i
		}
	}

	return -1
}

// Len returns the number of open popups.
func (s *PopupStack) Len() int {
	n := 0

	for range s.all {
		n++
	}

	return n
}

// At returns the popup at index i or nil if out of range.
func (s *PopupStack) At(i int) *Base {
	if s.ctx != nil {
		return s.ctx.Layers.GroupAt(&s.group, i)
	}

	return nil
}

// Owner returns the owner of popup i or nil if out of range.
func (s *PopupStack) Owner(i int) *Base {
	if p := s.At(i); p != nil {
		return p.parent
	}

	return nil
}

func (s *PopupStack) borrow(popup, owner, body *Base) {
	if body == nil {
		return
	}

	popup.list = &ChildList{nodes: []*Base{body}}
	if body.unplacedLeaf() {
		s.unplaced = append(s.unplaced, body)
	}

	body.parent = popup
	body.relative = false

	owner.Stale()
	popup.ResetMeasurement()
}

func (s *PopupStack) mountPopup(popup *Base, pos LayerPosition, owner, body *Base) bool {
	if !s.canOpen(popup, owner, body) {
		return false
	}

	ctx := s.ctx

	anchor := cmp.Or(owner, ctx.Root())
	for _, item := range ctx.Layers.items {
		if item.Group == &s.group && item.Position > pos && anchor.IsWithin(item.root()) {
			return false
		}
	}

	s.borrow(popup, owner, body)

	if !ctx.Layers.Mount(Layer{
		Widget: popup, Position: pos, Anchor: anchor, Group: &s.group,
		Input: LayerBlock,
		Place: func(n *Base, rd *Renderer) {
			popupPlaceAuto(n, rd.Ctx.WinW, rd.Ctx.WinH, rd)
		},
		BeforeDetach: func(n *Base) {
			if i := s.Index(n); i >= 0 && n != s.removing && i < s.Len()-1 {
				s.CloseAfter(n)
			}

			if s.Index(n) >= 0 {
				if n == s.contextMenu {
					s.contextMenu = nil
				}

				n.Invalidate()

				if n.parent != nil {
					n.parent.Invalidate()
				}
			}
		},
		OnDetach: func(n *Base) {
			s.restoreBody(n, owner)
			n.Free()
		},
	}) {
		if popup.parent == nil && body != nil {
			s.restoreBody(popup, owner)
		}

		return false
	}

	s.opened(popup)

	if owner != nil && s.Index(popup) >= 0 {
		owner.Invalidate()
	}

	return s.Index(popup) >= 0
}

func (s *PopupStack) opened(popup *Base) {
	ctx, anchor := s.ctx, popup.parent
	if s.contextMenu == nil && anchor == s.contextTarget &&
		anchor.Has(FlagTextInput|FlagMultilineInput) && ctx.Focus == anchor {
		s.contextMenu = popup
	}

	ctx.DismissHover()

	if !ctx.closed && ctx.WinW > 0 && s.Index(popup) >= 0 {
		PopupPlace(popup, ctx.WinW, ctx.WinH)
	}

	if !ctx.closed && s.Index(popup) >= 0 {
		popup.Invalidate()
	}
}

func (s *PopupStack) snapshot(start, end int) []*Base {
	roots := make([]*Base, 0, end-start)

	for i, popup := range s.all {
		if i >= end {
			break
		}

		if i >= start {
			roots = append(roots, popup)
		}
	}

	return roots
}

func (s *PopupStack) all(yield func(int, *Base) bool) {
	if s.ctx == nil {
		return
	}

	i := 0

	for _, item := range s.ctx.Layers.items {
		if item.Group != &s.group {
			continue
		}

		if !yield(i, item.root()) {
			return
		}

		i++
	}
}

func (s *PopupStack) canOpen(popup, owner, body *Base) bool {
	if s.ctx == nil || popup == nil || popup.ctxRoot != nil || popup.parent != nil {
		return false
	}

	anchor := cmp.Or(owner, s.ctx.Root())

	if s.ctx.closed || popup.freed || anchor == nil || anchor.IsWithin(s.ctx.HoverLayer()) {
		return false
	}

	if !s.ctx.Layers.live(anchor) {
		return false
	}

	if body == nil {
		return true
	}

	if body.parent != owner || body.Detaching() || body.freed || owner.borrowedBody() != nil {
		return false
	}

	return !popup.managed && popup.children == ordinaryChildren &&
		popup.ChildCount() == 0 && owner.ChildIndex(body) >= 0
}

func (s *PopupStack) validateOpen(popup, owner *Base) (*Base, bool) {
	if !s.canOpen(popup, owner, nil) {
		return nil, false
	}

	provider, ok := popup.widget.(interface{ BorrowedBody(anchor *Base) *Base })
	if !ok {
		return nil, true
	}

	if owner == nil || owner.borrowedBody() != nil {
		return nil, false
	}

	if popup.managed || popup.children != ordinaryChildren {
		return nil, false
	}

	var body *Base

	// Both callbacks must agree on a stable body before dismissing the current stack.
	for range 2 {
		next := provider.BorrowedBody(owner)
		if next == nil || body != nil && next != body || !s.canOpen(popup, owner, next) {
			return nil, false
		}

		body = next
		if body.fixed {
			lender, ok := owner.widget.(interface{ PopupBody() *Base })
			if !ok || lender.PopupBody() != body || !s.canOpen(popup, owner, body) {
				return nil, false
			}
		}
	}

	return body, true
}

// Dismiss before detaching so only the original owner runs its hooks.
func returnBody(child *Base) bool {
	popup := child.parent
	if popup == nil || popup.borrowedBody() != child {
		return true
	}

	owner, ctx := popup.parent, popup.Ctx()
	if ctx == nil {
		return false
	}

	i := ctx.Popups.Index(popup)
	if i < 0 {
		return false
	}

	ctx.Popups.CloseAfter(ctx.Popups.At(i - 1))

	return child.parent == owner
}

func (s *PopupStack) closeTo(keep int, suppressed *Base) {
	ctx := s.ctx
	if ctx == nil {
		return
	}

	closing := s.snapshot(keep, s.Len())

	for suppressed == nil || suppressed.layoutHidden {
		p := s.suppressedPopup(suppressed, closing)
		if p == nil {
			break
		}

		previous := s.removing

		s.removing = p

		ctx.Layers.Remove(p)

		s.removing = previous
	}
}

func (s *PopupStack) restoreBody(p, owner *Base) {
	body := p.borrowedBody()
	if body == nil {
		return
	}

	p.list = nil

	if i := slices.Index(s.unplaced, body); i >= 0 {
		s.unplaced = slices.Delete(s.unplaced, i, i+1)
		body.LayoutRect = Rect{}
		body.X, body.Y, body.W, body.H = 0, 0, 0, 0
	}

	if body.parent == p {
		body.parent = owner
		body.relative = false
		body.Relayout()
	}

	p.ResetMeasurement()
}

// Original nested popups close together; replacements follow their own anchors.
func (s *PopupStack) suppressedPopup(subtree *Base, closing []*Base) *Base {
	if s.ctx == nil {
		return nil
	}

	for _, item := range slices.Backward(s.ctx.Layers.items) {
		if item.Group != &s.group {
			continue
		}

		popup := item.root()
		if slices.Contains(closing, popup) || subtree != nil && popup.parent.IsWithin(subtree) {
			return popup
		}
	}

	return nil
}

func (s *PopupStack) forget(subtree *Base) {
	s.forgetOwned(subtree, nil)
}

func (s *PopupStack) forgetOwned(subtree, suppressed *Base) {
	for i, popup := range s.all {
		if popup.parent.IsWithin(subtree) {
			s.closeTo(i, suppressed)

			return
		}
	}
}

func (s *PopupStack) touchOwned() bool {
	return s.Len() > 0 && s.At(0).IsWithin(s.ctx.TouchLayer())
}

func (s *PopupStack) containing(target *Base) *Base {
	return s.At(s.containingIndex(target))
}

func (s *PopupStack) containingIndex(target *Base) int {
	index := -1

	for i, popup := range s.all {
		if target.IsWithin(popup) {
			index = i
		}
	}

	return index
}

func (s *PopupStack) captures(target *Base) bool {
	// Placement can move a borrowed target. Recheck once, then preserve focus if still unstable.
	i := s.containingIndex(target)
	for range 2 {
		if i < 0 {
			return false
		}

		path := s.snapshot(0, i+1)
		captured := s.capturesKeys(path)
		next := s.containingIndex(target)

		if next == i && s.At(i) == path[i] {
			return captured || s.contextMenu != nil && s.Index(s.contextMenu) <= i
		}

		i = next
	}

	return i >= 0
}

func (s *PopupStack) capturesKeys(popups []*Base) bool {
	for i, popup := range popups {
		if s.At(i) != popup {
			return false
		}

		if i == 0 && s.touchOwned() {
			return true
		}

		modal := s.ctx.Modal
		p := PopupPlaceOf(popup)

		if s.At(i) != popup || s.ctx == nil || s.ctx.closed || s.ctx.Modal != modal {
			return false
		}

		if p != nil && p.CaptureKeys {
			return true
		}
	}

	return false
}

// Placement, dismissal and key callbacks can free the context or open a modal.
func (s *PopupStack) interceptKey(keysym string) (int, bool) {
	if s.ctx == nil || s.ctx.closed {
		return 0, true
	}

	if s.ctx.Modal != nil {
		return s.ctx.modalKey(keysym), true
	}

	return 0, false
}

// A popup can dismiss itself and decline the key to let the focused widget handle it.
func (s *PopupStack) captureKey(e *input.Event, imeCommit bool) (result int, captured, skipPopup bool) {
	top := s.At(s.Len() - 1)
	if imeCommit || top == nil || s.ctx.Modal != nil {
		return 0, false, false
	}

	// Replacements opened by Placement or Key must wait for the next key.
	original := s.snapshot(0, s.Len())
	menu := s.contextMenu

	capture := s.capturesKeys(original)
	if code, stop := s.interceptKey(e.Keysym); stop {
		return code, true, false
	}

	changed := s.At(s.Len()-1) != top

	if !capture && (menu == nil || menu != s.contextMenu) {
		return 0, false, changed
	}

	if !capture && menu.parent == s.ctx.Focus && (e.Ctrl() || input.KeysymIs(e.Keysym, "Delete")) {
		s.CloseAfter(s.At(s.Index(menu) - 1))

		if code, stop := s.interceptKey(e.Keysym); stop {
			return code, true, false
		}

		next := s.At(s.Len() - 1)

		return 0, false, changed || next != nil && !slices.Contains(original, next)
	}

	if changed {
		return 0, true, true
	}

	if result = s.key(e, nil); result != 0 {
		return result, true, false
	}

	next := s.At(s.Len() - 1)

	captured = s.Index(top) >= 0 || s.capturesKeys(original) || menu != nil && menu == s.contextMenu

	if code, stop := s.interceptKey(e.Keysym); stop {
		return code, true, false
	}

	return result, captured, s.At(s.Len()-1) != next || next != nil && !slices.Contains(original, next)
}

func (s *PopupStack) key(e *input.Event, alreadyTried *Base) int {
	top := s.At(s.Len() - 1)
	if handler, ok := top.widget.(KeyHandler); ok && top != alreadyTried && handler.Key(e) != 0 {
		return 1
	}

	if result, stop := s.interceptKey(e.Keysym); stop {
		return result
	}

	if input.KeysymIs(e.Keysym, "Escape") && s.At(s.Len()-1) == top {
		s.CloseAfter(s.At(s.Len() - 2))

		return 1
	}

	return 0
}

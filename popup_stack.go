// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"slices"

	"github.com/emad-elsaid/rasm/input"
)

// PopupStack owns the open popups of one context in stacking order.
type PopupStack struct {
	items         []*Base
	ctx           *Context
	contextTarget *Base
	contextMenu   *Base
}

// Open adds a detached popup above its parent using an anchor in this context.
func (s *PopupStack) Open(w, anchor, parent Widget) {
	ctx := s.ctx
	popup, owner, parentPopup := InitWidget(w), BaseOf(anchor), BaseOf(parent)

	body, ok := s.validateOpen(popup, owner)
	if !ok {
		return
	}

	if parentPopup == nil { // opened from inside a popup: nest under it
		for nd := owner; nd != nil && parentPopup == nil; nd = nd.parent {
			if s.Index(nd) >= 0 {
				parentPopup = nd
			}
		}
	}

	s.CloseAfter(parentPopup)

	if current, valid := s.validateOpen(popup, owner); !valid || current != body {
		return
	}

	if body != nil {
		// A borrowed slot is read-only and preserves the owner's layout rules.
		popup.list = &ChildList{nodes: []*Base{body}}
		body.parent = popup

		owner.Relayout()
		popup.ResetMeasurement()
	}

	popup.parent = cmp.Or(owner, ctx.Root)
	s.items = append(s.items, popup)
	ctx.mountTree(popup)

	if s.Index(popup) < 0 {
		return
	}

	if anchor := popup.parent; s.contextMenu == nil && anchor == s.contextTarget &&
		anchor.Has(CapTextInput|CapMultilineInput) && ctx.Focus == anchor {
		s.contextMenu = popup
	}

	ctx.dropHover(true)

	if ctx.WinW > 0 {
		PopupPlace(popup, ctx.WinW, ctx.WinH)
	}

	popup.Invalidate()

	if owner != nil {
		owner.Invalidate()
	}
}

// CloseAfter closes everything above widget, or all popups if widget is absent.
func (s *PopupStack) CloseAfter(widget Widget) {
	ctx := s.ctx
	if ctx == nil {
		return
	}

	after := BaseOf(widget)
	keep := 0

	if after != nil {
		keep = s.Index(after) + 1
	}

	for len(s.items) > keep {
		p := s.items[len(s.items)-1]

		s.items = slices.Delete(s.items, len(s.items)-1, len(s.items))
		if p == s.contextMenu {
			s.contextMenu = nil
		}

		p.Invalidate()
		ctx.forget(p)

		owner := p.parent
		if owner != nil {
			owner.Invalidate()
		}

		if body := p.borrowedBody(); body != nil {
			p.list = nil
			if body.parent == p {
				body.parent = owner
				body.Relayout()
			}

			p.ResetMeasurement()
		}

		p.parent = nil
		ctx.stopTreeMotions(p)
		p.Free()
	}

	ctx.Request()
}

// CloseAll closes the entire stack, topmost first.
func (s *PopupStack) CloseAll() {
	s.CloseAfter(nil)
}

// Index returns the widget's stack index or -1 if absent.
func (s *PopupStack) Index(widget Widget) int {
	popup := BaseOf(widget)
	for i, p := range s.items {
		if p == popup {
			return i
		}
	}

	return -1
}

// Len returns the number of open popups.
func (s *PopupStack) Len() int {
	return len(s.items)
}

// At returns the popup at index i or nil if out of range.
func (s *PopupStack) At(i int) *Base {
	if i >= 0 && i < len(s.items) {
		return s.items[i]
	}

	return nil
}

// Owner returns the owner of popup i or nil if out of range.
func (s *PopupStack) Owner(i int) *Base {
	if i >= 0 && i < len(s.items) {
		return s.items[i].parent
	}

	return nil
}

// Callbacks can close or replace later popups; visit live slots up to the initial depth.
func (s *PopupStack) active(yield func(*Base) bool) {
	for i := range s.Len() {
		if p := s.At(i); p == nil || !yield(p) {
			return
		}
	}
}

func (s *PopupStack) validateOpen(popup, owner *Base) (*Base, bool) {
	if s.ctx == nil || popup == nil || popup.ctxRoot != nil || popup.parent != nil {
		return nil, false
	}

	anchor := cmp.Or(owner, s.ctx.Root)
	if s.ctx.closed || popup.freed || anchor == nil || anchor.Ctx() != s.ctx {
		return nil, false
	}

	if !popup.Has(CapBorrowedBody) {
		return nil, true
	}

	provider, ok := popup.widget.(interface{ BorrowedBody(anchor *Base) *Base })
	if !ok || owner == nil || owner.borrowedBody() != nil || popup.children != ordinaryChildren {
		return nil, false
	}

	body := provider.BorrowedBody(owner)
	if body == nil || body.parent != owner || body.Detaching() || body.freed {
		return nil, false
	}

	return body, popup.ChildCount() == 0 && owner.ChildIndex(body) >= 0
}

// Dismiss before detaching so only the original owner runs its hooks.
func returnBody(child *Base) bool {
	popup := child.parent
	if !child.Borrowed() {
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

func (s *PopupStack) forget(subtree *Base) {
	for i, popup := range s.items {
		if parent := popup.parent; parent != nil && parent.IsWithin(subtree) {
			var after *Base

			if i > 0 {
				after = s.items[i-1]
			}

			s.CloseAfter(after)

			break
		}
	}
}

func (s *PopupStack) touchOwned() bool {
	return len(s.items) > 0 && s.ctx.touch.layer != nil && s.items[0].IsWithin(s.ctx.touch.layer)
}

func (s *PopupStack) containingIndex(target *Base) int {
	for i, popup := range slices.Backward(s.items) {
		if target.IsWithin(popup) {
			return i
		}
	}

	return -1
}

func (s *PopupStack) captures(target *Base) bool {
	// Explicitly nested popups can share an anchor instead of a widget lineage.
	i := s.containingIndex(target)
	if i < 0 {
		return false
	}

	if s.touchOwned() {
		return true
	}

	// Placement can move the same borrowed target into a replacement child.
	for j := range i + 1 {
		popup := s.At(j)
		p := PopupPlaceOf(popup)

		i = s.containingIndex(target)
		if i < 0 {
			return false
		}

		if s.At(j) != popup {
			// Check the replacement once; keep focus if placement changes ownership again.
			live := slices.Clone(s.items[:i+1])
			if s.capturesKeys(live) || s.At(i) != live[i] {
				return true
			}

			break
		}

		if j <= i && p != nil && p.CaptureKeys {
			return true
		}

		if j >= i {
			break
		}
	}

	return s.contextMenu != nil && s.Index(s.contextMenu) <= i
}

func (s *PopupStack) capturesKeys(popups []*Base) bool {
	for i, popup := range popups {
		if s.At(i) != popup {
			return false
		}

		if i == 0 && s.touchOwned() {
			return true
		}

		p := PopupPlaceOf(popup)
		if s.At(i) != popup {
			return false
		}

		if p != nil && p.CaptureKeys {
			return true
		}
	}

	return false
}

// A popup can dismiss itself and decline the key to let the focused widget handle it.
func (s *PopupStack) captureKey(e *input.Event, imeCommit bool) (result int, captured, skipPopup bool) {
	top := s.At(s.Len() - 1)
	if imeCommit || top == nil || s.ctx.Modal != nil {
		return 0, false, false
	}

	// Replacements opened by Placement or Key must wait for the next key.
	original := slices.Clone(s.items)
	menu := s.contextMenu
	capture := s.capturesKeys(original)
	changed := s.At(s.Len()-1) != top

	if !capture {
		if menu == nil || menu != s.contextMenu {
			return 0, false, changed
		}

		if menu.parent == s.ctx.Focus && (e.Ctrl() || input.KeysymIs(e.Keysym, "Delete")) {
			s.CloseAfter(s.At(s.Index(menu) - 1))

			next := s.At(s.Len() - 1)

			return 0, false, changed || next != nil && !slices.Contains(original, next)
		}
	}

	if changed {
		return 0, true, true
	}

	result = s.key(e)

	next := s.At(s.Len() - 1)

	captured = result != 0 || s.Index(top) >= 0 || s.capturesKeys(original) || menu != nil && menu == s.contextMenu

	return result, captured, s.At(s.Len()-1) != next || next != nil && !slices.Contains(original, next)
}

func (s *PopupStack) key(e *input.Event) int {
	top := s.items[len(s.items)-1]
	if handler, ok := top.widget.(KeyHandler); ok && handler.Key(e) != 0 {
		return 1
	}

	if input.KeysymIs(e.Keysym, "Escape") && s.At(s.Len()-1) == top {
		s.CloseAfter(s.At(s.Len() - 2))

		return 1
	}

	return 0
}

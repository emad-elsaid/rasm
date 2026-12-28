// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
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
	popup, owner, parentPopup := BaseOf(w), BaseOf(anchor), BaseOf(parent)

	if ctx == nil || popup == nil || popup.ctxRoot != nil || popup.Parent != nil {
		return
	}

	if owner != nil && owner.Ctx() != ctx {
		return
	}

	if parentPopup == nil { // opened from inside a popup: nest under it
		for nd := owner; nd != nil && parentPopup == nil; nd = nd.Parent {
			if s.Index(nd) >= 0 {
				parentPopup = nd
			}
		}
	}

	if parentPopup != nil && s.Index(parentPopup) >= 0 {
		s.CloseAfter(parentPopup)
	} else {
		s.CloseAll()
	}

	if owner != nil {
		popup.Parent = owner
	} else {
		popup.Parent = ctx.Root
	}

	ctx.mountTree(popup)

	s.items = append(s.items, popup)

	if anchor := popup.Parent; s.contextMenu == nil && anchor == s.contextTarget &&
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
		last := len(s.items) - 1
		p := s.items[last]

		s.items[last] = nil
		s.items = s.items[:last]

		if p == s.contextMenu {
			s.contextMenu = nil
		}

		p.Invalidate()
		ctx.forget(p)

		owner := p.Parent
		if owner != nil {
			owner.Invalidate()
		}

		// Return the borrowed panel body to its owner before freeing the popup.
		if p.Has(CapBorrowedBody) && len(p.Kids) > 0 {
			body := p.Kids[0]

			p.Kids = nil
			body.Parent = owner
		}

		p.Parent = nil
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
		return s.items[i].Parent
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

func (s *PopupStack) forget(subtree *Base) {
	for i, popup := range s.items {
		if parent := popup.Parent; parent != nil && parent.IsWithin(subtree) {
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

func (s *PopupStack) captures(target *Base) bool {
	// Explicitly nested popups can share an anchor instead of a widget lineage.
	for i, popup := range slices.Backward(s.items) {
		if target.IsWithin(popup) {
			return s.capturesKeys(i) || s.contextMenu != nil && s.Index(s.contextMenu) <= i
		}
	}

	return false
}

func (s *PopupStack) capturesKeys(through int) bool {
	if s.touchOwned() {
		return true
	}

	for i := 0; i <= through; i++ {
		popup := s.At(i)
		if popup == nil {
			return false
		}

		if p := PopupPlaceOf(popup); p != nil && p.CaptureKeys {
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

	capture := s.capturesKeys(s.Len() - 1)
	if s.At(s.Len()-1) != top {
		return 0, capture || s.contextMenu != nil, true
	}

	if !capture {
		menu := s.contextMenu
		if menu == nil {
			return 0, false, false
		}

		if menu.Parent == s.ctx.Focus && (e.Ctrl() || input.KeysymIs(e.Keysym, "Delete")) {
			s.CloseAfter(s.At(s.Index(menu) - 1))

			return 0, false, false
		}
	}

	result = s.key(e)

	next := s.At(s.Len() - 1)

	captured = result != 0 || s.Index(top) >= 0 || s.captures(next)

	return result, captured, s.At(s.Len()-1) != next
}

func (s *PopupStack) key(e *input.Event) int {
	top := s.items[len(s.items)-1]
	if handler, ok := top.Widget.(KeyHandler); ok && handler.Key(e) != 0 {
		return 1
	}

	if input.KeysymIs(e.Keysym, "Escape") && s.At(s.Len()-1) == top {
		s.CloseAfter(s.At(s.Len() - 2))

		return 1
	}

	return 0
}

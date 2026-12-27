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

	if popup == nil || popup.ctxRoot != nil || popup.Parent != nil {
		return
	}

	if ctx == nil || ctx.closed || owner != nil && owner.Ctx() != ctx {
		returnPopupBody(popup, owner)

		return
	}

	if parentPopup == nil { // opened from inside a popup: nest under it
		for nd := owner; nd != nil && parentPopup == nil; nd = nd.Parent {
			if s.Index(nd) >= 0 {
				parentPopup = nd
			}
		}
	}

	s.CloseAfter(parentPopup)

	if ctx.closed || owner != nil && owner.Ctx() != ctx {
		returnPopupBody(popup, owner)

		return
	}

	popup.Parent = owner
	if owner == nil {
		popup.Parent = ctx.Root
	}

	s.items = append(s.items, popup)
	ctx.mountTree(popup)

	if ctx.closed {
		return
	}

	if anchor := popup.Parent; s.contextMenu == nil && anchor == s.contextTarget &&
		anchor.Has(CapTextInput|CapMultilineInput) && ctx.Focus == anchor {
		s.contextMenu = popup
	}

	ctx.dropHover(true)

	if !ctx.closed && ctx.WinW > 0 {
		PopupPlace(popup, ctx.WinW, ctx.WinH)
	}

	if ctx.closed {
		return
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

		s.items = s.items[:len(s.items)-1]
		if p == s.contextMenu {
			s.contextMenu = nil
		}

		p.Invalidate()
		ctx.forget(p)

		owner := p.Parent
		if owner != nil {
			owner.Invalidate()
		}

		returnPopupBody(p, owner)

		p.Parent = nil
		ctx.stopTreeMotions(p)
		p.Free()
	}

	ctx.Request()
}

func returnPopupBody(popup, owner *Base) {
	if !popup.Has(CapBorrowedBody) || len(popup.Kids) == 0 {
		return
	}

	body := popup.Kids[0]

	popup.Kids = nil

	if body.Parent == popup {
		body.Parent = owner
	}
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

	for _, popup := range s.items[:through+1] {
		if p := PopupPlaceOf(popup); p != nil && p.CaptureKeys {
			return true
		}
	}

	return false
}

// A popup can dismiss itself and decline the key to let the focused widget handle it.
func (s *PopupStack) captureKey(e *input.Event) (int, bool) {
	top := s.At(s.Len() - 1)
	if top == nil || s.ctx.Modal != nil {
		return 0, false
	}

	if !s.capturesKeys(s.Len() - 1) {
		menu := s.contextMenu
		if menu == nil {
			return 0, false
		}

		if menu.Parent == s.ctx.Focus && (e.Ctrl() || input.KeysymIs(e.Keysym, "Delete")) {
			s.CloseAfter(s.At(s.Index(menu) - 1))

			return 0, false
		}
	}

	result := s.key(e)

	return result, result != 0 || s.Index(top) >= 0 || s.captures(s.At(s.Len()-1))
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

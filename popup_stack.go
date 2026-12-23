// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// PopupStack owns the open popups of one context in stacking order.
type PopupStack struct {
	items []*Base
	ctx   *Context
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

	ctx.openPopupTooltip()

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

		s.items = s.items[:len(s.items)-1]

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

func (s *PopupStack) forget(ctx *Context, subtree *Base) {
	ctx.tip.forget(ctx, subtree)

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

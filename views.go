// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "math"

// Undo kinds: 0 number, 1 text, 2 color.
const (
	UndoNumber = 0
	UndoText   = 1
	UndoColor  = 2
)

// undoEntry stores one widget's state before and after an edit.
type undoEntry struct {
	node        *Base
	kind        int
	v           [2]float64
	t           [2]string
	c           [2][4]float32
	interaction uint
}

type scalarValue interface {
	ScalarValue() float64
	SetValue(float64)
}

type colorValue interface {
	ColorValue() Color
	SetValueColor(Color)
}

type undoTextField interface {
	TextValue() string
	SetTextValue(string)
	SetValueString(string)
}

// recordUndoImpl captures the pre-edit state, grouping typing within 24 interactions.
func recordUndoImpl(n *Base, kind int) {
	ctx := n.Ctx()
	if ctx == nil || ctx.InInput == 0 || ctx.InUndo {
		return
	}

	for p := range n.Lineage() {
		if p.Meta.Flags&ClsPopup != 0 {
			return // popup internals: the owner records
		}
	}

	if ctx.UndoPos > 0 {
		top := &ctx.Undo[ctx.UndoPos-1]
		span := 0

		if kind == UndoText {
			span = 24 // a typing burst is one step
		}

		if top.node == n && ctx.Interaction-top.interaction <= uint(span) {
			return // same interaction: keep the first "before"
		}
	}

	u := undoEntry{node: n, kind: kind, interaction: ctx.Interaction}
	if !undoCapture(&u, 0) {
		return
	}

	// drop the redo tail
	clear(ctx.Undo[ctx.UndoPos:])

	ctx.Undo = ctx.Undo[:ctx.UndoPos]
	if limit := ctx.UndoLimit; limit > 0 && len(ctx.Undo) >= limit {
		drop := len(ctx.Undo) - limit + 1
		clear(ctx.Undo[:drop])

		ctx.Undo = ctx.Undo[drop:]
	}

	ctx.Undo = append(ctx.Undo, u)
	ctx.UndoPos = len(ctx.Undo)
}

func undoCapture(u *undoEntry, slot int) bool {
	switch u.kind {
	case UndoNumber:
		value, ok := u.node.Widget.(scalarValue)
		if !ok {
			return false
		}

		u.v[slot] = value.ScalarValue()
	case UndoText:
		field, ok := u.node.Widget.(undoTextField)
		if !ok {
			return false
		}

		u.t[slot] = field.TextValue()
	case UndoColor:
		color, ok := u.node.Widget.(colorValue)
		if !ok {
			return false
		}

		u.c[slot] = color.ColorValue()
	default:
		return false
	}

	return true
}

func undoApply(ctx *Context, u *undoEntry, slot int) {
	n := u.node

	ctx.InUndo = true

	switch u.kind {
	case UndoNumber:
		n.Widget.(scalarValue).SetValue(u.v[slot])
	case UndoText:
		if n.Has(CapMultilineInput) {
			n.Widget.(undoTextField).SetTextValue(u.t[slot])
			Emit(n, EvChange, nil, 0, 0)
		} else {
			n.Widget.(undoTextField).SetValueString(u.t[slot])
		}
	default:
		n.Widget.(colorValue).SetValueColor(u.c[slot])
	}

	ctx.InUndo = false
}

// UndoOnce reverses one interaction group and reports whether any changes were undone.
func (ctx *Context) UndoOnce() bool {
	if ctx.UndoPos == 0 {
		return false
	}

	group := ctx.Undo[ctx.UndoPos-1].interaction
	for ctx.UndoPos > 0 && ctx.Undo[ctx.UndoPos-1].interaction == group {
		u := &ctx.Undo[ctx.UndoPos-1]
		ctx.UndoPos--

		undoCapture(u, 1)
		undoApply(ctx, u, 0)
	}

	return true
}

// RedoOnce reapplies one interaction group and reports whether any changes were redone.
func (ctx *Context) RedoOnce() bool {
	if ctx.UndoPos >= len(ctx.Undo) {
		return false
	}

	group := ctx.Undo[ctx.UndoPos].interaction
	for ctx.UndoPos < len(ctx.Undo) && ctx.Undo[ctx.UndoPos].interaction == group {
		undoApply(ctx, &ctx.Undo[ctx.UndoPos], 1)

		ctx.UndoPos++
	}

	return true
}

// UndoDepth returns the number of undo and redo entries, counting each edit separately.
func (ctx *Context) UndoDepth() (undo, redo int) {
	return ctx.UndoPos, len(ctx.Undo) - ctx.UndoPos
}

// undoForget drops the history of a departing subtree.
func (ctx *Context) undoForget(subtree *Base) {
	w := 0
	pos := ctx.UndoPos
	newPos := pos

	for i := range ctx.Undo {
		if ctx.Undo[i].node.IsWithin(subtree) {
			var zero undoEntry

			ctx.Undo[i] = zero

			if i < pos {
				newPos--
			}

			continue
		}

		if w != i {
			ctx.Undo[w] = ctx.Undo[i]

			var zero undoEntry

			ctx.Undo[i] = zero
		}

		w++
	}

	ctx.Undo = ctx.Undo[:w]
	ctx.UndoPos = min(newPos, w)
}

// -- scrolled views -----------------------------------------------

// ViewUnits returns the offset, visible count and total in widget units on axis 0 (vertical) or 1 (horizontal).
func ViewUnits(w Widget, axis int) (first, visible, total int) {
	if c, ok := BaseOf(w).Widget.(ViewProvider); ok {
		first, visible, total = c.View(axis)
	}

	total = max(1, total)

	return first, ClampI(visible, 1, total), total
}

// ViewFractions returns the visible range as fractions clamped to [0, 1].
func ViewFractions(w Widget, axis int) (first, last float32) {
	f, vis, total := ViewUnits(w, axis)

	first = ClampF(float32(f)/float32(total), 0, 1)
	last = ClampF(float32(f+vis)/float32(total), 0, 1)

	return first, last
}

// ViewMoveTo rounds a fraction of the total to the nearest unit and clamps the view to its bounds.
func ViewMoveTo(w Widget, axis int, fraction float64) {
	n := BaseOf(w)
	n.Stale()

	_, _, total := ViewUnits(n, axis)
	viewSetFirst(n, axis, int(math.Floor(fraction*float64(total)+0.5)))
}

// ViewScroll moves the view by a signed number of widget units.
func ViewScroll(w Widget, axis, units int) {
	n := BaseOf(w)
	n.Stale()

	first, _, _ := ViewUnits(n, axis)
	viewSetFirst(n, axis, first+units)
}

func viewSetFirst(n *Base, axis, first int) {
	cur, vis, total := ViewUnits(n, axis)

	first = ClampI(first, 0, total-vis)

	if c, ok := n.Widget.(ViewSetter); ok && first != cur {
		c.SetView(axis, first)
		Invalidate(n)
	}
}

type notify struct {
	node *Base
	kind int
}

// viewsCheck notifies the host of geometry and scroll changes after walking the tree.
func (ctx *Context) viewsCheck() {
	if (!ctx.viewWatchers() && !ctx.configurePending) || ctx.Root == nil {
		return
	}

	ctx.configurePending = false

	changed := appendNotifications(nil, ctx.Root)
	for _, c := range changed { // after the walk: callbacks may edit
		if c.kind == EvConfigure {
			Emit(c.node, EvConfigure, nil, float64(c.node.W), float64(c.node.H))
		} else {
			// the view fractions the host re-reads through ViewFractions
			Emit(c.node, EvView, nil, 0, 0)
		}
	}
}

// shared: views can subscribe before mounting, so only a global zero rules out listeners.
var viewWatchers int

func (ctx *Context) viewWatchers() bool {
	return viewWatchers > 0
}

func appendNotifications(out []notify, n *Base) []notify {
	if n.configured {
		n.configured = false
		out = append(out, notify{n, EvConfigure})
	}

	if n.ViewEventsEnabled() {
		f0, l0 := ViewFractions(n, 0)
		f1, l1 := ViewFractions(n, 1)
		seen := [4]float32{f0, l0, f1, l1}

		if seen != *n.viewSeen {
			*n.viewSeen = seen
			out = append(out, notify{n, EvView})
		}
	}

	for _, k := range n.Kids {
		out = appendNotifications(out, k)
	}

	return out
}

// -- popups ----------------------------------------------------------

// OpenPopup adds a detached popup above its parent using an anchor in this context.
func (ctx *Context) OpenPopup(w, anchor, parent Widget) {
	popup, owner, parentPopup := BaseOf(w), BaseOf(anchor), BaseOf(parent)
	if popup == nil || popup.CtxRoot != nil || popup.Parent != nil {
		return
	}

	if owner != nil && owner.Ctx() != ctx {
		return
	}

	if parentPopup == nil { // opened from inside a popup: nest under it
		for nd := owner; nd != nil && parentPopup == nil; nd = nd.Parent {
			if ctx.PopupIndex(nd) >= 0 {
				parentPopup = nd
			}
		}
	}

	if parentPopup != nil && ctx.PopupIndex(parentPopup) >= 0 {
		ctx.ClosePopupsAfter(parentPopup)
	} else {
		ctx.ClosePopups()
	}

	if owner != nil {
		popup.Parent = owner
	} else {
		popup.Parent = ctx.Root
	}

	ctx.mountMotions(popup)

	ctx.Popups = append(ctx.Popups, popup)
	ctx.openPopupTooltip()

	if ctx.WinW > 0 {
		PopupPlace(popup, ctx.WinW, ctx.WinH)
	}

	Invalidate(popup)

	if owner != nil {
		Invalidate(owner)
	}
}

// ClosePopupsAfter closes everything above widget, or all popups if widget is absent.
func (ctx *Context) ClosePopupsAfter(widget Widget) {
	after := BaseOf(widget)
	keep := 0

	if after != nil {
		keep = ctx.PopupIndex(after) + 1
	}

	for len(ctx.Popups) > keep {
		p := ctx.Popups[len(ctx.Popups)-1]

		ctx.Popups = ctx.Popups[:len(ctx.Popups)-1]

		Invalidate(p)
		ctx.forget(p)

		owner := p.Parent
		if owner != nil {
			Invalidate(owner)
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

// ClosePopups closes the entire stack, topmost first.
func (ctx *Context) ClosePopups() {
	ctx.ClosePopupsAfter(nil)
}

// PopupIndex returns the widget's stack index or -1 if absent.
func (ctx *Context) PopupIndex(widget Widget) int {
	popup := BaseOf(widget)
	for i, p := range ctx.Popups {
		if p == popup {
			return i
		}
	}

	return -1
}

// PopupCount returns the number of open popups.
func (ctx *Context) PopupCount() int {
	return len(ctx.Popups)
}

// Popup returns the popup at index i or nil if out of range.
func (ctx *Context) Popup(i int) *Base {
	if i >= 0 && i < len(ctx.Popups) {
		return ctx.Popups[i]
	}

	return nil
}

// PopupOwner returns the owner of popup i or nil if out of range.
func (ctx *Context) PopupOwner(i int) *Base {
	if i >= 0 && i < len(ctx.Popups) {
		return ctx.Popups[i].Parent
	}

	return nil
}

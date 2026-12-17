// The undo stack, the scrolled-view machinery and the popup list:
// the rest of upstream kit_core.c's shared machinery. Faithful port
// of bk_undo_record/BK_undo/BK_redo/undo_forget, view_of/
// bk_view_fractions/bk_views_check, and the popup open/close stack.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "math"

// Undo kinds: 0 number, 1 text, 2 color.
const (
	UndoNumber = 0
	UndoText   = 1
	UndoColor  = 2
)

// maxUndo is BK_MAX_UNDO.
const maxUndo = 128

// undoEntry is BKUndo: the "before" and "after" of one node's edit.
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

// recordUndo is bk_undo_record: the "before" of an edit, grouped by
// interaction; a typing burst within 24 interactions is one step.
// The C stub in core.go is replaced by this implementation at init.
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
	ctx.Undo = ctx.Undo[:ctx.UndoPos]
	ctx.NUndo = ctx.UndoPos
	if ctx.NUndo == maxUndo { // the oldest step goes
		ctx.Undo = ctx.Undo[1:]
		ctx.NUndo--
	}

	ctx.Undo = append(ctx.Undo, u)
	ctx.NUndo = len(ctx.Undo)
	ctx.UndoPos = ctx.NUndo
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

// UndoOnce is BK_undo: one step back, the whole interaction group at
// once.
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

// RedoOnce is BK_redo.
func (ctx *Context) RedoOnce() bool {
	if ctx.UndoPos >= ctx.NUndo {
		return false
	}

	group := ctx.Undo[ctx.UndoPos].interaction
	for ctx.UndoPos < ctx.NUndo && ctx.Undo[ctx.UndoPos].interaction == group {
		undoApply(ctx, &ctx.Undo[ctx.UndoPos], 1)
		ctx.UndoPos++
	}

	return true
}

// UndoDepth is BK_undo_depth.
func (ctx *Context) UndoDepth() (undo, redo int) {
	return ctx.UndoPos, ctx.NUndo - ctx.UndoPos
}

// undoForget is undo_forget: a leaving subtree's steps are dropped.
func (ctx *Context) undoForget(subtree *Base) {
	w := 0
	pos := ctx.UndoPos
	newPos := pos

	for i := range ctx.NUndo {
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
	ctx.NUndo = w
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

// notify is the C's Notify pair.
type notify struct {
	node *Base
	kind int
}

// viewsCheck is bk_views_check: tell the host what layout and input
// changed — a widget's geometry (Tk's <Configure>) and scrolled views.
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

// viewWatchers is the C's g_view_watchers: > 0 once any node asked
// for view events.
var viewWatchers int

func (ctx *Context) viewWatchers() bool {
	return viewWatchers > 0
}

const maxNotify = 128 // Notify changed[128]

func appendNotifications(out []notify, n *Base) []notify {
	if len(out) >= maxNotify {
		return out
	}
	if n.configured {
		n.configured = false
		out = append(out, notify{n, EvConfigure})
	}
	if n.ViewEventsEnabled() && len(out) < maxNotify {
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

// maxPopups is BK_MAX_POPUPS: at the cap the new popup is freed.
const maxPopups = 16

// OpenPopup is bk_open_popup: a popup joins the stack above its owner
// (nested popups close their younger siblings first).
func (ctx *Context) OpenPopup(w, anchor, parent Widget) {
	popup, owner, parentPopup := BaseOf(w), BaseOf(anchor), BaseOf(parent)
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
	if len(ctx.Popups) == maxPopups {
		popup.Free()

		return
	}
	if owner != nil {
		popup.Parent = owner
	} else {
		popup.Parent = ctx.Root
	}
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

// ClosePopupsAfter is bk_close_popups_after: keep 0..index+1.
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
		// free_popup: only the popover panel's body is borrowed
		if p.Has(CapBorrowedBody) && len(p.Kids) > 0 {
			body := p.Kids[0]
			p.Kids = nil
			body.Parent = owner
		}
		p.Parent = nil
		p.Free()
	}
	ctx.Request()
}

// ClosePopups is BK_close_popups.
func (ctx *Context) ClosePopups() {
	ctx.ClosePopupsAfter(nil)
}

// PopupIndex is bk_popup_index.
func (ctx *Context) PopupIndex(widget Widget) int {
	popup := BaseOf(widget)
	for i, p := range ctx.Popups {
		if p == popup {
			return i
		}
	}

	return -1
}

// PopupCount is BK_popup_count.
func (ctx *Context) PopupCount() int {
	return len(ctx.Popups)
}

// Popup is BK_popup.
func (ctx *Context) Popup(i int) *Base {
	if i >= 0 && i < len(ctx.Popups) {
		return ctx.Popups[i]
	}

	return nil
}

// PopupOwner is BK_popup_owner.
func (ctx *Context) PopupOwner(i int) *Base {
	if i >= 0 && i < len(ctx.Popups) {
		return ctx.Popups[i].Parent
	}

	return nil
}

func init() {
	recordUndo = recordUndoImpl
}

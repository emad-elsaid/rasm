// Kernel operations shared by widget packages.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"
	"strconv"

	"github.com/emad-elsaid/bui-go/core"
)

// CancelPress is bk_cancel_press for a host taking the pointer (X11 move):
// the held button cancels and its release clicks nothing.
func CancelPress(ctx *Context, mods int) {
	if ctx != nil {
		ctx.cancelPress(mods)
	}
}

// Is reports whether the widget at n implements T.
func Is[T Widget](w Widget) bool {
	n := BaseOf(w)
	if n == nil {
		return false
	}
	_, ok := n.Widget.(T)

	return ok
}

// As returns the concrete owner of w or the zero value if its type does not match.
func As[T Widget](w Widget) T {
	var owner T
	if n := BaseOf(w); n != nil {
		owner, _ = n.Widget.(T)
	}

	return owner
}

// Emit is bk_emit: the context's host hears the event.
func Emit(w Widget, kind int, ref any, a, b float64) {
	n := BaseOf(w)
	if n == nil {
		return
	}
	if ctx := n.Ctx(); ctx != nil {
		ctx.Emit(n, kind, ref, a, b)
	}
}

// Changed is bk_changed: invalidate, the kit hook, then the event with
// the new value as its payload.
func Changed(w Widget) {
	n := BaseOf(w)
	if n == nil {
		return
	}
	Invalidate(n)
	if hook, ok := n.Widget.(interface{ beforeChange() }); ok {
		hook.beforeChange()
	}
	var value float64
	if s, ok := n.Widget.(interface{ ScalarValue() float64 }); ok {
		value = s.ScalarValue()
	}
	Emit(n, EvChange, nil, value, 0)
}

// NodeHasImage reports whether the node has an image source.
func NodeHasImage(w Widget) bool {
	n := BaseOf(w)

	return n != nil && nodeImageRef(n) != nil
}

// DrawNodeImage is nodeImageDraw: the node's image in r, at alpha.
func (rd *Renderer) DrawNodeImage(n *Base, r Rect, alpha float32) {
	rd.nodeImageDraw(n, r, alpha)
}

// DrawNodeImageFit is imageRefDraw: the node's image with an explicit fit,
// frame and destination box (the media widget primitive).
func (rd *Renderer) DrawNodeImageFit(n *Base, fit, frame int, box [4]float32, alpha float32) {
	rd.imageRefDraw(n.Ctx(), nodeImageRef(n), fit, frame, box, alpha)
}

// RecordUndo is bk_undo_record: the "before" of an edit.
func RecordUndo(w Widget, kind int) {
	if n := BaseOf(w); n != nil {
		recordUndo(n, kind)
	}
}

// NodeRect is bk_node_rect.
func NodeRect(w Widget) Rect {
	n := BaseOf(w)
	if n == nil {
		return Rect{}
	}

	return R(n.X, n.Y, n.W, n.H)
}

// AlphaOr is a widget's alpha while enabled.
func AlphaOr(w Widget, on, off float32) float32 {
	n := BaseOf(w)
	if n == nil {
		return off
	}
	if n.Enabled() {
		return on
	}

	return off
}

// StateOf is state_of: the theme state flags for a widget.
func StateOf(w Widget) int {
	n := BaseOf(w)
	if n == nil {
		return 0
	}
	st := 0
	if !n.Enabled() {
		st |= STDisabled
	} else if n.Hovered() {
		st |= STHover
	}
	if c, ok := n.Widget.(interface{ Embossed() bool }); ok && !c.Embossed() {
		st |= STNoEmboss
	}
	if selected, ok := n.Widget.(interface{ IsSelected() bool }); ok && selected.IsSelected() {
		st = (st &^ STHover) | STSelect // part of a multi-drag, or held
	}
	if button, ok := n.Widget.(interface{ IsActiveDefault() bool }); ok && button.IsActiveDefault() {
		st |= STActiveDefault
	}
	// aligned column: only the bottom button draws the emboss
	if col := As[*Column](n.Parent); col != nil && col.Align && n.Corners&(CnrBL|CnrBR) == 0 {
		st |= STAlignDown
	}

	return st
}

// FormatNumber formats a value using the field's integer and precision settings.
func (r *NumericRange) FormatNumber(v float64) string {
	if r.Integer {
		return strconv.Itoa(int(math.Floor(v + 0.5)))
	}
	prec := r.Precision
	if prec <= 6 {
		prec = core.CalcFloatPrecision(prec, v)
	}

	return strconv.FormatFloat(v, 'f', prec, 64)
}

// BeginEdit is bk_begin_edit: another field's edit confirms first, but
// the C leaves that field's edit pointer in place.
func BeginEdit(w Widget, text string, selectAll bool) {
	n := BaseOf(w)
	field, ok := n.owner().(interface{ editingState() *Editing })
	if !ok {
		return
	}
	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != nil && ctx.Focus != n {
		ctx.ImeCommit() // another field takes over: the composition stays in this one
		f := ctx.Focus
		ctx.Focus = nil
		if editor, ok := f.Widget.(Editor); ok {
			editor.FinishEdit(true)
		}
	}
	edit := NewTextEdit(text, selectAll)
	if style, ok := n.Widget.(interface{ InputStyle() (string, rune) }); ok {
		_, edit.Mask = style.InputStyle()
	}
	field.editingState().Edit = edit
	if ctx != nil {
		ctx.Focus = n
		ctx.Cursor = -1 // re-evaluate (text cursor)
	}
	Invalidate(n)
}

// EditKey is bk_edit_key.
func EditKey(w Widget, e *InputEvent) int {
	n := BaseOf(w)
	if activeEdit(n) == nil {
		return 0
	}
	ctx := n.Ctx()
	res := TeKey(activeEdit(n), ctx, e.Text, e.Keysym, e.Mods)
	if (res == TEConfirm || res == TECancel) && ctx != nil {
		ctx.EndEdit(res == TEConfirm)
	} else if (res == TENext || res == TEPrev) && ctx != nil {
		ctx.EndEdit(true)
		dir := 1
		if res == TEPrev {
			dir = -1
		}
		EditNext(n, dir) // bk_edit_next
	}
	Invalidate(n)

	return 1
}

// isEditable is is_editable: a field the Tab walk visits.
func isEditable(n *Base) bool {
	return n.Has(CapTextInput | CapTabStop)
}

// collectEditable is collect_editable.
func collectEditable(n *Base, out []*Base) []*Base {
	if !n.Visible() || len(out) >= 512 {
		return out
	}
	if n.Meta.Flags&ClsCollapsible != 0 && collapsed(n) {
		return out
	}
	if isEditable(n) && n.Enabled() {
		out = append(out, n)
	}

	for _, k := range n.Kids {
		out = collectEditable(k, out)
	}

	return out
}

// nextEditable is bk_next_editable.
func nextEditable(from *Base, dir int) *Base {
	top := from
	for top.Parent != nil {
		top = top.Parent
	}
	list := collectEditable(top, nil)
	at := -1

	for i, n := range list {
		if n == from {
			at = i
		}
	}
	if at < 0 || len(list) < 2 {
		return nil
	}

	return list[(at+dir+len(list))%len(list)]
}

// EditNext is bk_edit_next.
func EditNext(widget Widget, dir int) {
	from := BaseOf(widget)
	if next := nextEditable(from, dir); next != nil {
		if c, ok := next.Widget.(Activator); ok {
			c.Activate()
		}
	}
}

// NewSplit creates a split node.
func NewSplit() *Split {
	w := &Split{Split: 0.4}
	InitBase(w, &w.StackLayout)

	return w
}

// NewScroll creates a scroll node.
func NewScroll() *Scroll {
	w := &Scroll{}
	InitBase(w, &w.RowCount, &w.VerticalScroll)

	return w
}

// NewFrame creates a frame node.
func NewFrame() *Frame {
	w := &Frame{}
	InitBase(w, &w.Background, &w.Caption)

	return w
}

// NewCustom creates a custom node.
func NewCustom() *Custom {
	w := &Custom{}
	InitBase(w)
	c := &w.data
	c.node = w
	customsMu.Lock()
	customs = append([]*customData{c}, customs...)
	customsMu.Unlock()

	return w
}

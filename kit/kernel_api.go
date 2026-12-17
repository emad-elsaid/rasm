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
	n := baseOf(w)
	if n == nil {
		return false
	}
	_, ok := n.Widget.(T)

	return ok
}

// Emit is bk_emit: the context's host hears the event.
func Emit(w Widget, kind int, ref any, a, b float64) {
	n := baseOf(w)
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
	n := baseOf(w)
	if n == nil {
		return
	}
	Invalidate(n)
	if n.OnChange != nil {
		n.OnChange(n)
	}
	Emit(n, EvChange, nil, n.Value, 0)
}

// NodeHasImage reports whether the node has an image source.
func NodeHasImage(w Widget) bool {
	n := baseOf(w)

	return n != nil && nodeImageRef(n) != nil
}

// DrawNodeImage is nodeImageDraw: the node's image in r, at alpha.
func (rd *Renderer) DrawNodeImage(n *Node, r Rect, alpha float32) {
	rd.nodeImageDraw(n, r, alpha)
}

// DrawNodeImageFit is imageRefDraw: the node's image with an explicit fit,
// frame and destination box (the media widget primitive).
func (rd *Renderer) DrawNodeImageFit(n *Node, fit, frame int, box [4]float32, alpha float32) {
	rd.imageRefDraw(n.Ctx(), nodeImageRef(n), fit, frame, box, alpha)
}

// RecordUndo is bk_undo_record: the "before" of an edit.
func RecordUndo(w Widget, kind int) {
	if n := baseOf(w); n != nil {
		recordUndo(n, kind)
	}
}

// NodeRect is bk_node_rect.
func NodeRect(w Widget) Rect {
	n := baseOf(w)
	if n == nil {
		return Rect{}
	}

	return R(n.X, n.Y, n.W, n.H)
}

// AlphaOr is a widget's alpha while enabled.
func AlphaOr(w Widget, on, off float32) float32 {
	n := baseOf(w)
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
	n := baseOf(w)
	if n == nil {
		return 0
	}
	st := 0
	if !n.Enabled() {
		st |= STDisabled
	} else if n.Hovered() {
		st |= STHover
	}
	if n.Flags&NFEmboss == 0 {
		st |= STNoEmboss
	}
	if n.Flags&(NFSelected|NFSelect) != 0 {
		st = (st &^ STHover) | STSelect // part of a multi-drag, or held
	}
	if n.Flags&NFActiveDefault != 0 {
		st |= STActiveDefault
	}
	// aligned column: only the bottom button draws the emboss
	if n.Parent != nil && n.Parent.Flags&NFAlign != 0 && n.Corners&(CnrBL|CnrBR) == 0 &&
		n.Parent.Has(CapColumn) {
		st |= STAlignDown
	}

	return st
}

// FormatNumber is format_number.
func FormatNumber(w Widget, v float64) string {
	n := baseOf(w)
	if n == nil {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	if n.Flags&NFInteger != 0 {
		return strconv.Itoa(int(math.Floor(v + 0.5)))
	}
	// Blender's UI_calc_float_precision: more decimals for small values
	prec := n.Precision
	if prec <= 6 {
		prec = core.CalcFloatPrecision(n.Precision, v)
	}

	return strconv.FormatFloat(v, 'f', prec, 64)
}

// BeginEdit is bk_begin_edit: another field's edit confirms first, but
// the C leaves that field's edit pointer in place.
func BeginEdit(w Widget, text string, selectAll bool) {
	n := baseOf(w)
	if n == nil {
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
	n.Edit = NewTextEdit(text, selectAll)
	n.Edit.Mask = n.Mask
	if ctx != nil {
		ctx.Focus = n
		ctx.Cursor = -1 // re-evaluate (text cursor)
	}
	Invalidate(n)
}

// EditKey is bk_edit_key.
func EditKey(w Widget, e *InputEvent) int {
	n := baseOf(w)
	if n == nil {
		return 0
	}
	ctx := n.Ctx()
	res := TeKey(n.Edit, ctx, e.Text, e.Keysym, e.Mods)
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
func isEditable(n *Node) bool {
	return n.Has(CapTextInput | CapTabStop)
}

// collectEditable is collect_editable.
func collectEditable(n *Node, out []*Node) []*Node {
	if !n.Visible() || len(out) >= 512 {
		return out
	}
	if n.Meta.Flags&ClsCollapsible != 0 && n.Flags&NFCollapsed != 0 {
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
func nextEditable(from *Node, dir int) *Node {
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
func EditNext(from *Node, dir int) {
	if next := nextEditable(from, dir); next != nil {
		if c, ok := next.Widget.(Activator); ok {
			c.Activate()
		}
	}
}

// NewColumn creates a column node.
func NewColumn() *Column {
	w := &Column{}
	InitBase(w)

	return w
}

// NewRow creates a row node.
func NewRow() *Row {
	w := &Row{}
	InitBase(w)

	return w
}

// NewSplit creates a split node.
func NewSplit() *Split {
	w := &Split{}
	InitBase(w)

	return w
}

// NewGrid creates a grid node.
func NewGrid() *Grid {
	w := &Grid{}
	InitBase(w)
	w.Columns = 2

	return w
}

// NewBox creates a box node.
func NewBox() *Box {
	w := &Box{}
	InitBase(w)
	w.Padding = IRound(0.3 * float32(Unit()))

	return w
}

// NewLabel creates a label node.
func NewLabel() *Label {
	w := &Label{}
	InitBase(w)

	return w
}

// NewSeparator creates a separator node.
func NewSeparator() *Separator {
	w := &Separator{}
	InitBase(w)
	w.Factor = 0.5

	return w
}

// NewScroll creates a scroll node.
func NewScroll() *Scroll {
	w := &Scroll{}
	InitBase(w)

	return w
}

// NewScrollbar creates a scrollbar node.
func NewScrollbar() *Scrollbar {
	w := &Scrollbar{}
	n := InitBase(w)
	n.Flags |= NFVertical
	n.Value = 0
	n.Factor = 1

	return w
}

// NewFrame creates a frame node.
func NewFrame() *Frame {
	w := &Frame{}
	InitBase(w)

	return w
}

// NewCanvas creates a canvas node.
func NewCanvas() *Canvas {
	w := &Canvas{}
	InitBase(w)

	return w
}

// NewCustom creates a custom node.
func NewCustom() *Custom {
	w := &Custom{}
	n := InitBase(w)
	c := &w.data
	c.node = n
	customsMu.Lock()
	customs = append([]*customData{c}, customs...)
	customsMu.Unlock()

	return w
}

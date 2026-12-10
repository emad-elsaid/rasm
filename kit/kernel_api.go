// Kernel API: the generic operations widget packages use. Nothing here
// names a leaf widget class; capability bits and class hooks carry what
// the kernel must know about a widget.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

// CancelPress is bk_cancel_press for a host taking the pointer (X11 move):
// the held button cancels and its release clicks nothing.
func CancelPress(ctx *Context, mods int) {
	if ctx != nil {
		ctx.cancelPress(mods)
	}
}

// SameClass compares class names so a registry replacement keeps behavior.
func SameClass(n *Node, cls *Class) bool {
	return n != nil && n.Class != nil && cls != nil && n.Class.Name == cls.Name
}

// Emit is bk_emit: the context's host hears the event.
func Emit(n *Node, kind int, ref any, a, b float64) {
	if ctx := n.Ctx(); ctx != nil {
		ctx.Emit(n, kind, ref, a, b)
	}
}

// Changed is bk_changed: invalidate, the kit hook, then the event with
// the new value as its payload.
func Changed(n *Node) {
	invalidate(n)
	if n.OnChange != nil {
		n.OnChange(n)
	}
	Emit(n, EvChange, nil, n.Value, 0)
}

// Invalidate marks a node for redraw (bk_invalidate).
func Invalidate(n *Node) { invalidate(n) }

// NodeHasImage reports whether the node has an image source.
func NodeHasImage(n *Node) bool { return nodeImageRef(n) != nil }

// DrawNodeImage is nodeImageDraw: the node's image in r, at alpha.
func (rd *Renderer) DrawNodeImage(n *Node, r Rect, alpha float32) { rd.nodeImageDraw(n, r, alpha) }

// DrawNodeImageFit is imageRefDraw: the node's image with an explicit fit,
// frame and destination box (the media widget primitive).
func (rd *Renderer) DrawNodeImageFit(n *Node, fit, frame int, box [4]float32, alpha float32) {
	rd.imageRefDraw(n.Ctx(), nodeImageRef(n), fit, frame, box, alpha)
}

// RecordUndo is bk_undo_record: the "before" of an edit.
func RecordUndo(n *Node, kind int) { recordUndo(n, kind) }

// NodeRect is bk_node_rect.
func NodeRect(n *Node) Rect { return R(n.X, n.Y, n.W, n.H) }

// ColumnClass is the aligned column container class.
func ColumnClass() *Class { return columnClass }

// PanelClass is the collapsible panel class.
func PanelClass() *Class { return panelClass }

// SeparatorClass is the separator widget class.
func SeparatorClass() *Class { return separatorClass }

// AlphaOr is a widget's alpha while enabled.
func AlphaOr(n *Node, on, off float32) float32 {
	if n.Enabled() {
		return on
	}
	return off
}

// StateOf is state_of: the theme state flags for a widget.
func StateOf(n *Node) int {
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
		n.Parent.Class.Has(CapColumn) {
		st |= STAlignDown
	}
	return st
}

// FormatNumber is format_number.
func FormatNumber(n *Node, v float64) string {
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

// isDegrees is is_degrees.
func isDegrees(n *Node) bool { return strings.Contains(n.Suffix, "°") }

// snapFloat is snap_float.
func snapFloat(v, rng float64, small bool) float64 {
	f := 1.0
	if small {
		f = 0.1
	}
	if rng < 2.10 {
		return math.Round(v*10.0/f) * 0.1 * f
	}
	if rng < 21.0 {
		return math.Round(v/f) * f
	}
	return math.Round(v*0.1/f) * 10.0 * f
}

// Snap is snap: Ctrl snaps, Shift makes it finer, the limits never snap.
func Snap(n *Node, v float64, mods int) float64 {
	if mods&Ctrl == 0 || v == n.Vmin || v == n.Vmax {
		return v
	}
	small := mods&Shift != 0
	if n.Flags&NFInteger != 0 {
		t := int64(v)
		m := int64(10)
		if small {
			m = 100
		}
		return float64(m * (t / m))
	}
	rng := n.Vmax - n.Vmin
	if n.Class.Has(CapSliderInput) {
		// numedit_but_SLI: Shift makes the snap finer by ten
		if small {
			if rng < 2.10 {
				return math.Round(v*100.0) * 0.01
			}
			if rng < 21.0 {
				return math.Round(v*10.0) * 0.1
			}
			return math.Round(v)
		}
		return snapFloat(v, rng, false)
	}
	// too coarse for unbounded floats, but allowed for degrees
	if rng >= 21.0 && !isDegrees(n) {
		rng = 20.0
	}
	return snapFloat(v, rng, small)
}

// BeginEdit is bk_begin_edit: another field's edit confirms first, but
// the C leaves that field's edit pointer in place.
func BeginEdit(n *Node, text string, selectAll bool) {
	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != nil && ctx.Focus != n {
		ctx.ImeCommit() // another field takes over: the composition stays in this one
		f := ctx.Focus
		ctx.Focus = nil
		if f.Class.CanFinishEdit() {
			f.Class.FinishEdit(f, true)
		}
	}
	n.Edit = NewTextEdit(text, selectAll)
	n.Edit.Mask = n.Mask
	if ctx != nil {
		ctx.Focus = n
		ctx.Cursor = -1 // re-evaluate (text cursor)
	}
	invalidate(n)
}

// EditKey is bk_edit_key.
func EditKey(n *Node, e *InputEvent) int {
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
	invalidate(n)
	return 1
}

// isEditable is is_editable: a field the Tab walk visits.
func isEditable(n *Node) bool {
	return n.Class.Has(CapTextInput) || n.Class.Has(CapNumberInput) ||
		n.Class.Has(CapSliderInput)
}

// collectEditable is collect_editable.
func collectEditable(n *Node, out []*Node) []*Node {
	if !n.Visible() || len(out) >= 512 {
		return out
	}
	if n.Class.Has(CapPanel) && n.Flags&NFCollapsed != 0 {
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
	next := nextEditable(from, dir)
	if next != nil && next.Class.CanActivate() {
		next.Class.Activate(next)
	}
}

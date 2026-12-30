// SPDX-License-Identifier: GPL-3.0-or-later

// Kernel operations shared by widget packages.

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/input"
)

// Is reports whether the widget at n implements T.
func Is[T Widget](w Widget) bool {
	n := BaseOf(w)
	if n == nil {
		return false
	}

	_, ok := n.widget.(T)

	return ok
}

// As returns the concrete owner of w or the zero value if its type does not match.
func As[T Widget](w Widget) T {
	var owner T

	if n := BaseOf(w); n != nil {
		owner, _ = n.widget.(T)
	}

	return owner
}

// Emit sends a widget event to the context's host.
func Emit(w Widget, kind int, ref any, a, b float64) {
	n := BaseOf(w)
	if n == nil {
		return
	}

	if ctx := n.Ctx(); ctx != nil {
		ctx.Emit(n, kind, ref, a, b)
	}
}

// Changed invalidates the widget, runs its change hook and emits the value if still mounted in the same context.
func Changed(w Widget) {
	n := BaseOf(w)
	if n == nil {
		return
	}

	n.Invalidate()

	// WithChangeDispatch must call dispatchChange once synchronously with its own base.
	if owner, ok := n.widget.(interface{ WithChangeDispatch(send func(*Base)) }); ok {
		owner.WithChangeDispatch(dispatchChange)

		return
	}

	dispatchChange(n)
}

// NodeRect returns the widget bounds or an empty rectangle for nil.
func NodeRect(w Widget) image.Rectangle {
	n := BaseOf(w)
	if n == nil {
		return image.Rectangle{}
	}

	return Pixels(n.X, n.Y, n.W, n.H)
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

// StateOf returns the widget's theme state flags.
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

	if c, ok := n.widget.(interface{ Embossed() bool }); ok && !c.Embossed() {
		st |= STNoEmboss
	}

	if selected, ok := n.widget.(interface{ IsSelected() bool }); ok && selected.IsSelected() {
		st = (st &^ STHover) | STSelect // part of a multi-drag, or held
	}

	if button, ok := n.widget.(interface{ IsActiveDefault() bool }); ok && button.IsActiveDefault() {
		st |= STActiveDefault
	}

	parent := As[interface {
		Widget
		ChildState(child *Base) int
	}](n.parent)
	if parent != nil {
		st |= parent.ChildState(n)
	}

	return st
}

// EditNext moves focus to the next Tab stop in the given direction.
func EditNext(widget Widget, dir int) {
	from := BaseOf(widget)
	next := nextEditable(from, dir)

	if next == nil {
		return
	}

	editor, ok := next.widget.(interface {
		Activator
		Editor
	})
	if ok {
		editor.Activate()
	} else if ctx := from.Ctx(); ctx != nil && ctx.TakeFocus(next) {
		next.Invalidate()
	}
}

func dispatchChange(n *Base) {
	ctx := n.Ctx()

	if hook, ok := n.widget.(interface{ beforeChange() }); ok {
		hook.beforeChange()
	}

	if ctx == nil || ctx.closed || n.Ctx() != ctx {
		return
	}

	var value float64

	if s, ok := n.widget.(interface{ ScalarValue() float64 }); ok {
		value = s.ScalarValue()

		if n.Ctx() != ctx {
			return
		}
	}

	ctx.Emit(n, EvChange, nil, value, 0)
}

func tabKey(n *Base, e *input.Event) bool {
	if !n.Has(FlagTabStop) || e.Ctrl() || e.Alt() {
		return false
	}

	back := input.KeysymIs(e.Keysym, "ISO_Left_Tab")
	if !back && !input.KeysymIs(e.Keysym, "Tab") {
		return false
	}

	if back || e.Shift() {
		EditNext(n, -1)
	} else {
		EditNext(n, 1)
	}

	return true
}

func collectEditable(n *Base, out []*Base) []*Base {
	if _, passive := n.widget.(HoverLayer); passive || !n.Visible() || !n.Enabled() {
		return out
	}

	if collapsed(n) {
		return out
	}

	if n.Has(FlagTabStop) {
		out = append(out, n)
	}

	for _, k := range n.ChildBases() {
		out = collectEditable(k, out)
	}

	return out
}

func nextEditable(from *Base, dir int) *Base {
	top := from
	ctx := from.Ctx()

	for top.parent != nil && (ctx == nil || !ctx.layerRoot(top)) {
		top = top.parent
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

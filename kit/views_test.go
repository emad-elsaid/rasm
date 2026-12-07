// Tests for the undo stack, views and popups.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// inputCtx mimics the input entry macro: an interaction begins.
func inputBegin(ctx *Context) { ctx.InInput++; ctx.Interaction++ }
func inputEnd(ctx *Context) {
	ctx.InInput--
	ctx.viewsCheck()
}

func TestUndoRecordAndStep(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("column")
	root.Add(n)

	// outside an input, nothing records
	SetNum(n, "value", 1)
	_, redo := ctx.UndoDepth()
	require.Zero(t, redo)

	// inside one
	inputBegin(ctx)
	SetNum(n, "set_value", 5)
	inputEnd(ctx)
	undo, _ := ctx.UndoDepth()
	require.Equal(t, 1, undo)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 1.0, GetNum(n, "value"), 0)
	require.True(t, ctx.RedoOnce())
	require.InDelta(t, 5.0, GetNum(n, "value"), 0)
	// redo exhausted; the step is undoable again
	require.False(t, ctx.RedoOnce())
	undo, _ = ctx.UndoDepth()
	require.Equal(t, 1, undo)
}

func TestUndoGroupsOneInteraction(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	a, b := NewNode("column"), NewNode("column")
	root.Add(a)
	root.Add(b)

	// one interaction: two nodes' edits undo together
	inputBegin(ctx)
	SetNum(a, "set_value", 1)
	SetNum(b, "set_value", 2)
	inputEnd(ctx)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 0.0, GetNum(a, "value"), 0)
	require.InDelta(t, 0.0, GetNum(b, "value"), 0)
	require.True(t, ctx.RedoOnce())
	require.InDelta(t, 1.0, GetNum(a, "value"), 0)
	require.InDelta(t, 2.0, GetNum(b, "value"), 0)

	// two interactions undo separately
	inputBegin(ctx)
	SetNum(a, "set_value", 10)
	inputEnd(ctx)
	inputBegin(ctx)
	SetNum(b, "set_value", 20)
	inputEnd(ctx)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 2.0, GetNum(b, "value"), 0)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 1.0, GetNum(a, "value"), 0)
}

func TestUndoTypingBurstIsOneStep(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("column")
	root.Add(n)

	for i := 0; i < 30; i++ {
		inputBegin(ctx)
		SetStr(n, "set_value", string(rune('a'+i%26))+"x")
		inputEnd(ctx)
	}
	undo, _ := ctx.UndoDepth()
	// entries land at interactions 1 and 26: within 24 of the last
	// record's interaction, edits collapse into its step
	require.Equal(t, 2, undo)
}

func TestUndoDropsRedoTail(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("column")
	root.Add(n)

	inputBegin(ctx)
	SetNum(n, "set_value", 1)
	inputEnd(ctx)
	inputBegin(ctx)
	SetNum(n, "set_value", 2)
	inputEnd(ctx)
	require.True(t, ctx.UndoOnce())
	inputBegin(ctx)
	SetNum(n, "set_value", 3) // a new edit drops the redo
	inputEnd(ctx)
	_, redo := ctx.UndoDepth()
	require.Zero(t, redo)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 1.0, GetNum(n, "value"), 0)
}

func TestUndoForgetsSubtree(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	child := NewNode("column")
	root.Add(child)
	inputBegin(ctx)
	SetNum(child, "set_value", 7)
	inputEnd(ctx)
	root.Remove(child)
	undo, _ := ctx.UndoDepth()
	require.Zero(t, undo)
}

// a scrollable class for the view tests
var scrollClass = &Class{
	Name: "scroll-test",
	View: func(n *Node, axis int) (int, int, int) {
		return n.Scroll, 4, 20
	},
	SetView: func(n *Node, axis, first int) { n.Scroll = first },
}

func TestViewFractionsAndScrollKeys(t *testing.T) {
	RegisterClass(scrollClass)
	n := NewNode("scroll-test")

	f, l := ViewFractions(n, 0)
	require.InDelta(t, 0.0, f, 0)
	require.InDelta(t, 0.2, l, 0.01)

	// the xview moveto and scroll-unit keys
	require.True(t, SetNum(n, "yview", 0.5)) // moveto the middle: item 10
	require.Equal(t, 10, n.Scroll)
	require.True(t, SetNum(n, "yscroll", -2)) // up two units
	require.Equal(t, 8, n.Scroll)
	require.InDelta(t, 8.0/20.0, GetNum(n, "yfirst"), 0.01)
	require.InDelta(t, 4.0, GetNum(n, "yvisible"), 0)
	require.InDelta(t, 20.0, GetNum(n, "ytotal"), 0)

	// clamped at the ends
	SetNum(n, "yview", 1)
	require.Equal(t, 16, n.Scroll) // 20 - 4
	SetNum(n, "yscroll", 5)
	require.Equal(t, 16, n.Scroll)
}

func TestViewEventsNotify(t *testing.T) {
	RegisterClass(scrollClass)
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("scroll-test")
	root.Add(n)

	var configure int
	ctx.SetHost(Host{Emit: func(node *Node, kind int, ref any, a, b float64) {
		if kind == EvView {
			configure++
		}
	}})
	SetNum(n, "viewevents", 1)

	// a scroll change emits BK_EV_VIEW once, and only once
	Arrange(n, 0, 0, 100, 20)
	n.Flags |= NFConfigured
	ctx.viewsCheck()
	require.Equal(t, 1, configure)
	n.Scroll = 5
	ctx.viewsCheck()
	require.Equal(t, 2, configure)
	ctx.viewsCheck() // no change: no event
	require.Equal(t, 2, configure)
}

func TestPopupsStack(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	owner := NewNode("column")
	root.Add(owner)

	menu1, menu2, menu3 := NewNode("column"), NewNode("column"), NewNode("column")
	ctx.OpenPopup(menu1, owner, nil)
	ctx.OpenPopup(menu2, owner, menu1) // nested under the first
	require.Equal(t, 2, ctx.PopupCount())
	require.Equal(t, menu1, ctx.Popup(0))
	require.Equal(t, owner, ctx.PopupOwner(0))

	// a sibling closes the nested stack after its parent
	ctx.OpenPopup(menu3, owner, menu1)
	require.Equal(t, 2, ctx.PopupCount()) // menu2 closed, menu3 took it
	require.Equal(t, menu3, ctx.Popup(1))

	// close everything
	ctx.ClosePopups()
	require.Zero(t, ctx.PopupCount())
}

func TestViewEventPayloadIsZero(t *testing.T) {
	RegisterClass(scrollClass)
	root := NewNode("column")
	ctx := NewContext(root)
	n := NewNode("scroll-test")
	root.Add(n)
	var a, b float64
	var kinds int
	ctx.SetHost(Host{Emit: func(node *Node, kind int, ref any, aa, bb float64) {
		if kind == EvView {
			kinds++
			a, b = aa, bb
		}
	}})
	SetNum(n, "viewevents", 1)
	n.Scroll = 3
	ctx.viewsCheck()
	require.Equal(t, 1, kinds)
	require.Zero(t, a) // the host re-reads fractions through GetNum
	require.Zero(t, b)
}

func TestPopupCapFreesNewcomer(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	owner := NewNode("column")
	root.Add(owner)
	// nesting keeps them; an unnested open closes the rest (the C's
	// BK_close_popups branch), so chain each under the last
	var prev *Node
	for i := 0; i < maxPopups; i++ {
		p := NewNode("column")
		ctx.OpenPopup(p, owner, prev)
		prev = p
	}
	require.Equal(t, maxPopups, ctx.PopupCount())
	overflow := NewNode("column")
	ctx.OpenPopup(overflow, owner, prev)
	require.Equal(t, maxPopups, ctx.PopupCount()) // the newcomer freed
	require.Nil(t, overflow.Parent)
}

// Tests for the undo stack, views and popups.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// inputCtx mimics the input entry macro: an interaction begins.
func inputBegin(ctx *Context) {
	ctx.InInput++
	ctx.Interaction++
}

func inputEnd(ctx *Context) {
	ctx.InInput--
	ctx.viewsCheck()
}

func TestUndoRecordAndStep(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	// outside an input, nothing records
	n.SetValueSilent(1)
	_, redo := ctx.UndoDepth()
	require.Zero(t, redo)

	// inside one
	inputBegin(ctx)
	n.SetValue(5)
	inputEnd(ctx)
	undo, _ := ctx.UndoDepth()
	require.Equal(t, 1, undo)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 1.0, n.Value, 0)
	require.True(t, ctx.RedoOnce())
	require.InDelta(t, 5.0, n.Value, 0)
	// redo exhausted; the step is undoable again
	require.False(t, ctx.RedoOnce())
	undo, _ = ctx.UndoDepth()
	require.Equal(t, 1, undo)
}

func TestUndoGroupsOneInteraction(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	a, b := newPropFixture(), newPropFixture()
	root.Add(a)
	root.Add(b)

	// one interaction: two nodes' edits undo together
	inputBegin(ctx)
	a.SetValue(1)
	b.SetValue(2)
	inputEnd(ctx)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 0.0, a.Value, 0)
	require.InDelta(t, 0.0, b.Value, 0)
	require.True(t, ctx.RedoOnce())
	require.InDelta(t, 1.0, a.Value, 0)
	require.InDelta(t, 2.0, b.Value, 0)

	// two interactions undo separately
	inputBegin(ctx)
	a.SetValue(10)
	inputEnd(ctx)
	inputBegin(ctx)
	b.SetValue(20)
	inputEnd(ctx)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 2.0, b.Value, 0)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 1.0, a.Value, 0)
}

func TestUndoTypingBurstIsOneStep(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	for i := range 30 {
		inputBegin(ctx)
		n.SetValueString(string(rune('a'+i%26)) + "x")
		inputEnd(ctx)
	}
	undo, _ := ctx.UndoDepth()
	// entries land at interactions 1 and 26: within 24 of the last
	// record's interaction, edits collapse into its step
	require.Equal(t, 2, undo)
}

func TestUndoDropsRedoTail(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	inputBegin(ctx)
	n.SetValue(1)
	inputEnd(ctx)
	inputBegin(ctx)
	n.SetValue(2)
	inputEnd(ctx)
	require.True(t, ctx.UndoOnce())
	inputBegin(ctx)
	n.SetValue(3) // a new edit drops the redo
	inputEnd(ctx)
	_, redo := ctx.UndoDepth()
	require.Zero(t, redo)
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, 1.0, n.Value, 0)
}

func TestUndoForgetsSubtree(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	child := newPropFixture()
	root.Add(child)
	inputBegin(ctx)
	child.SetValue(7)
	inputEnd(ctx)
	root.Remove(child)
	undo, _ := ctx.UndoDepth()
	require.Zero(t, undo)
}

type scrollTestWidget struct {
	Base
	VerticalScroll
	HorizontalScroll
}

func newScrollTestWidget() *scrollTestWidget {
	w := &scrollTestWidget{}
	InitBase(w, &w.VerticalScroll, &w.HorizontalScroll)

	return w
}

func (w *scrollTestWidget) View(axis int) (int, int, int) {
	if axis == 1 {
		return w.ScrollX, 2, 8
	}

	return w.Scroll, 4, 20
}

func (w *scrollTestWidget) SetView(axis, first int) {
	if axis == 1 {
		w.ScrollX = first

		return
	}
	w.Scroll = first
}

func TestViewFractionsAndScroll(t *testing.T) {
	n := InitBase(newScrollTestWidget())
	f, l := ViewFractions(n, 0)
	require.InDelta(t, 0.0, f, 0)
	require.InDelta(t, 0.2, l, 0.01)

	ViewMoveTo(n, 0, 0.5)
	ViewScroll(n, 0, -2)
	first, visible, total := ViewUnits(n, 0)
	require.Equal(t, 8, first)
	require.Equal(t, 4, visible)
	require.Equal(t, 20, total)
	f, l = ViewFractions(n, 0)
	require.InDelta(t, 0.4, f, 0.01)
	require.InDelta(t, 0.6, l, 0.01)

	ViewMoveTo(n, 1, 0.3125) // 2.5 rounds up to 3
	ViewScroll(n, 1, 1)
	first, _, _ = ViewUnits(n, 1)
	require.Equal(t, 4, first)
	first, _, _ = ViewUnits(n, 0)
	require.Equal(t, 8, first)

	ViewMoveTo(n, 0, 1)
	first, _, _ = ViewUnits(n, 0)
	require.Equal(t, 16, first)
	ViewScroll(n, 0, 5)
	first, _, _ = ViewUnits(n, 0)
	require.Equal(t, 16, first)
	ViewScroll(n, 0, -30)
	first, _, _ = ViewUnits(n, 0)
	require.Zero(t, first)
}

func TestViewEventsNotify(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := InitBase(newScrollTestWidget())
	root.Add(n)

	var configure int
	ctx.Tap = func(e Event) {
		node, kind, ref, a, b := rawOf(e)
		_ = node
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvView {
			configure++
		}
	}
	n.SetViewEvents(true)

	// a scroll change emits BK_EV_VIEW once, and only once
	Arrange(n, 0, 0, 100, 20, testRD)
	n.configured = true
	ctx.viewsCheck()
	require.Equal(t, 1, configure)
	ViewScroll(n, 0, 5)
	ctx.viewsCheck()
	require.Equal(t, 2, configure)
	ctx.viewsCheck() // no change: no event
	require.Equal(t, 2, configure)
}

func TestPopupsStack(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	owner := newTestStack().BaseWidget()
	root.Add(owner)

	menu1, menu2, menu3 := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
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

func TestContextFreeReleasesKeysAndPopups(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	ref := new(int)
	ctx.Bind("ctrl+k", ref)
	pop := newTestStack().BaseWidget()
	ctx.OpenPopup(pop, root, nil)
	require.Equal(t, 1, ctx.PopupCount())

	ctx.Free()
	require.Empty(t, ctx.Keys)
	require.Zero(t, ctx.PopupCount())
	require.Nil(t, root.CtxRoot)
	require.Nil(t, ctx.Root)
	require.NotContains(t, contexts, ctx)
}

func TestContextFreeClearsVacatedSlot(t *testing.T) {
	contextsMu.Lock()
	before := len(contexts)
	contextsMu.Unlock()

	ctx := NewContext(newTestStack())
	ctx.Free()

	contextsMu.Lock()
	defer contextsMu.Unlock()
	require.Equal(t, before, len(contexts))
	require.Nil(t, contexts[:cap(contexts)][before], "the freed context must not stay reachable")
}

func TestViewEventPayloadIsZero(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := InitBase(newScrollTestWidget())
	root.Add(n)
	var a, b float64
	var kinds int
	ctx.Tap = func(e Event) {
		node, kind, ref, aa, bb := rawOf(e)
		_ = node
		_ = kind
		_ = ref
		_ = aa
		_ = bb
		if kind == EvView {
			kinds++
			a, b = aa, bb
		}
	}
	n.SetViewEvents(true)
	ViewScroll(n, 0, 3)
	ctx.viewsCheck()
	require.Equal(t, 1, kinds)
	require.Zero(t, a) // the host re-reads fractions through ViewFractions
	require.Zero(t, b)
}

func TestPopupCapFreesNewcomer(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	owner := newTestStack().BaseWidget()
	root.Add(owner)
	// nesting keeps them; an unnested open closes the rest (the C's
	// BK_close_popups branch), so chain each under the last
	var prev *Base

	for range maxPopups {
		p := newTestStack().BaseWidget()
		ctx.OpenPopup(p, owner, prev)
		prev = p
	}
	require.Equal(t, maxPopups, ctx.PopupCount())
	overflow := newTestStack().BaseWidget()
	ctx.OpenPopup(overflow, owner, prev)
	require.Equal(t, maxPopups, ctx.PopupCount()) // the newcomer freed
	require.Nil(t, overflow.Parent)
}

func TestUndoCapDropsTheOldest(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	for i := 1; i <= maxUndo+3; i++ {
		inputBegin(ctx)
		n.SetValue(float64(i))
		inputEnd(ctx)
	}
	require.Len(t, ctx.Undo, maxUndo)
	require.Equal(t, maxUndo, ctx.NUndo)

	for i := range ctx.Undo {
		require.NotNil(t, ctx.Undo[i].node, "entry %d", i)
	}
	// the newest steps stay: undo restores the value before the last one
	require.True(t, ctx.UndoOnce())
	require.InDelta(t, float64(maxUndo+2), n.Value, 0)
}

func TestSetValueComparesTheClampedValue(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)
	n.SetMin(0)
	n.SetMax(10)
	n.SetValueSilent(10)
	changes := 0
	n.OnChange = func() { changes++ }

	inputBegin(ctx)
	n.SetValue(10.4) // clamps to 10, the current value: no undo, no event
	inputEnd(ctx)
	require.Zero(t, ctx.NUndo)
	require.Zero(t, changes)
	require.InDelta(t, 10.0, n.Value, 0)

	inputBegin(ctx)
	n.SetValue(7)
	inputEnd(ctx)
	require.Equal(t, 1, ctx.NUndo)
	require.Equal(t, 1, changes)
	require.True(t, ctx.UndoOnce())

	// a clamped no-op does not prune the redo tail either
	inputBegin(ctx)
	n.SetValue(10.4)
	inputEnd(ctx)
	_, redo := ctx.UndoDepth()
	require.Equal(t, 1, redo)

	// the integer round-down is compared after
	n.SetInteger(true)
	n.SetValueSilent(3)
	inputBegin(ctx)
	n.SetValue(3.4)
	inputEnd(ctx)
	require.InDelta(t, 3.0, n.Value, 0)
}

func TestSetValueColorClampsBeforeComparing(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	inputBegin(ctx)
	n.SetValueColor([4]float32{1.5, -1, 0.5, 1})
	inputEnd(ctx)
	require.Equal(t, [4]float32{1, 0, 0.5, 1}, n.Color)
	require.Equal(t, 1, ctx.NUndo)

	inputBegin(ctx)
	n.SetValueColor([4]float32{1.5, -1, 0.5, 1}) // the same after clamping
	inputEnd(ctx)
	require.Equal(t, 1, ctx.NUndo)
}

func TestUndoIgnoresUnsupportedValues(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)
	defer ctx.Free()
	inputBegin(ctx)

	for _, kind := range []int{UndoText, UndoNumber, UndoColor} {
		RecordUndo(root, kind)
	}
	inputEnd(ctx)
	require.False(t, ctx.UndoOnce())
}

func TestEndEditClearsTheTextEdit(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)
	ctx.Focus = &n.Base
	n.Edit = &TextEdit{}

	ctx.EndEdit(false)
	require.Nil(t, ctx.Focus)
	require.Nil(t, n.Edit)
}

func TestForgetClosesOwnedPopupsAndTooltip(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	owner := newTestStack().BaseWidget()
	root.Add(owner)
	pop := newTestStack().BaseWidget()
	ctx.OpenPopup(pop, owner, nil)
	require.Equal(t, 1, ctx.PopupCount())

	ctx.TipNode = owner
	ctx.TipShown = 1
	ctx.LastClickNode = owner
	ctx.forget(owner)

	require.Zero(t, ctx.PopupCount())
	require.Nil(t, ctx.TipNode)
	require.Zero(t, ctx.TipShown)
	require.Nil(t, ctx.LastClickNode)
}

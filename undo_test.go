// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func inputBegin(ctx *Context) {
	ctx.History.inInput++

	ctx.History.interaction++
}

func inputEnd(ctx *Context) {
	ctx.History.inInput--
	ctx.viewsCheck()
}

type captureFixture struct {
	propFixture
	capture func()
}

func (w *captureFixture) ScalarValue() float64 {
	if w.capture != nil {
		w.capture()
	}

	return w.Value
}

func (w *captureFixture) SetTextValue(value string) {
	w.Text = value
	if w.capture != nil {
		w.capture()
	}
}

func TestStoreScalar(t *testing.T) {
	field := &captureFixture{}
	InitBase(field, field.Component())

	ctx := NewContext(field)
	changes := 0

	field.BeforeChange = func() { changes++ }
	field.capture = func() {
		field.capture = nil

		ctx.Free()
		t.Cleanup(NewContext(field).Free)

		field.Value = 7
	}

	inputBegin(ctx)
	StoreScalar(&field.Base, &field.Value, 1, true, false)
	inputEnd(ctx)
	require.True(t, ctx.closed)
	require.InDelta(t, 7, field.Value, 0)
	require.Zero(t, changes)
}

func TestUndoApply(t *testing.T) {
	field := &captureFixture{}
	InitBase(field, field.Component())

	field.Meta.Caps = CapMultilineInput

	ctx := NewContext(field)
	defer ctx.Free()

	inputBegin(ctx)
	field.SetValueString("edited")
	inputEnd(ctx)
	require.True(t, ctx.History.Undo())
	require.Empty(t, field.Text)

	field.capture = func() {
		ctx.Free()

		next := NewContext(field)
		t.Cleanup(next.Free)
		Bind(next)

		next.Tap = func(e Event) {
			require.NotEqual(t, BuiltinKind(EvChange), e.EventKind())
		}
	}

	require.True(t, ctx.History.Redo())
	require.True(t, ctx.closed)
	require.Equal(t, "edited", field.Text)
}

type childUndoFixture struct {
	stackFixture
	capture func()
}

func (w *childUndoFixture) ChildUndo(*Base) func() {
	if w.capture != nil {
		w.capture()
	}

	return nil
}

func TestHistory_Undo(t *testing.T) {
	for _, action := range []string{"close", "detach"} {
		t.Run(action+" before child undo fallback", func(t *testing.T) {
			root := &childUndoFixture{}
			InitBase(root, root.Component())

			field := &captureFixture{}
			InitBase(field, field.Component())
			root.Add(field)

			ctx := NewContext(root)
			defer ctx.Free()

			inputBegin(ctx)
			field.SetValue(1)
			inputEnd(ctx)

			root.capture = func() {
				if action == "close" {
					ctx.Free()
				} else {
					root.Remove(field)
				}
			}
			field.capture = func() { t.Error("fallback getter ran after teardown") }

			require.False(t, ctx.History.Undo())
			require.Nil(t, field.Ctx())
			require.InDelta(t, 1, field.Value, 0)
		})
	}

	t.Run("getter remounts during undo", func(t *testing.T) {
		field := &captureFixture{}
		InitBase(field, field.Component())

		ctx := NewContext(field)
		inputBegin(ctx)
		field.SetValue(1)
		inputEnd(ctx)

		field.capture = func() {
			field.capture = nil

			ctx.Free()
			t.Cleanup(NewContext(field).Free)

			field.Value = 7
		}

		undone := ctx.History.Undo()
		require.True(t, ctx.closed)
		require.InDelta(t, 7, field.Value, 0)
		require.False(t, undone)
	})

	for _, action := range []string{"close", "detach"} {
		t.Run(action+" during undo capture", func(t *testing.T) {
			field := &captureFixture{}
			InitBase(field, field.Component())

			root := newTestStack(field)
			ctx := NewContext(root)

			defer ctx.Free()

			field.capture = func() {
				field.capture = nil

				if action == "close" {
					ctx.Free()
					t.Cleanup(NewContext(root).Free)
				} else {
					root.Remove(field)
					t.Cleanup(NewContext(field).Free)
				}
			}

			inputBegin(ctx)
			RecordUndo(field, UndoNumber)
			inputEnd(ctx)
			require.NotSame(t, ctx, field.Ctx())

			field.Value = 7

			undone := ctx.History.Undo()

			require.InDelta(t, 7, field.Value, 0)
			require.False(t, undone)
		})
	}

	t.Run("Remove group during undo", func(t *testing.T) {
		root := newTestStack()
		group := newTestStack()
		root.Add(group)

		ctx := NewContext(root)

		defer ctx.Free()

		a, b := newPropFixture(), newPropFixture()
		group.Add(a)
		group.Add(b)
		inputBegin(ctx)
		a.SetValue(1)
		b.SetValue(2)
		inputEnd(ctx)

		b.BeforeChange = func() { root.Remove(group) }

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 1, a.Value, 0)
		require.False(t, ctx.History.Undo())
		require.False(t, ctx.History.Redo())
	})

	t.Run("Removal during redo", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		a, b := newPropFixture(), newPropFixture()
		root.Add(a)
		root.Add(b)
		inputBegin(ctx)
		a.SetValue(1)
		b.SetValue(2)
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())

		a.BeforeChange = func() { root.Remove(a) }

		require.True(t, ctx.History.Redo())
		require.InDelta(t, 2, b.Value, 0)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, b.Value, 0)
	})

	t.Run("Evict complete interactions", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		a, b := newPropFixture(), newPropFixture()
		root.Add(a)
		root.Add(b)

		ctx.History.Limit = 2

		inputBegin(ctx)
		a.SetValue(1)
		b.SetValue(2)
		inputEnd(ctx)

		inputBegin(ctx)
		a.SetValue(3)
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())
		require.False(t, ctx.History.Undo())
		require.InDelta(t, 1, a.Value, 0)
		require.InDelta(t, 2, b.Value, 0)
	})

	t.Run("UndoRecordAndStep", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		n := newPropFixture()
		root.Add(n)

		// outside an input, nothing records
		n.Value = 1

		_, redo := ctx.History.Depth()
		require.Zero(t, redo)

		// inside one
		inputBegin(ctx)
		n.SetValue(5)
		inputEnd(ctx)

		undo, _ := ctx.History.Depth()
		require.Equal(t, 1, undo)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 1.0, n.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 5.0, n.Value, 0)
		// redo exhausted; the step is undoable again
		require.False(t, ctx.History.Redo())

		undo, _ = ctx.History.Depth()
		require.Equal(t, 1, undo)
	})

	t.Run("UndoGroupsOneInteraction", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		a, b := newPropFixture(), newPropFixture()
		root.Add(a)
		root.Add(b)

		// one interaction: two nodes' edits undo together
		inputBegin(ctx)
		a.SetValue(1)
		b.SetValue(2)
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0.0, a.Value, 0)
		require.InDelta(t, 0.0, b.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 1.0, a.Value, 0)
		require.InDelta(t, 2.0, b.Value, 0)

		// two interactions undo separately
		inputBegin(ctx)
		a.SetValue(10)
		inputEnd(ctx)
		inputBegin(ctx)
		b.SetValue(20)
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 2.0, b.Value, 0)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 1.0, a.Value, 0)
	})

	t.Run("UndoTypingBurstIsOneStep", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		n := newPropFixture()
		root.Add(n)

		for i := range 30 {
			inputBegin(ctx)
			n.SetValueString(string(rune('a'+i%26)) + "x")
			inputEnd(ctx)
		}

		undo, _ := ctx.History.Depth()
		// entries land at interactions 1 and 26: within 24 of the last
		// record's interaction, edits collapse into its step
		require.Equal(t, 2, undo)
	})

	t.Run("UndoDropsRedoTail", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		n := newPropFixture()
		root.Add(n)

		inputBegin(ctx)
		n.SetValue(1)
		inputEnd(ctx)
		inputBegin(ctx)
		n.SetValue(2)
		inputEnd(ctx)
		require.True(t, ctx.History.Undo())

		inputBegin(ctx)
		n.SetValue(3) // a new edit drops the redo
		inputEnd(ctx)

		_, redo := ctx.History.Depth()
		require.Zero(t, redo)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 1.0, n.Value, 0)
	})

	t.Run("UndoCapDropsTheOldest", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		n := newPropFixture()
		root.Add(n)

		const maxUndo = 160

		ctx.History.Limit = maxUndo
		for i := 1; i <= maxUndo+3; i++ {
			inputBegin(ctx)
			n.SetValue(float64(i))
			inputEnd(ctx)
		}

		require.Len(t, ctx.History.entries, maxUndo)

		for i := range ctx.History.entries {
			require.NotNil(t, ctx.History.entries[i].node, "entry %d", i)
		}

		// the newest steps stay: undo restores the value before the last one
		require.True(t, ctx.History.Undo())
		require.InDelta(t, float64(maxUndo+2), n.Value, 0)
	})

	t.Run("UndoIgnoresUnsupportedValues", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		inputBegin(ctx)

		for _, kind := range []int{UndoText, UndoNumber, UndoColor} {
			RecordUndo(root, kind)
		}

		inputEnd(ctx)
		require.False(t, ctx.History.Undo())
	})
}

func TestHistory_Forget(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)
	child := newPropFixture()
	root.Add(child)
	inputBegin(ctx)
	child.SetValue(7)
	inputEnd(ctx)
	root.Remove(child)

	undo, _ := ctx.History.Depth()

	require.Zero(t, undo)
}

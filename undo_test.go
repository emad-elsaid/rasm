// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type captureFixture struct {
	propFixture

	capture func()
}

type childUndoFixture struct {
	stackFixture

	capture func()
}

type childCaptureFixture struct {
	stackFixture

	capture  func()
	fallback bool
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

	field.Meta.Flags = FlagMultilineInput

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

func TestCaptureEdit(t *testing.T) {
	t.Run("undo during same child flush replaces the redo tail", func(t *testing.T) {
		owner := &childCaptureFixture{}
		InitBase(owner, owner.Component())

		field := newPropFixture()
		owner.Add(field)

		ctx := NewContext(owner)
		defer ctx.Free()

		inputBegin(ctx)
		field.SetValue(1)

		owner.capture = func() {
			owner.capture = nil

			require.True(t, ctx.History.Undo())
		}

		inputBegin(ctx)
		field.SetValue(2)
		inputEnd(ctx)
		inputEnd(ctx)

		require.False(t, ctx.History.Redo())
		require.InDelta(t, 2, field.Value, 0)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, field.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 2, field.Value, 0)
	})

	for _, action := range []string{"twice", "repeatedly"} {
		t.Run("nested edit during retry "+action, func(t *testing.T) {
			owner := &childCaptureFixture{}
			InitBase(owner, owner.Component())

			field := newPropFixture()
			owner.Add(field)

			ctx := NewContext(owner)
			defer ctx.Free()

			edits := 0

			var edit func()

			edit = func() {
				owner.capture = nil
				edits++
				require.Less(t, edits, 32)

				inputBegin(ctx)
				field.SetValue(float64(edits))
				inputEnd(ctx)

				if edits < 2 || action == "repeatedly" {
					owner.capture = func() { owner.capture = edit }
				}
			}
			owner.capture = edit

			inputBegin(ctx)
			field.SetValue(99)
			inputEnd(ctx)

			if action == "repeatedly" {
				depth, _ := ctx.History.Depth()
				require.Equal(t, edits, depth)

				return
			}

			require.Equal(t, 2, edits)
			require.True(t, ctx.History.Undo())
			require.InDelta(t, 2, field.Value, 0)
			require.True(t, ctx.History.Redo())
			require.InDelta(t, 99, field.Value, 0)
		})
	}
}

func TestRecordEdit(t *testing.T) {
	t.Run("independent popup edits last until dismissal", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		defer ctx.Free()

		field := newPropFixture()
		ctx.Popups.Open(newTestStack(field), ctx.Root(), nil)

		inputBegin(ctx)
		field.SetValue(7)
		inputEnd(ctx)
		require.True(t, ctx.History.Undo())
		require.Zero(t, field.Value)

		ctx.Popups.CloseAll()
		require.False(t, ctx.History.Redo())
	})

	t.Run("sibling snapshot edits incoming child", func(t *testing.T) {
		owner := &childCaptureFixture{}
		InitBase(owner, owner.Component())

		first, incoming := newPropFixture(), newPropFixture()
		owner.Add(first)
		owner.Add(incoming)

		ctx := NewContext(owner)
		defer ctx.Free()

		inputBegin(ctx)
		first.SetValue(1)

		owner.capture = func() {
			owner.capture = func() {
				owner.capture = nil

				inputBegin(ctx)
				incoming.SetValue(2)
				inputEnd(ctx)
			}
		}

		incoming.SetValue(3)
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 2, incoming.Value, 0)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, incoming.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 2, incoming.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 3, incoming.Value, 0)
	})

	for _, action := range []string{"detach", "reparent"} {
		t.Run(action+" during initial fallback snapshot", func(t *testing.T) {
			owner := &childCaptureFixture{fallback: true}
			InitBase(owner, owner.Component())

			field := newPropFixture()
			owner.Add(field)

			other := newTestStack()
			ctx := NewContext(newTestStack(owner, other))

			defer ctx.Free()

			owner.capture = func() { owner.Remove(field) }
			if action == "reparent" {
				owner.capture = func() { other.Add(field) }
			}

			inputBegin(ctx)
			field.SetValue(1)
			inputEnd(ctx)

			if action == "reparent" {
				require.Same(t, ctx, field.Ctx())
				require.Same(t, other, field.ParentWidget())
			} else {
				require.Nil(t, field.Ctx())
			}

			require.False(t, ctx.History.Undo())
			require.InDelta(t, 1, field.Value, 0)
		})
	}

	t.Run("sibling removes itself before incoming edit", func(t *testing.T) {
		owner := &childCaptureFixture{}
		InitBase(owner, owner.Component())

		first, next := newPropFixture(), newPropFixture()
		owner.Add(first)
		owner.Add(next)

		ctx := NewContext(owner)
		defer ctx.Free()

		inputBegin(ctx)
		first.SetValue(1)

		owner.capture = func() {
			owner.capture = func() {
				owner.capture = nil

				owner.Remove(first)
			}
		}

		next.SetValue(2)
		inputEnd(ctx)
		require.Nil(t, first.Ctx())
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, next.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 2, next.Value, 0)
	})

	for _, tc := range []struct {
		name    string
		sibling bool
		limit   int
	}{
		{"initial snapshot grouping", false, 0},
		{"initial snapshot limit", false, 1},
		{"sibling snapshot grouping", true, 0},
		{"sibling snapshot limit", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owner := &childCaptureFixture{}
			InitBase(owner, owner.Component())

			first, incoming := newPropFixture(), newPropFixture()
			owner.Add(first)
			owner.Add(incoming)

			nested, following := newPropFixture(), newPropFixture()
			ctx := NewContext(newTestStack(owner, nested, following))

			defer ctx.Free()

			ctx.History.Limit = tc.limit

			inputBegin(ctx)

			edit := func() {
				owner.capture = nil

				inputBegin(ctx)
				nested.SetValue(2)
				inputEnd(ctx)
			}

			if tc.sibling {
				first.SetValue(1)

				owner.capture = func() { owner.capture = edit }
			} else {
				owner.capture = edit
			}

			incoming.SetValue(3)

			if tc.limit == 0 {
				following.SetValue(4)
			}

			inputEnd(ctx)

			if tc.limit > 0 {
				depth, _ := ctx.History.Depth()
				require.Equal(t, 1, depth)
			}

			require.True(t, ctx.History.Undo())
			require.InDelta(t, 0, incoming.Value, 0)
			require.InDelta(t, 0, following.Value, 0)
			require.InDelta(t, 2, nested.Value, 0)

			if tc.limit == 0 {
				require.True(t, ctx.History.Undo())
				require.InDelta(t, 0, nested.Value, 0)
			}
		})
	}
}

func TestHistory_CaptureChildren(t *testing.T) {
	t.Run("undo inside reopened scalar snapshot", func(t *testing.T) {
		owner := &childCaptureFixture{}
		InitBase(owner, owner.Component())

		field := newPropFixture()
		owner.Add(field)

		ctx := NewContext(owner)
		defer ctx.Free()

		inputBegin(ctx)
		field.SetValue(1)
		inputEnd(ctx)

		owner.capture = func() {
			owner.capture = nil

			require.True(t, ctx.History.Undo())
		}

		ctx.inputEntry(func() int {
			field.SetValue(2)

			return 1
		})
		require.InDelta(t, 0, field.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 2, field.Value, 0)
	})

	t.Run("fallback redo survives silent change", func(t *testing.T) {
		owner := &childCaptureFixture{}
		InitBase(owner, owner.Component())

		field := newPropFixture()
		owner.Add(field)

		ctx := NewContext(owner)
		defer ctx.Free()

		inputBegin(ctx)
		field.SetValue(1)

		owner.fallback = true

		inputEnd(ctx)

		field.Value = 9

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, field.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 1, field.Value, 0)
	})

	t.Run("newest child removes itself before an independent snapshot", func(t *testing.T) {
		older, newer := &childCaptureFixture{}, &childCaptureFixture{}
		InitBase(older, older.Component())
		InitBase(newer, newer.Component())

		first, last := newPropFixture(), newPropFixture()
		older.Add(first)
		newer.Add(last)

		ctx := NewContext(newTestStack(older, newer))
		defer ctx.Free()

		inputBegin(ctx)
		first.SetValue(1)
		last.SetValue(2)

		newer.capture = func() { newer.Remove(last) }

		inputEnd(ctx)
		require.Nil(t, last.Ctx())

		first.Value = 9

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, first.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 1, first.Value, 0)
	})

	for _, action := range []string{"remove", "append", "coalesce"} {
		t.Run(action+" during capture", func(t *testing.T) {
			owner := &childCaptureFixture{}
			InitBase(owner, owner.Component())

			field, other := newPropFixture(), newPropFixture()
			owner.Add(field)

			root := newTestStack(owner, other)
			ctx := NewContext(root)

			defer ctx.Free()

			inputBegin(ctx)

			if action == "remove" {
				other.SetValue(3)
			}

			field.SetValue(1)

			owner.capture = func() {
				owner.capture = nil

				ctx.inputEntry(func() int {
					switch action {
					case "remove":
						root.Remove(other)
					case "append":
						other.SetValue(3)
					case "coalesce":
						field.SetValue(2)
					}

					return 1
				})
			}

			inputEnd(ctx)

			want := 1.0
			if action == "coalesce" {
				want = 2
			}

			require.InDelta(t, want, field.Value, 0)

			field.Value = 9

			require.True(t, ctx.History.Undo())
			require.InDelta(t, 0, field.Value, 0)
			require.True(t, ctx.History.Redo())
			require.InDelta(t, want, field.Value, 0)
		})
	}

	for _, action := range []string{"remounts", "reparents"} {
		t.Run("sibling snapshot "+action+" the incoming child", func(t *testing.T) {
			root := &childCaptureFixture{}
			InitBase(root, root.Component())

			first, next := newPropFixture(), newPropFixture()
			root.Add(first)
			root.Add(next)

			other := newTestStack()
			ctx := NewContext(newTestStack(root, other))

			defer ctx.Free()

			inputBegin(ctx)
			first.SetValue(1)

			move := func() { other.Add(next) }
			if action == "remounts" {
				move = func() {
					root.Remove(next)
					t.Cleanup(NewContext(next).Free)
				}
			}

			root.capture = func() { root.capture = move }

			RecordUndo(next, UndoNumber)
			inputEnd(ctx)

			if action == "reparents" {
				require.Same(t, ctx, next.Ctx())
				require.Same(t, other, next.ParentWidget())
			} else {
				require.NotSame(t, ctx, next.Ctx())
			}

			depth, _ := ctx.History.Depth()
			require.Equal(t, 1, depth)
		})
	}

	t.Run("replacement at the same position during child capture", func(t *testing.T) {
		root := &childCaptureFixture{}
		InitBase(root, root.Component())

		field, other := newPropFixture(), newPropFixture()
		root.Add(field)

		ctx := NewContext(newTestStack(root, other))
		defer ctx.Free()

		inputBegin(ctx)
		field.SetValue(1)

		root.capture = func() {
			root.Remove(field)
			ctx.inputEntry(func() int {
				other.SetValue(2)

				return 1
			})
		}

		inputEnd(ctx)

		require.InDelta(t, 2, other.Value, 0)
		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, other.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 2, other.Value, 0)
	})

	for _, action := range []string{"close", "remove"} {
		t.Run(action+" during pending child snapshot", func(t *testing.T) {
			root := &childCaptureFixture{}
			InitBase(root, root.Component())

			field := newPropFixture()
			root.Add(field)

			ctx := NewContext(root)
			defer ctx.Free()

			inputBegin(ctx)
			field.SetValue(1)
			field.SetValueString("edited")

			root.capture = ctx.Free
			if action == "remove" {
				root.capture = func() { root.Remove(field) }
			}

			require.False(t, ctx.History.Undo())
			inputEnd(ctx)
			require.False(t, ctx.History.Redo())
		})
	}
}

func TestUndoCapture(t *testing.T) {
	t.Run("a borrowed child keeps its owner's history across dismissal", func(t *testing.T) {
		owner := &childCaptureFixture{}
		InitBase(owner, owner.Component())

		field := newPropFixture()
		owner.Add(field)

		ctx := NewContext(owner)
		defer ctx.Free()

		popup := newBorrowedPanel()
		ctx.Popups.Open(popup, owner, nil)
		require.Same(t, popup, field.Parent())

		var captured []float64

		owner.capture = func() { captured = append(captured, field.Value) }

		inputBegin(ctx)
		field.SetValue(7)
		inputEnd(ctx)
		require.True(t, ctx.History.Undo())
		require.Equal(t, []float64{0, 7}, captured)
		require.Zero(t, field.Value)

		ctx.Popups.CloseAll()
		require.Same(t, owner, field.ParentWidget())
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 7, field.Value, 0)
	})

	t.Run("plain child keeps its own redo value", func(t *testing.T) {
		root := &childUndoFixture{}
		InitBase(root, root.Component())

		field := newPropFixture()
		root.Add(field)

		ctx := NewContext(root)
		defer ctx.Free()

		inputBegin(ctx)
		field.SetValue(1)
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())
		require.InDelta(t, 0, field.Value, 0)
		require.True(t, ctx.History.Redo())
		require.InDelta(t, 1, field.Value, 0)
	})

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
}

func TestHistory_Undo(t *testing.T) {
	for _, tc := range []struct {
		name string
		same bool
		want float64
	}{
		{"same gesture", true, 0},
		{"earlier gesture", false, 1},
	} {
		t.Run("synchronous undo after removal with surviving "+tc.name, func(t *testing.T) {
			older := &childCaptureFixture{}
			InitBase(older, older.Component())

			owner := &childCaptureFixture{}
			InitBase(owner, owner.Component())

			first, last := newPropFixture(), newPropFixture()
			older.Add(first)
			owner.Add(last)

			ctx := NewContext(newTestStack(older, owner))
			defer ctx.Free()

			inputBegin(ctx)
			first.SetValue(1)

			if !tc.same {
				inputEnd(ctx)
				inputBegin(ctx)
			}

			last.SetValue(2)

			owner.capture = func() { owner.Remove(last) }

			undone := ctx.History.Undo()
			inputEnd(ctx)

			require.Equal(t, tc.same, undone)
			require.InDelta(t, tc.want, first.Value, 0)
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

	t.Run("replacement ends a typing burst", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		n := newPropFixture()
		root.Add(n)
		inputBegin(ctx)
		n.SetValueString("typed")
		RecordUndo(n, UndoTextReplace)
		n.SetTextValue("replacement")
		inputEnd(ctx)

		depth, _ := ctx.History.Depth()
		require.Equal(t, 1, depth)

		inputBegin(ctx)
		n.SetValueString("next")
		inputEnd(ctx)

		require.True(t, ctx.History.Undo())
		require.Equal(t, "replacement", n.Text)
		require.True(t, ctx.History.Undo())
		require.Empty(t, n.Text)
		require.False(t, ctx.History.Undo())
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

func inputBegin(ctx *Context) {
	ctx.History.inInput++

	ctx.History.beginInteraction()
}

func inputEnd(ctx *Context) {
	ctx.History.endInput()
	ctx.viewsCheck()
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

func (w *childUndoFixture) ChildUndo(*Base) func() {
	if w.capture != nil {
		w.capture()
	}

	return nil
}

func (*childUndoFixture) ChildRedo(*Base) func() {
	return func() {}
}

func (w *childCaptureFixture) ChildUndo(child *Base) func() {
	field, ok := child.Widget().(*propFixture)
	if !ok {
		return nil
	}

	value := field.Value

	if w.capture != nil {
		w.capture()
	}

	if w.fallback {
		return nil
	}

	return func() { field.Value = value }
}

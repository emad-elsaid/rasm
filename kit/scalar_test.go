// Tests for the kit node foundation, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScalar_SetValue(t *testing.T) {
	t.Run("NoChangeSetValueIsSilent", func(t *testing.T) {
		w := newPropFixture()
		w.OnChange = func() { t.Error("unexpected change notification") }
		w.SetValueInitial(1)
		w.SetValue(1)
		w.SetValueSilent(2)
		require.Equal(t, 2.0, w.Value)
	})

	t.Run("ChangedPayloadCarriesValue", func(t *testing.T) {
		root := newTestStack().BaseWidget()
		ctx := NewContext(root)
		var got float64
		ctx.Tap = func(e Event) {
			n, kind, ref, a, b := rawOf(e)
			_ = n
			_ = kind
			_ = ref
			_ = a
			_ = b
			if kind == EvChange {
				got = a
			}
		}
		w := newPropFixture()
		root.Add(w)
		w.SetValue(3.5)
		require.InDelta(t, 3.5, got, 0)
	})

	t.Run("SetValueComparesTheClampedValue", func(t *testing.T) {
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
	})
}

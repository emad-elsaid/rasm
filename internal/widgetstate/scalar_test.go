// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

type valueFixture struct {
	rasm.Base
	NumericRange
	next float64
}

func newValueFixture() *valueFixture {
	w := &valueFixture{}
	rasm.InitBase(w, &w.NumericRange)

	w.Meta.Flags |= rasm.ClsInteractive

	return w
}

func (w *valueFixture) Press(*input.Event) int {
	w.SetValue(w.next)

	return 1
}

func TestScalar_SetValueInitial(t *testing.T) {
	t.Run("ConstructorDefaults", func(t *testing.T) {
		w := newValueFixture()
		require.InDelta(t, 0.1, w.Step, 0)
		require.Zero(t, w.Vmin)
		require.InDelta(t, 1.0, w.Vmax, 0)
		require.Equal(t, 3, w.Precision)
	})

	t.Run("CustomWidgetProperties", func(t *testing.T) {
		w := newValueFixture()
		w.SetMin(-2)
		w.SetMax(4)
		w.SetValue(8)
		require.InDelta(t, 4.0, w.Value, 0)
		require.InDelta(t, 4.0, w.Vmax, 0)
		w.SetPrecision(99)
		require.Equal(t, 99, w.Precision)
	})

	t.Run("InitialValueKeepsFirstDefault", func(t *testing.T) {
		w := newValueFixture()
		w.SetValueInitial(0.5)
		require.InDelta(t, 0.5, w.Defval, 0)
		w.SetValueInitial(2)
		require.InDelta(t, 2.0, w.Value, 0)

		w.SetMin(0)
		w.SetMax(1)
		w.SetValueInitial(2)
		require.InDelta(t, 1.0, w.Value, 0)
		w.SetValueSilent(-1)
		require.Zero(t, w.Value)
		require.InDelta(t, 0.5, w.Defval, 0)
	})

	t.Run("IntegerValueRounds", func(t *testing.T) {
		w := newValueFixture()
		w.SetInteger(true)
		w.SetValueInitial(1.6)
		require.InDelta(t, 2.0, w.Value, 0)
		w.SetValueInitial(1.4)
		require.InDelta(t, 1.0, w.Value, 0)
	})
}

func TestScalar_SetValue(t *testing.T) {
	t.Run("NoChangeSetValueIsSilent", func(t *testing.T) {
		w := newValueFixture()

		w.OnChange = func() { t.Error("unexpected change notification") }
		w.SetValueInitial(1)
		w.SetValue(1)
		w.SetValueSilent(2)
		require.InDelta(t, 2.0, w.Value, 0)
	})

	t.Run("ChangedPayloadCarriesValue", func(t *testing.T) {
		w := newValueFixture()
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		var got float64

		ctx.Tap = func(e rasm.Event) {
			if ev, ok := e.(rasm.ChangeEvent); ok {
				got = ev.A
			}
		}

		w.SetValue(3.5)
		require.InDelta(t, 3.5, got, 0)
	})

	t.Run("SetValueComparesTheClampedValue", func(t *testing.T) {
		n := newValueFixture()
		s := coretest.New(n, 240, 100)

		defer s.Close()

		set := func(value float64) {
			n.next = value

			s.Click(10, 10, 0)
		}

		n.SetMin(0)
		n.SetMax(10)
		n.SetValueSilent(10)

		changes := 0

		n.OnChange = func() { changes++ }

		set(10.4)

		undo, _ := s.Ctx.History.Depth()
		require.Zero(t, undo)
		require.Zero(t, changes)
		require.InDelta(t, 10.0, n.Value, 0)

		set(7)

		undo, _ = s.Ctx.History.Depth()
		require.Equal(t, 1, undo)
		require.Equal(t, 1, changes)
		require.True(t, s.Ctx.History.Undo())

		changes = 0

		set(10.4)

		_, redo := s.Ctx.History.Depth()
		require.Equal(t, 1, redo)

		n.SetInteger(true)
		n.SetValueSilent(3)
		set(3.4)
		require.InDelta(t, 3.0, n.Value, 0)
		require.Zero(t, changes)
	})
}

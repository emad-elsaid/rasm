// SPDX-License-Identifier: GPL-3.0-or-later

package widgets_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	field "github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type propFixture struct {
	rasm.ChangeHook
	rasm.AnimationProgress
	widgets.Background
	widgets.Disclosure
	widgets.HoverIndex
	Edit   *text.Editor
	change func()
	rasm.Base
	label.ControlLabel
	label.LeadingIcon
	number.NumericRange
	field.FieldStyle
	field.Input
	widgets.ChoiceItems
	widgets.IconItems
	widgets.VerticalScroll
	widgets.HorizontalScroll
	widgets.FactorValue
	widgets.ColorField
	tabs.Selection
}

func (w *propFixture) ActiveEdit() *text.Editor {
	return w.Edit
}

func (w *propFixture) ClearEdit() {
	w.Edit = nil
}

func newPropFixture() *propFixture {
	w := &propFixture{}
	rasm.InitBase(
		w,
		&w.Background,
		&w.Disclosure,
		&w.HoverIndex,
		&w.ControlLabel,
		&w.LeadingIcon,
		&w.NumericRange,
		&w.FieldStyle,
		&w.Input,
		&w.ChoiceItems,
		&w.IconItems,
		&w.VerticalScroll,
		&w.HorizontalScroll,
		&w.FactorValue,
		&w.ColorField,
		&w.Selection,
	)

	return w
}

func (w *propFixture) Press(*input.Event) int {
	w.change()

	return 1
}

func (w *propFixture) input(change func()) {
	ctx := w.Ctx()

	w.change = change

	w.Meta.Flags |= rasm.ClsInteractive

	ctx.Configure(240, 100)
	ctx.Press(10, 10, 0)
	ctx.Release(10, 10, 0)
}

func TestScalar_SetValueInitial(t *testing.T) {
	t.Run("ConstructorDefaults", func(t *testing.T) {
		w := newPropFixture()
		require.InDelta(t, 0.1, w.Step, 0)
		require.Zero(t, w.Vmin)
		require.InDelta(t, 1.0, w.Vmax, 0)
		require.Equal(t, 3, w.Precision)
		require.Equal(t, -1, w.Hot)
	})

	t.Run("CustomWidgetProperties", func(t *testing.T) {
		w := newPropFixture()
		w.SetMin(-2)
		w.SetMax(4)
		w.SetValue(8)
		require.InDelta(t, 4.0, w.Value, 0)
		require.InDelta(t, 4.0, w.Vmax, 0)
		w.SetItems([]string{"A", "B"})
		require.InDelta(t, 1.0, w.Value, 0)
		require.Equal(t, []string{"A", "B"}, w.Items)

		w.SetCurrent(1)
		require.Equal(t, 1, w.Current)
		w.SetValueSilent(0)
		require.Equal(t, 1, w.Current)
		w.SetPrecision(99)
		require.Equal(t, 99, w.Precision)

		w.Edit = text.NewEditor("secret", false)
		w.SetMask("•")
		require.Equal(t, '•', w.Mask)
		require.Equal(t, w.Mask, w.Edit.Mask)
		w.SetScrollX(12)
		require.Equal(t, 12, w.ScrollX)
		w.SetFactor(0.25)
		require.InDelta(t, 0.25, w.Factor, 0)
	})

	t.Run("InitialValueKeepsFirstDefault", func(t *testing.T) {
		w := newPropFixture()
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
		w := newPropFixture()
		w.SetInteger(true)
		w.SetValueInitial(1.6)
		require.InDelta(t, 2.0, w.Value, 0)
		w.SetValueInitial(1.4)
		require.InDelta(t, 1.0, w.Value, 0)
	})
}

func TestScalar_SetValue(t *testing.T) {
	t.Run("NoChangeSetValueIsSilent", func(t *testing.T) {
		w := newPropFixture()

		w.OnChange = func() { t.Error("unexpected change notification") }
		w.SetValueInitial(1)
		w.SetValue(1)
		w.SetValueSilent(2)
		require.InDelta(t, 2.0, w.Value, 0)
	})

	t.Run("ChangedPayloadCarriesValue", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := rasm.NewContext(root)

		var got float64

		ctx.Tap = func(e rasm.Event) {
			if ev, ok := e.(rasm.ChangeEvent); ok {
				got = ev.A
			}
		}

		w := newPropFixture()
		root.Add(w)
		w.SetValue(3.5)
		require.InDelta(t, 3.5, got, 0)
	})

	t.Run("SetValueComparesTheClampedValue", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := rasm.NewContext(root)
		n := newPropFixture()
		root.Add(n)
		n.SetMin(0)
		n.SetMax(10)
		n.SetValueSilent(10)

		changes := 0

		n.OnChange = func() { changes++ }

		n.input(func() { n.SetValue(10.4) })

		undo, _ := ctx.History.Depth()
		require.Zero(t, undo)
		require.Zero(t, changes)
		require.InDelta(t, 10.0, n.Value, 0)

		n.input(func() { n.SetValue(7) })

		undo, _ = ctx.History.Depth()
		require.Equal(t, 1, undo)
		require.Equal(t, 1, changes)
		require.True(t, ctx.History.Undo())

		// a clamped no-op does not prune the redo tail either
		n.input(func() { n.SetValue(10.4) })

		_, redo := ctx.History.Depth()
		require.Equal(t, 1, redo)

		// the integer round-down is compared after
		n.SetInteger(true)
		n.SetValueSilent(3)
		n.input(func() { n.SetValue(3.4) })
		require.InDelta(t, 3.0, n.Value, 0)
	})
}

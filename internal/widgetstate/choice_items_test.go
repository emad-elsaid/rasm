// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/widgetstate"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/stretchr/testify/require"
)

func TestChoiceItems_SetItems(t *testing.T) {
	t.Run("SilentlyClampsNumericRange", func(t *testing.T) {
		w := &struct {
			rasm.Base
			widgetstate.ChoiceItems
			widgetstate.NumericRange
		}{}
		rasm.InitBase(w, &w.ChoiceItems, &w.NumericRange)
		w.SetValue(4)
		require.InDelta(t, 4, w.Value, 0)

		w.OnChange = func() { t.Error("SetItems notified a value change") }
		w.SetItems([]string{"A", "B"})
		require.InDelta(t, 1, w.Value, 0)
	})

	t.Run("SetItemsStalesAncestors", func(t *testing.T) {
		n := list.New(nil, 0, list.Opt{})
		root := column.New(column.Opt{}, n)
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(240, 100)
		require.False(t, ctx.LayoutDirty)
		n.SetItems([]string{"x"})
		require.True(t, ctx.LayoutDirty)
	})

	t.Run("ChoiceListsCopyInputs", func(t *testing.T) {
		w := list.New(nil, 0, list.Opt{})
		items := []string{"Open", "Save"}
		w.SetItems(items)

		items[0] = ""

		require.Equal(t, []string{"Open", "Save"}, w.Items)

		w.SetValueSilent(1)
		w.SetItems(nil)
		require.Empty(t, w.Items)
		require.Zero(t, w.Value)
	})
}

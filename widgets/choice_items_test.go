// SPDX-License-Identifier: GPL-3.0-or-later

package widgets_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestChoiceItems_SetItems(t *testing.T) {
	t.Run("SetItemsStalesAncestors", func(t *testing.T) {
		n := newPropFixture()
		root := column.New(column.Opt{}, n)
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(240, 100)
		require.False(t, ctx.LayoutDirty)
		n.SetItems([]string{"x"})
		require.True(t, ctx.LayoutDirty)
	})

	t.Run("ChoiceListsCopyInputs", func(t *testing.T) {
		w := newPropFixture()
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

// SPDX-License-Identifier: GPL-3.0-or-later

package search

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestSearch_Init(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("SearchInitAndLiveEdit", func(t *testing.T) {
		s := rasm.Init(&Search{Placeholder: "Search"})
		require.Equal(t, rasm.ClsInteractive|rasm.ClsValue|rasm.ClsDrags|rasm.ClsBoundedTree, s.Meta.Flags)
		require.Equal(t, "Search", s.Placeholder)
		require.True(t, s.Live)
		require.Equal(t, "SEARCH", s.Icon.Name())

		ctx, _, s := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&Search{}))
		// Pressing the magnifier still starts editing.
		require.Equal(t, 1, ctx.Press(s.Box().X+2, s.Box().Y+s.Box().H/2, 0))
		require.Same(t, s.BaseWidget(), ctx.Focus)
		require.NotNil(t, s.Edit)
		require.Equal(t, 1, ctx.Key("q", "q", 0))
		require.Equal(t, "q", s.TextValue(), "the search field is live")
	})

	t.Run("SearchDrawsMagnifier", func(t *testing.T) {
		ctx, root, s := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&Search{}))

		ctx.LayoutDirty = true
		ctx.Layout()

		coretest.Draw(rd, root)

		icon := coretest.CountAbove(rd.R, s.Box().X, s.Box().Y, s.Box().X+rd.IconSize()+4, s.Box().Y+s.Box().H, 90)
		require.Positive(t, icon, "the magnifier paints over the field")

		_, root2, tf := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&textfield.TextField{}))
		coretest.Draw(rd, root2)

		plain := coretest.CountAbove(
			rd.R,
			tf.Box().X,
			tf.Box().Y,
			tf.Box().X+rd.IconSize()+4,
			tf.Box().Y+tf.Box().H,
			90,
		)
		require.Zero(t, plain)
	})
}

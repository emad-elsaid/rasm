// SPDX-License-Identifier: GPL-3.0-or-later

package search

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/fieldtest"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("SearchInitAndLiveEdit", func(t *testing.T) {
		s := New("", Opt{Placeholder: "Search"})
		require.Equal(t, kit.ClsInteractive|kit.ClsValue|kit.ClsDrags, s.Meta.Flags)
		require.Equal(t, "Search", s.Placeholder)
		require.True(t, s.Live)
		require.Equal(t, "SEARCH", kit.IconName(s.Icon))

		ctx, _, s := fieldtest.Layout(t, New("", Opt{}))
		// a press on the magnifier still edits: the C has no clear button
		require.Equal(t, 1, ctx.Press(s.X+2, s.Y+s.H/2, 0))
		require.Same(t, s.BaseWidget(), ctx.Focus)
		require.NotNil(t, s.Edit)
		require.Equal(t, 1, ctx.Key("q", "q", 0))
		require.Equal(t, "q", s.TextValue(), "the search field is live")
	})

	t.Run("SearchDrawsMagnifier", func(t *testing.T) {
		ctx, root, s := fieldtest.Layout(t, New("", Opt{}))
		ctx.LayoutDirty = true
		ctx.Layout()

		fieldtest.Draw(root)
		icon := fieldtest.CountAbove(fieldtest.Renderer.R, s.X, s.Y, s.X+fieldtest.Renderer.IconSize()+4, s.Y+s.H, 90)
		require.Greater(t, icon, 0, "the magnifier paints over the field")

		_, root2, tf := fieldtest.Layout(t, text.New("", "", text.Opt{}))
		fieldtest.Draw(root2)
		plain := fieldtest.CountAbove(
			fieldtest.Renderer.R,
			tf.X,
			tf.Y,
			tf.X+fieldtest.Renderer.IconSize()+4,
			tf.Y+tf.H,
			90,
		)
		require.Zero(t, plain)
	})
}

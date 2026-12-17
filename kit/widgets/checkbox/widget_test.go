// SPDX-License-Identifier: GPL-3.0-or-later

package checkbox

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("CheckboxToggleAndValueText", func(t *testing.T) {
		kit.SetAnimations(false)
		defer kit.SetAnimations(true)
		cb := New("Option", false, Opt{})
		ctx := kit.NewContext(cb)
		defer ctx.Free()

		require.Equal(t, 1, cb.Press(&kit.InputEvent{}))
		require.InDelta(t, 1.0, cb.Value, 0)
		require.True(t, ctx.DtActive != 0)
		require.Equal(t, kit.DragGroupToggle, ctx.DtGroup)

		s, ok := cb.ToText()
		require.True(t, ok)
		require.Equal(t, "True", s)
		require.True(t, cb.FromText("no"))
		require.InDelta(t, 0.0, cb.Value, 0)

		// checked and unchecked boxes draw different colors
		cb.SetValue(1)
		r := gpu.NewRaster(240, 24)
		whites := func() int {
			ctx.Render(r, 240, 24, true)
			n := 0

			for y := cb.Y; y < cb.Y+cb.H; y++ {
				for x := cb.X; x < cb.X+cb.H; x++ {
					if r.Pixels()[y*r.Width()+x]&0xFF > 200 {
						n++
					}
				}
			}

			return n
		}
		checked := whites() // the white checkmark
		cb.SetValue(0)
		unchecked := whites()
		require.Greater(t, checked, unchecked)
	})

	t.Run("HTMLCheckboxTogglesOnlyOnReleaseInside", func(t *testing.T) {
		cb := New("Option", false, Opt{})
		cb.SetHTML(true)
		ctx := kit.NewContext(cb)
		defer ctx.Free()
		cb.Press(&kit.InputEvent{})
		require.Zero(t, ctx.DtActive)
		cb.Release(&kit.InputEvent{})
		require.Zero(t, cb.Value)
		cb.Press(&kit.InputEvent{})
		require.Zero(t, cb.Value)
		cb.Release(&kit.InputEvent{Inside: true})
		require.Equal(t, 1.0, cb.Value)
	})
}

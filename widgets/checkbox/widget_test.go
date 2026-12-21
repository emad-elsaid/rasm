// SPDX-License-Identifier: GPL-3.0-or-later

package checkbox

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("CheckboxToggleAndValueText", func(t *testing.T) {
		rasm.SetAnimations(false)
		defer rasm.SetAnimations(true)

		cb := New("Option", false, Opt{})
		ctx := rasm.NewContext(cb)

		defer ctx.Free()

		require.Equal(t, 1, cb.Press(&rasm.InputEvent{}))
		require.InDelta(t, 1.0, cb.Value, 0)
		require.True(t, ctx.DtActive != 0)
		require.Equal(t, rasm.DragGroupToggle, ctx.DtGroup)

		s, ok := cb.ToText()
		require.True(t, ok)
		require.Equal(t, "True", s)
		require.True(t, cb.FromText("no"))
		require.InDelta(t, 0.0, cb.Value, 0)

		// checked and unchecked boxes draw different colors
		cb.SetValue(1)

		r := gpu.NewRaster(240, 24)
		whites := func() int {
			_, drawErr := ctx.Render(r, 240, 24, true)
			require.NoError(t, drawErr)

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

		ctx := rasm.NewContext(cb)

		defer ctx.Free()

		cb.Press(&rasm.InputEvent{})
		require.Zero(t, ctx.DtActive)
		cb.Release(&rasm.InputEvent{})
		require.Zero(t, cb.Value)
		cb.Press(&rasm.InputEvent{})
		require.Zero(t, cb.Value)
		cb.Release(&rasm.InputEvent{Inside: true})
		require.Equal(t, 1.0, cb.Value)
	})
}

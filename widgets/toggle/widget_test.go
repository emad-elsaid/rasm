// SPDX-License-Identifier: GPL-3.0-or-later

package toggle

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/stretchr/testify/require"
)

func TestToggle_Draw(t *testing.T) {
	tg := New("Bold", true, Opt{})
	ctx := rasm.NewContext(tg)
	var now time.Duration
	ctx.SetAnimationClock(func() time.Duration { return now })
	defer ctx.Free()
	r := gpu.NewRaster(240, 24)
	draw := func() uint32 {
		_, drawErr := ctx.Render(r, 240, 24, true)
		require.NoError(t, drawErr)

		return r.Pixels()[(tg.Y+tg.H/2)*r.Width()+tg.X+tg.W-4]
	}
	sel := draw()
	tg.SetValue(0)
	draw()
	now += 120 * time.Millisecond
	unsel := draw()
	// Selected toggles use the selected fill color, blue in the dark theme.
	require.NotEqual(t, sel, unsel)
}

func TestToggle_SetIconOn(t *testing.T) {
	n := New("", false, Opt{})
	n.SetIcon(icons.Add)
	n.SetIconOn(icons.Remove)
	require.Equal(t, icons.Remove, n.IconOn)
	n.SetIconOn(nil)
	require.Nil(t, n.IconOn)
	require.Equal(t, icons.Add, n.Icon)
}

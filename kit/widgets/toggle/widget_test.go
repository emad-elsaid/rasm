// SPDX-License-Identifier: GPL-3.0-or-later

package toggle

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestToggleDrawsSelection(t *testing.T) {
	tg := New("Bold", true, Opt{})
	ctx := kit.NewContext(tg)
	defer ctx.Free()
	r := gpu.NewRaster(240, 24)
	draw := func() uint32 {
		ctx.Render(r, 240, 24, true)

		return r.Pixels()[(tg.Y+tg.H/2)*r.Width()+tg.X+tg.W-4]
	}
	sel := draw()
	tg.SetValue(0)
	unsel := draw()
	// selected toggles use inner_sel (blue-ish in the dark theme)
	require.NotEqual(t, sel, unsel)
}

func TestSetIconOnAssigns(t *testing.T) {
	n := New("", false, Opt{})
	n.SetIcon(3)
	n.SetIconOn(7)
	require.Equal(t, 7, n.IconOn)
	n.SetIconOn(0)
	require.Equal(t, 0, n.IconOn)
	require.Equal(t, 3, n.Icon)
}

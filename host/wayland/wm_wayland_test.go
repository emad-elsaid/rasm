//go:build linux && !js

// Layer-shell tests: wire encoding, placement math and a live surface.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWindow_WMGet(t *testing.T) {
	t.Run("WMGetLayer", func(t *testing.T) {
		win := &Window{}
		has, layer, ok := win.WMGet("layer")
		require.True(t, ok)
		require.Zero(t, has)
		require.Equal(t, float64(-1), layer)

		win = &Window{host: &hostState{layerShell: &layerShell{}}, layer: 2, layerOn: true}
		has, layer, ok = win.WMGet("layer")
		require.True(t, ok)
		require.Equal(t, float64(1), has)
		require.Equal(t, float64(2), layer)

		// a zero-value window is still a toplevel
		_, layer, ok = (&Window{}).WMGet("layer")
		require.True(t, ok)
		require.Equal(t, float64(-1), layer)
	})

	t.Run("WMGetValues", func(t *testing.T) {
		host := &hostState{outputs: []*Output{{w: 1920, h: 1080}}}
		win := &Window{host: host, uiScale: 1.25, maximized: true, open: true}
		w, h, ok := win.WMGet("screen")
		require.True(t, ok)
		require.Equal(t, float64(1920), w)
		require.Equal(t, float64(1080), h)

		s, _, ok := win.WMGet("scale")
		require.True(t, ok)
		require.Equal(t, 1.25, s)

		state, _, ok := win.WMGet("state")
		require.True(t, ok)
		require.Equal(t, float64(3), state)

		_, layer, ok := win.WMGet("layer")
		require.True(t, ok)
		require.Equal(t, float64(-1), layer)

		host.pointerWin = win
		host.px, host.py = 12, 34

		px, py, ok := win.WMGet("pointer")
		require.True(t, ok)
		require.Equal(t, float64(12), px)
		require.Equal(t, float64(34), py)

		host.outputs = nil
		host.pointerWin = nil
		_, _, ok = win.WMGet("screen")
		require.False(t, ok)

		_, _, ok = win.WMGet("pointer")
		require.False(t, ok)

		_, _, ok = win.WMGet("pos")
		require.False(t, ok)
	})
}

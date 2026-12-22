//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Layer-shell tests: wire encoding, placement math and a live surface.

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
		require.InDelta(t, -1, layer, 0)

		win = &Window{host: &hostState{layerShell: &layerShell{}}, layer: 2, layerOn: true}
		has, layer, ok = win.WMGet("layer")
		require.True(t, ok)
		require.InDelta(t, 1, has, 0)
		require.InDelta(t, 2, layer, 0)

		// a zero-value window is still a toplevel
		_, layer, ok = (&Window{}).WMGet("layer")
		require.True(t, ok)
		require.InDelta(t, -1, layer, 0)
	})

	t.Run("WMGetValues", func(t *testing.T) {
		host := &hostState{outputs: []*Output{{w: 1920, h: 1080}}}
		win := &Window{host: host, uiScale: 1.25, maximized: true, open: true}
		w, h, ok := win.WMGet("screen")
		require.True(t, ok)
		require.InDelta(t, 1920, w, 0)
		require.InDelta(t, 1080, h, 0)

		s, _, ok := win.WMGet("scale")
		require.True(t, ok)
		require.InDelta(t, 1.25, s, 0)

		state, _, ok := win.WMGet("state")
		require.True(t, ok)
		require.InDelta(t, 3, state, 0)

		_, layer, ok := win.WMGet("layer")
		require.True(t, ok)
		require.InDelta(t, -1, layer, 0)

		host.pointerWin = win
		host.px, host.py = 12, 34

		px, py, ok := win.WMGet("pointer")
		require.True(t, ok)
		require.InDelta(t, 12, px, 0)
		require.InDelta(t, 34, py, 0)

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

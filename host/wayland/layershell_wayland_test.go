//go:build linux && !js

// Layer-shell tests: wire encoding, placement math and a live surface.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"encoding/binary"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestEncodeLayerSurface(t *testing.T) {
	cases := []string{"rasm", "", "my-surface-namespace"}
	for _, ns := range cases {
		buf := encodeLayerSurface(11, 22, 33, layerTop, ns)
		require.Equal(t, uint32(11), binary.LittleEndian.Uint32(buf[0:]))

		size := binary.LittleEndian.Uint32(buf[4:]) >> 16
		require.Equal(t, uint32(len(buf)), size, "message size")
		require.Equal(t, uint32(0), binary.LittleEndian.Uint32(buf[4:])&0xffff, "get_layer_surface opcode")

		require.Equal(t, uint32(33), binary.LittleEndian.Uint32(buf[8:]), "new id")
		require.Equal(t, uint32(22), binary.LittleEndian.Uint32(buf[12:]), "surface")
		require.Equal(t, uint32(0), binary.LittleEndian.Uint32(buf[16:]), "NULL output")
		require.Equal(t, layerTop, binary.LittleEndian.Uint32(buf[20:]))
		require.Equal(t, uint32(len(ns)+1), binary.LittleEndian.Uint32(buf[24:]))
		require.Equal(t, ns, string(buf[28:28+len(ns)]))
		require.Equal(t, uint32(0), uint32(len(buf))%4, "messages are 32-bit aligned")
	}
}

func TestLayerSize(t *testing.T) {
	cases := []struct {
		name   string
		anchor int
		wantW  uint32
		wantH  uint32
	}{
		{"none", 0, 120, 40},
		{"top", layerAnchorTop, 120, 40},
		{"fill x", layerAnchorLeft | layerAnchorRight, 0, 40},
		{"fill y", layerAnchorTop | layerAnchorBottom, 120, 0},
		{"fill both", layerAnchorTop | layerAnchorBottom | layerAnchorLeft | layerAnchorRight, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, h := layerSize(c.anchor, 120, 40)
			require.Equal(t, c.wantW, w)
			require.Equal(t, c.wantH, h)
		})
	}
}

func TestHostState_LayerConfigure(t *testing.T) {
	win := &Window{host: &hostState{syncMode: true}, open: true, bscale: 1, rscale: 1, lw: 1, lh: 1, w: 1, h: 1}
	ls := &layerSurface{h: win.host, win: win}

	win.layerSurf = ls
	win.host.layerConfigure(ls, 7, 100, 50)
	require.True(t, win.configured)
	require.True(t, win.renderPending)
	require.Equal(t, 100, win.lw)
	require.Equal(t, 50, win.lh)

	t.Run("QueuedAfterRoleChange", func(t *testing.T) {
		win.roleDestroy()

		win.renderPending = false
		win.layerSurf = &layerSurface{h: win.host, win: win}
		win.host.layerConfigure(ls, 8, 200, 80)
		require.False(t, win.configured)
		require.False(t, win.renderPending)
		require.Equal(t, 100, win.lw)
		require.Equal(t, 50, win.lh)
	})
}

func TestLayerShell_GetLayerSurface(t *testing.T) {
	t.Run("LayerAnchorsMatchKit", func(t *testing.T) {
		require.Equal(t, rasm.AnchorN, layerAnchorTop)
		require.Equal(t, rasm.AnchorS, layerAnchorBottom)
		require.Equal(t, rasm.AnchorW, layerAnchorLeft)
		require.Equal(t, rasm.AnchorE, layerAnchorRight)
	})

	// TestWaylandLayerShellLive maps a top panel through the layer shell.
	if !coretest.Live {
		return
	}

	t.Run("WaylandLayerShellLive", func(t *testing.T) {
		liveHost(t)

		t.Setenv("RASM_UI_SCALE", "1")

		ctx := rasm.NewContext(column.New(column.Opt{}))
		win, err := NewWindow("layer test", ctx, 120, 40)
		require.NoError(t, err)

		defer win.Free()

		if win.host.layerShell == nil {
			t.Fatal("compositor has no zwlr_layer_shell_v1")
		}

		has, layer, ok := win.WMGet("layer")
		require.True(t, ok)
		require.Equal(t, float64(1), has)
		require.Equal(t, float64(-1), layer)

		win.WM("anchor", float64(rasm.AnchorN|rasm.AnchorW|rasm.AnchorE), 0)
		win.WM("layer", float64(layerTop), 0)
		win.Show()
		require.NoError(t, win.RenderNow())
		require.Equal(t, 1, win.Frames())

		_, layer, _ = win.WMGet("layer")
		require.Equal(t, float64(2), layer)

		w, _ := win.GetSize()
		require.Greater(t, w, 120, "a top panel spans the output")
		win.Close()
	})
}

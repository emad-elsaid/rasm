//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland input mapping through the protocol handlers.

package wayland

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestPointerProxy_Dispatch(t *testing.T) {
	v := rasm.Init(&virtuallist.VirtualList{
		Count: 50,
		Build: func(int) rasm.Widget {
			return rasm.Init(&text.Text{Text: "row"})
		},
		Height: 100,
	})
	s := coretest.New(v, 200, 100)

	defer s.Close()

	s.Frame()

	h := &hostState{syncMode: true, pointerWin: &Window{ctx: s.Ctx, rscale: 2}, px: 10, py: 10}
	p := &pointerProxy{h: h, framed: true}
	axis := func(fixed int32) {
		p.Dispatch(4, -1, encode(1, 4, uint32(0), uint32(client.PointerAxisVerticalScroll), fixed)[8:])
	}
	finger := encode(1, 6, uint32(client.PointerAxisSourceFinger))[8:]

	axis(1 * 256)
	p.Dispatch(6, -1, finger)
	axis(2 * 256)
	require.Zero(t, v.ScrollPos())

	p.Dispatch(5, -1, nil)
	s.Frame()
	require.Equal(t, 6, v.ScrollPos())
	p.Dispatch(6, -1, finger)
	axis(-2 * 256)
	p.Dispatch(5, -1, nil)
	s.Frame()
	require.Equal(t, 2, v.ScrollPos())

	axis(10 * 256)
	p.Dispatch(5, -1, nil)
	s.Frame()
	require.Equal(t, 2+2*s.Ctx.RD.Unit(), v.ScrollPos())

	p.framed = false

	axis(-10 * 256)
	require.Equal(t, 2, v.ScrollPos())
}

func TestEncodeSetCursor(t *testing.T) {
	// wl_pointer.set_cursor hotspots are int32; wl_fixed would shift the cursor
	// by 256x (arrow 3,1 became 768,256 and the text cursor left the screen).
	buf := encodeSetCursor(7, 9, 11, 3, 1)
	require.Equal(t, uint32(7), client.Uint32(buf[0:]))
	require.Equal(t, uint32(9), client.Uint32(buf[8:]))
	require.Equal(t, uint32(11), client.Uint32(buf[12:]))
	require.Equal(t, uint32(3), client.Uint32(buf[16:]))
	require.Equal(t, uint32(1), client.Uint32(buf[20:]))
}

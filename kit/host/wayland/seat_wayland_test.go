//go:build linux && !js

// Wayland input mapping through the protocol handlers.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"testing"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestEncodeSetCursor(t *testing.T) {
	// wl_pointer.set_cursor hotspots are int32; wl_fixed would shift the cursor
	// by 256x (arrow 3,1 became 768,256 and the text cursor left the screen).
	buf := encodeSetCursor(7, 9, 11, 3, 1)
	require.Equal(t, uint32(7), wl.Uint32(buf[0:]))
	require.Equal(t, uint32(9), wl.Uint32(buf[8:]))
	require.Equal(t, uint32(11), wl.Uint32(buf[12:]))
	require.Equal(t, uint32(3), wl.Uint32(buf[16:]))
	require.Equal(t, uint32(1), wl.Uint32(buf[20:]))
}

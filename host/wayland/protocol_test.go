//go:build linux && !js

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"encoding/binary"
	"testing"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestEncodeString(t *testing.T) {
	for _, s := range []string{"wl_compositor", "wl_shm", "text/plain;charset=utf-8", ""} {
		buf := encodeString(7, 3, s)
		require.Equal(t, uint32(7), binary.LittleEndian.Uint32(buf[0:]))

		size := binary.LittleEndian.Uint32(buf[4:]) >> 16
		require.Equal(t, uint32(len(buf)), size, "message size")
		require.Equal(t, uint32(3), binary.LittleEndian.Uint32(buf[4:])&0xffff, "opcode")
		require.Equal(t, uint32(len(s)+1), binary.LittleEndian.Uint32(buf[8:]), "string length includes the NUL")
		require.Equal(t, uint32(0), uint32(len(buf))%4, "messages are 32-bit aligned")

		if s != "" {
			require.Equal(t, s, string(buf[12:12+len(s)]))
		}
	}
}

func TestEncode(t *testing.T) {
	buf := encode(3, 5, uint32(7), int32(-1), "abc")
	require.Equal(t, 8+4+4+4+4, len(buf))
	require.Equal(t, uint32(len(buf)<<16|5), wl.Uint32(buf[4:]))
	require.Equal(t, uint32(0xffffffff), wl.Uint32(buf[12:]))
	require.Equal(t, uint32(4), wl.Uint32(buf[16:]))
	require.Equal(t, "abc", string(buf[20:23]))
}

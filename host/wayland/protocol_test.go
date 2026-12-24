//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.

package wayland

import (
	"encoding/binary"
	"testing"

	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestEncodeString(t *testing.T) {
	for _, s := range []string{"wl_compositor", "wl_shm", "text/plain;charset=utf-8", ""} {
		buf := encodeString(7, 3, s)
		require.Equal(t, uint32(7), binary.LittleEndian.Uint32(buf[0:]))

		size := binary.LittleEndian.Uint32(buf[4:]) >> 16
		require.Equal(t, len(buf), int(size), "message size")
		require.Equal(t, uint32(3), binary.LittleEndian.Uint32(buf[4:])&0xffff, "opcode")
		require.Equal(t, len(s)+1, int(binary.LittleEndian.Uint32(buf[8:])), "string length includes the NUL")
		require.Zero(t, len(buf)%4, "messages are 32-bit aligned")

		if s != "" {
			require.Equal(t, s, string(buf[12:12+len(s)]))
		}
	}
}

func TestEncode(t *testing.T) {
	buf := encode(3, 5, uint32(7), int32(-1), "abc")
	require.Len(t, buf, 8+4+4+4+4)
	require.Equal(t, len(buf)<<16|5, int(client.Uint32(buf[4:])))
	require.Equal(t, uint32(0xffffffff), client.Uint32(buf[12:]))
	require.Equal(t, uint32(4), client.Uint32(buf[16:]))
	require.Equal(t, "abc", string(buf[20:23]))
}

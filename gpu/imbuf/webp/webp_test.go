// SPDX-License-Identifier: GPL-3.0-or-later

package webp

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWebpFrames(t *testing.T) {
	t.Run("reject truncated oversized chunk", func(t *testing.T) {
		data := []byte("RIFF\x00\x00\x00\x00WEBPANMF\xff\xff\xff\x7f")
		require.Empty(t, webpFrames(data))
	})

	t.Run("WebPAnimFrameCoordinatesAndFlags", func(t *testing.T) {
		// ANMF: x/y are stored in 2-pixel units; the flags keep the raw bits
		payload := make([]byte, 16)
		put24 := func(b []byte, v int) { b[0], b[1], b[2] = byte(v), byte(v>>8), byte(v>>16) }
		put24(payload[0:3], 3)  // x -> 6
		put24(payload[3:6], 4)  // y -> 8
		put24(payload[6:9], 9)  // w - 1 -> 10
		put24(payload[9:12], 9) // h - 1 -> 10
		put24(payload[12:15], 50)

		payload[15] = 0x03 // dispose | no-blend

		d := append([]byte("RIFF\x00\x00\x00\x00WEBP"), appendWebPChunk(nil, "ANMF", payload)...)

		fr := webpFrames(d)
		require.Len(t, fr, 1)
		require.Equal(t, 6, fr[0].x)
		require.Equal(t, 8, fr[0].y)
		require.Equal(t, 10, fr[0].w)
		require.Equal(t, 10, fr[0].h)
		require.Equal(t, 50*time.Millisecond, fr[0].duration)
		require.Equal(t, byte(0x03), fr[0].flags)
	})
}

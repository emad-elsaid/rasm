// SPDX-License-Identifier: GPL-3.0-or-later

// PNM decode tests: P2/P3 ASCII, P5/P6 binary, maxval scaling, comments.

package pnm

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu/imbuf"

	"github.com/stretchr/testify/require"
)

func pnmBuild(header string, body ...byte) []byte {
	return append([]byte(header), body...)
}

func TestDecodePNM(t *testing.T) {
	set := imbuf.NewDecoders(Decoder())

	t.Run("DecodeHugeHeaderShortBody", func(t *testing.T) {
		require.Nil(t, decodePNM([]byte("P3\n16000 16000\n255\n0 0 0")))
	})

	t.Run("PNMBinaryGray", func(t *testing.T) {
		data := pnmBuild("P5\n2 2\n255\n", 0, 128, 255, 77)
		require.Equal(t, imbuf.ImagePNM, set.DetectFormat(data))

		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, imbuf.ImagePNM, info.Format)
		require.Equal(t, 2, info.Width)
		require.Equal(t, 2, info.Height)
		require.Equal(t, 1, info.Frames)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)

		px := ib.Pixels(0)
		require.Equal(t, uint32(0xFF000000), px[0])
		require.Equal(t, uint32(0xFF808080), px[1])
		require.Equal(t, uint32(0xFFFFFFFF), px[2])
		require.Equal(t, uint32(0xFF4D4D4D), px[3])
	})

	t.Run("PNMBinaryColor16Bit", func(t *testing.T) {
		// maxval 65535: big-endian 16-bit samples scaled to 8 bits
		data := pnmBuild("P6\n1 1\n65535\n", 0xFF, 0xFF, 0, 0, 0x80, 0)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFF0080), ib.Pixels(0)[0])

		// maxval 15: (7 * 255 + 7) / 15 = 119
		data = pnmBuild("P5\n1 1\n15\n", 7)
		ib, err = set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFF777777), ib.Pixels(0)[0])
	})

	t.Run("PNMAscii", func(t *testing.T) {
		data := pnmBuild("P3\n2 1\n255\n255 0 0  0 255 0\n")
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[1])

		data = pnmBuild("P2\n3 1\n255\n0 255 128\n")
		ib, err = set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFF000000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFFFFFFFF), ib.Pixels(0)[1])
		require.Equal(t, uint32(0xFF808080), ib.Pixels(0)[2])
	})

	t.Run("PNMScales", func(t *testing.T) {
		body := make([]byte, 16)
		for i := range body {
			body[i] = byte(16 * i)
		}

		data := pnmBuild("P5\n4 4\n255\n", body...)
		ib, err := set.Decode(data, 2, 2)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 2, ib.X)
		require.Equal(t, 2, ib.Y)
		require.NotNil(t, ib.Pixels(0))
	})

	t.Run("PNMCommentsAndRejects", func(t *testing.T) {
		data := pnmBuild("P5\n# a comment\n2 1\n255\n", 1, 2)
		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, 2, info.Width)
		require.Equal(t, 1, info.Height)

		require.NotEqual(t, imbuf.ImagePNM, set.DetectFormat([]byte("P4\n1 1\n")), "P4 is not in imb_is_a_pnm")
		require.NotEqual(t, imbuf.ImagePNM, set.DetectFormat([]byte("P1\n1 1\n")))
		require.Nil(t, decodePNM(pnmBuild("P6\n2 2\n255\n", 1, 2, 3))) // truncated
	})
}

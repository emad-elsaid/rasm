// SPDX-License-Identifier: GPL-3.0-or-later

// Radiance HDR tests: flat and RLE scanlines, the sRGB transfer, header
// rejections.

package hdr

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu/imbuf"

	"github.com/stretchr/testify/require"
)

func hdrBuild(res string, scanlines ...[]byte) []byte {
	d := []byte("#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n" + res + "\n")
	for _, s := range scanlines {
		d = append(d, s...)
	}

	return d
}

func TestDecodeHDR(t *testing.T) {
	set := imbuf.NewDecoders(Decoder())

	t.Run("HDRFlatScanline", func(t *testing.T) {
		// 255/0/0 at exponent 136 is 0.998 linear red; the 0.5 mantissas are
		// 0.5 linear, sRGB 188
		scan := []byte{255, 0, 0, 136, 0, 255, 0, 136}
		data := hdrBuild("-Y 1 +X 2", scan)
		require.Equal(t, imbuf.ImageHDR, set.DetectFormat(data))

		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, imbuf.ImageHDR, info.Format)
		require.Equal(t, 2, info.Width)
		require.Equal(t, 1, info.Height)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFFBCBC), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFFBCFFBC), ib.Pixels(0)[1])
	})

	t.Run("HDRRLE", func(t *testing.T) {
		// w = 8 takes the new RLE: a literal red component, runs elsewhere
		scan := []byte{
			2, 2, 0, 8,
			8, 255, 0, 0, 0, 0, 0, 0, 0, // literal run of 8 reds
			0x88, 0, // green
			0x88, 0, // blue
			0x88, 136, // exponent
		}
		data := hdrBuild("-Y 1 +X 8", scan)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 8, ib.X)

		px := ib.Pixels(0)
		require.Equal(t, uint32(0xFFFFBCBC), px[0])
		require.Equal(t, uint32(0xFFBCBCBC), px[1], "the literal's zero mantissa")
		require.Equal(t, uint32(0xFFBCBCBC), px[7])
	})

	t.Run("HDROrientationAndTruncation", func(t *testing.T) {
		// two flat rows, top first
		row0 := []byte{255, 0, 0, 136}
		row1 := []byte{0, 255, 0, 136}
		data := hdrBuild("-Y 2 +X 1", row0, row1)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 2, ib.Y)
		require.Equal(t, uint32(0xFFFFBCBC), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFFBCFFBC), ib.Pixels(0)[1])

		// one scanline missing: the rest stays transparent
		ib, err = set.Decode(hdrBuild("-Y 2 +X 1", row0), 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFFBCBC), ib.Pixels(0)[0])
		require.Equal(t, uint32(0), ib.Pixels(0)[1])
	})

	t.Run("HDRRejects", func(t *testing.T) {
		// The signature matches, but the header rejects XYZE.
		data := []byte("#?RADIANCE\nFORMAT=32-bit_rle_xyze\n\n-Y 1 +X 1\n")
		require.Equal(t, imbuf.ImageHDR, set.DetectFormat(data))

		_, ok := set.Probe(data)
		require.False(t, ok)
		require.Nil(t, decodeHDR(data))

		// only "-Y h +X w" is understood
		data = []byte("#?RGBE\n\n+Y 1 +X 1\n")
		require.Equal(t, imbuf.ImageHDR, set.DetectFormat(data))

		_, ok = set.Probe(data)
		require.False(t, ok)
	})
}

func TestImbSRGBTable(t *testing.T) {
	lut := imbSRGBTable()
	require.Equal(t, byte(0), lut[0])
	require.Equal(t, byte(255), lut[imbSRGBSteps])
	require.Equal(t, byte(1), lut[1], "linear below the knee: 1/4096*12.92*255 rounds to 1")
	require.Equal(t, byte(188), lut[2048], "0.5 linear is sRGB 188")
	require.Equal(t, uint32(0), imbSRGB(&lut, -1))
	require.Equal(t, uint32(255), imbSRGB(&lut, 2))
}

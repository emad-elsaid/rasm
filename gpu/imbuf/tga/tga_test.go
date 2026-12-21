// TGA decode tests: hand-encoded headers, origins, RLE and colormaps.
// SPDX-License-Identifier: GPL-3.0-or-later
package tga

import (
	"encoding/binary"
	"testing"

	"github.com/emad-elsaid/rasm/gpu/imbuf"

	"github.com/stretchr/testify/require"
)

// tgaBuild is a minimal TGA: type, depth and descriptor, then the body.
func tgaBuild(w, h, typ, depth, desc int, cmapLen, cmapBits int, body []byte) []byte {
	d := make([]byte, 18)

	d[1] = byte(bmap(cmapLen > 0))
	d[2] = byte(typ)
	binary.LittleEndian.PutUint16(d[5:7], uint16(cmapLen))

	d[7] = byte(cmapBits)

	binary.LittleEndian.PutUint16(d[12:14], uint16(w))
	binary.LittleEndian.PutUint16(d[14:16], uint16(h))

	d[16] = byte(depth)
	d[17] = byte(desc)

	return append(d, body...)
}

func bmap(b bool) int {
	if b {
		return 1
	}

	return 0
}

func TestDecodeTGA(t *testing.T) {
	set := imbuf.NewDecoders(Decoder())

	t.Run("TGAProbeAndDecode24", func(t *testing.T) {
		// bottom-left origin (descriptor bit 5 clear): the first file row is
		// the bottom one
		body := []byte{
			0, 0, 255, // red
			0, 255, 0, // green
			255, 0, 0, // blue
			255, 255, 255, // white
		}
		data := tgaBuild(2, 2, 2, 24, 0, 0, 0, body)
		require.Equal(t, imbuf.ImageTGA, set.DetectFormat(data))

		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, imbuf.ImageTGA, info.Format)
		require.Equal(t, 2, info.Width)
		require.Equal(t, 2, info.Height)
		require.Equal(t, 1, info.Frames)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFF0000FF), ib.Pixels(0)[0], "top-left is the blue of the last file row")
		require.Equal(t, uint32(0xFFFFFFFF), ib.Pixels(0)[1])
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[2], "bottom-left is red")
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[3])
	})

	t.Run("TGADecode32AlphaAndTopOrigin", func(t *testing.T) {
		// top origin + 8 attribute bits: BGRA, straight alpha premultiplied
		body := []byte{
			255, 0, 0, 128, // blue at 50%
			255, 0, 0, 0, // fully transparent
		}
		data := tgaBuild(2, 1, 2, 32, 0x28, 0, 0, body)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0x80000080), ib.Pixels(0)[0])
		require.Equal(t, uint32(0), ib.Pixels(0)[1])

		// The fourth byte supplies alpha even with zero attribute bits.
		opaque := tgaBuild(1, 1, 2, 32, 0x20, 0, 0, []byte{255, 0, 0, 0})

		ib, err = set.Decode(opaque, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0), ib.Pixels(0)[0])

		opaque = tgaBuild(1, 1, 2, 32, 0x20, 0, 0, []byte{255, 0, 0, 255})
		ib, err = set.Decode(opaque, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFF0000FF), ib.Pixels(0)[0])
	})

	t.Run("TGARLE", func(t *testing.T) {
		body := []byte{
			0x01, 0, 0, 255, 0, 255, 0, // raw packet: red, green
			0x81, 255, 0, 0, // run of 2: blue
		}
		data := tgaBuild(2, 2, 10, 24, 0x20, 0, 0, body)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[1])
		require.Equal(t, uint32(0xFF0000FF), ib.Pixels(0)[2])
		require.Equal(t, uint32(0xFF0000FF), ib.Pixels(0)[3])
	})

	t.Run("TGAColormapped", func(t *testing.T) {
		// palette: red, white; one index past its length is opaque black
		body := []byte{0, 0, 255, 255, 255, 255, 0, 1, 5}
		data := tgaBuild(3, 1, 1, 8, 0x20, 2, 24, body)
		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, 3, info.Width)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFFFFFFFF), ib.Pixels(0)[1])
		require.Equal(t, uint32(0xFF000000), ib.Pixels(0)[2])
	})

	t.Run("TGAGrayscaleAndRightOrigin", func(t *testing.T) {
		// right-to-left and top-to-bottom: the file order mirrors the columns
		data := tgaBuild(2, 1, 3, 8, 0x30, 0, 0, []byte{10, 200})
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFC8C8C8), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFF0A0A0A), ib.Pixels(0)[1])

		// bottom origin of a 1 x 2 image flips the rows
		data = tgaBuild(1, 2, 2, 24, 0, 0, 0, []byte{0, 0, 255, 0, 255, 0})
		ib, err = set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[1])
	})

	t.Run("TGA16bppIsOpaque", func(t *testing.T) {
		// Both 5-5-5 pixels are opaque regardless of the attribute bit.
		body := []byte{0x00, 0xFC, 0x00, 0x7C}
		data := tgaBuild(2, 1, 2, 16, 0x21, 0, 0, body)
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[1])
	})

	t.Run("TGAFitNoneCrops", func(t *testing.T) {
		body := []byte{
			0, 0, 255, 0, 255, 0,
			255, 0, 0, 255, 255, 255,
		}
		data := tgaBuild(2, 2, 2, 24, 0, 0, 0, body)
		// imbuf.FitNone in a 1 x 1 box shows the top-left pixel unscaled
		f := imbuf.ImageFit{Fit: imbuf.FitNone, BoxW: 1, BoxH: 1}
		ib, err := set.DecodeFit(data, f)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 1, ib.X)
		require.Equal(t, 1, ib.Y)
		require.Equal(t, uint32(0xFF0000FF), ib.Pixels(0)[0])
	})

	t.Run("TGAColormappedWithoutPalette", func(t *testing.T) {
		// Indexed images require a color map.
		data := tgaBuild(1, 1, 1, 8, 0x20, 0, 0, []byte{0})
		require.Equal(t, imbuf.ImageTGA, set.DetectFormat(data))
		require.Nil(t, decodeTGA(data))
	})

	t.Run("TGARejects", func(t *testing.T) {
		// An 8-bit truecolor header passes detection but fails decoding.
		data := tgaBuild(2, 2, 2, 8, 0, 0, 0, make([]byte, 4))
		require.Equal(t, imbuf.ImageTGA, set.DetectFormat(data))

		_, ok := set.Probe(data)
		require.False(t, ok)
		require.Nil(t, decodeTGA(data))

		// truncated pixels
		data = tgaBuild(2, 2, 2, 24, 0, 0, 0, []byte{1, 2, 3})
		require.Nil(t, decodeTGA(data))

		// RLE overruns the image
		data = tgaBuild(1, 1, 10, 24, 0, 0, 0, []byte{0x02, 1, 2, 3, 4, 5, 6})
		require.Nil(t, decodeTGA(data))
	})
}

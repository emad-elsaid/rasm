// QOI decode tests: RGB/RGBA chunks, index, diff, luma, run and the end
// marker.
// SPDX-License-Identifier: GPL-3.0-or-later
package qoi

import (
	"encoding/binary"
	"testing"

	"github.com/emad-elsaid/rasm/gpu/imbuf"

	"github.com/stretchr/testify/require"
)

func qoiBuild(w, h, channels int, chunks []byte) []byte {
	d := []byte("qoif")

	var hdr [8]byte

	binary.BigEndian.PutUint32(hdr[0:], uint32(w))
	binary.BigEndian.PutUint32(hdr[4:], uint32(h))

	d = append(d, hdr[:]...)
	d = append(d, byte(channels), 0)
	d = append(d, chunks...)

	return append(d, qoiEnd...)
}

func TestDecodeQOI(t *testing.T) {
	set := imbuf.NewDecoders(Decoder())

	t.Run("QOIRGBRun", func(t *testing.T) {
		chunks := []byte{
			0xFF, 255, 0, 0, 255, // RGBA red
			0xFE, 0, 255, 0, // RGB green
			0xC1, // run: two more greens
		}
		data := qoiBuild(2, 2, 4, chunks)
		require.Equal(t, imbuf.ImageQOI, set.DetectFormat(data))

		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, imbuf.ImageQOI, info.Format)
		require.Equal(t, 2, info.Width)
		require.Equal(t, 2, info.Height)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[1])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[2])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[3])
	})

	t.Run("QOIDiffLumaIndexAndAlpha", func(t *testing.T) {
		hash := qoiHash([4]byte{12, 21, 29, 128})
		chunks := []byte{
			0xFF, 10, 20, 30, 128, // RGBA
			0x76,       // diff +1, -1, 0
			0xA2, 0x75, // luma +1, +2, -1
			0x00 | byte(hash), // index: the previous pixel again
		}
		data := qoiBuild(2, 2, 4, chunks)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)

		px := ib.Pixels(0)
		require.Equal(t, uint32(0x80050A0F), px[0])
		require.Equal(t, uint32(0x8005090F), px[1], "Wuffs' 16-bit premultiply")
		require.Equal(t, uint32(0x80060A0E), px[2])
		require.Equal(t, uint32(0x80060A0E), px[3], "the index chunk repeats the pixel")
	})

	t.Run("QOIRGBKeepsAlpha", func(t *testing.T) {
		// RGBA alpha 128, then an RGB op: the spec leaves alpha unchanged
		data := qoiBuild(2, 1, 4, []byte{0xFF, 10, 20, 30, 128, 0xFE, 40, 50, 60})
		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)

		px := ib.Pixels(0)
		require.Equal(t, uint32(0x80050A0F), px[0])
		require.Equal(t, uint8(px[1]>>24), uint8(128), "the RGB op keeps the previous alpha")
		require.Equal(t, uint32(0x8014191e), px[1])
	})

	t.Run("QOIThreeChannelsAreOpaque", func(t *testing.T) {
		// an RGBA chunk with alpha 0 in a 3-channel file is still opaque
		data := qoiBuild(1, 1, 3, []byte{0xFF, 0, 255, 0, 0})
		info, ok := set.Probe(data)
		require.True(t, ok)
		require.Equal(t, 1, info.Width)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[0])
	})

	t.Run("QOIRejects", func(t *testing.T) {
		good := qoiBuild(1, 1, 4, []byte{0xFF, 255, 0, 0, 255})
		require.NotNil(t, decodeQOI(good))
		require.Nil(t, decodeQOI(good[:len(good)-1]))

		badChannels := qoiBuild(1, 1, 2, []byte{0xFF, 255, 0, 0, 255})
		require.Equal(t, imbuf.ImageQOI, set.DetectFormat(badChannels))

		_, ok := set.Probe(badChannels)
		require.False(t, ok)

		require.Nil(t, decodeQOI(qoiBuild(2, 1, 4, []byte{0xFF, 1, 2, 3, 255}))) // truncated pixels
	})

	t.Run("QOIRunDoesNotCache", func(t *testing.T) {
		h := qoiHash([4]byte{0, 0, 0, 255})
		chunks := []byte{
			0xC0 | 1, // RUN 1: two opaque-black pixels, not cached
			byte(h),  // INDEX: slot h is still the zeroed index entry
		}
		data := qoiBuild(3, 1, 4, chunks)

		ib, err := set.Decode(data, 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)

		px := ib.Pixels(0)
		require.Equal(t, uint32(0xFF000000), px[0])
		require.Equal(t, uint32(0xFF000000), px[1])
		require.Equal(t, uint32(0), px[2], "Wuffs skips the index update on RUN")
	})

	t.Run("DecodeHugeHeaderShortBody", func(t *testing.T) {
		q := append([]byte("qoif"), 0, 0, 0x40, 0, 0, 0, 0x40, 0, 4, 0)
		require.Nil(t, decodeQOI(append(q, 0, 0, 0, 0)))

		allocs := testing.AllocsPerRun(3, func() { decodeQOI(q) })
		require.Less(t, allocs, 10.0)
	})
}

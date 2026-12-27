// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestIcon_Name(t *testing.T) {
	seen := make(map[string]bool)

	for _, icon := range append(allSVGs(), Collection(), Minus(), New(), Redo(), Search(), Undo()) {
		name := icon.Name()
		require.NotEmpty(t, name)
		require.False(t, seen[name], "duplicate icon %s", name)

		seen[name] = true
	}
}

func TestIcon_Tint(t *testing.T) {
	tint := SceneData().Tint()
	require.NotNil(t, tint)

	for _, channel := range tint[:3] {
		require.InDelta(t, 0xcc/255.0, channel, 1e-6)
	}

	require.Nil(t, Trash().Tint())
}

func TestCache_Bitmap(t *testing.T) {
	var a, b Cache

	white := [4]float32{1, 1, 1, 1}
	p := a.Bitmap(Checkmark(), 16, white, 0)
	require.NotNil(t, p)
	require.Same(t, p, a.Bitmap(Checkmark(), 16, white, 0))
	require.NotSame(t, p, b.Bitmap(Checkmark(), 16, white, 0))
	require.Len(t, a.entries, 1)

	for key := range a.entries {
		require.Equal(t, Checkmark().Name(), key.name)
		require.Equal(t, 16, key.size)
		require.Equal(t, uint32(0xffffff), key.color)
	}

	t.Run("recent tint survives eviction", func(t *testing.T) {
		var cache Cache

		bitmap := func(i int) *gpu.Pixmap {
			return cache.Bitmap(ObjectData(), 12, paletteTint(i), 0)
		}
		first, second := bitmap(0), bitmap(1)

		for i := 2; i < svgCacheMax; i++ {
			bitmap(i)
		}

		require.Same(t, first, bitmap(0))
		bitmap(svgCacheMax)
		require.Len(t, cache.entries, svgCacheMax)
		require.Same(t, first, bitmap(0))
		require.NotSame(t, second, bitmap(1))
	})

	for _, tc := range []struct{ size, keys, maxMisses int }{
		{40, 700, 0},
		{12, svgCacheMax + 1, 2},
		{80, svgCacheBytes/(80*80*4) + 1, 2},
	} {
		t.Run(fmt.Sprintf("%dpx/%d tints", tc.size, tc.keys), func(t *testing.T) {
			var cache Cache

			first := make([]*gpu.Pixmap, tc.keys)
			for i := range first {
				first[i] = cache.Bitmap(ObjectData(), tc.size, paletteTint(i), 0)
			}

			misses := 0

			for i, p := range first {
				if cache.Bitmap(ObjectData(), tc.size, paletteTint(i), 0) != p {
					misses++
				}
			}

			require.LessOrEqual(t, misses, tc.maxMisses)
		})
	}

	t.Run("border and multicolor", func(t *testing.T) {
		var cache Cache

		plain := cache.Bitmap(ObjectData(), 12, white, 0)
		outlined := cache.Bitmap(ObjectData(), 12, white, 128)
		require.Equal(t, plain.W+2, outlined.W)
		require.Equal(t, 4*(len(plain.PX)+len(outlined.PX)), cache.bytes)

		color := cache.Bitmap(RecordOn(), 12, white, 0)
		require.Same(t, color, cache.Bitmap(RecordOn(), 12, paletteTint(0), 0))
	})
}

func TestCache_Put(t *testing.T) {
	var cache Cache

	pixels := make([]uint32, svgCacheBytes/4+1)
	for i := range 4 {
		cache.put(cacheKey{size: i}, &gpu.Pixmap{PX: pixels[:svgCacheBytes/16]})
	}

	require.Equal(t, svgCacheBytes, cache.bytes)
	cache.put(cacheKey{size: 4}, &gpu.Pixmap{PX: pixels})
	require.Len(t, cache.entries, 4)

	cache.put(cacheKey{size: 5}, &gpu.Pixmap{PX: pixels[:svgCacheBytes/8]})
	require.Equal(t, svgCacheBytes, cache.bytes)
	require.Len(t, cache.entries, 3)
	require.Contains(t, cache.entries, cacheKey{size: 2})
}

func TestIcon_SVGBitmapWithBorder(t *testing.T) {
	require.Len(t, allSVGs(), 779)

	for _, tc := range []struct {
		icon       Icon
		size, w, h int
	}{
		{RightArrow(), 16, 7, 11},
		{DownArrowHlt(), 16, 11, 7},
		{RightArrow(), 17, 8, 12},
		{Checkmark(), 16, 12, 9},
		{CheckboxHlt(), 20, 15, 15},
		{SceneData(), 55, 55, 55},
	} {
		t.Run(fmt.Sprintf("%s/%dpx", tc.icon.Name(), tc.size), func(t *testing.T) {
			p := tc.icon.SVGBitmapWithBorder(tc.size, [4]float32{1, 1, 1, 1}, 0)
			require.NotNil(t, p)
			require.Equal(t, tc.w, p.W)
			require.Equal(t, tc.h, p.H)
			require.Len(t, p.PX, tc.w*tc.h)

			if tc.icon == RightArrow() && tc.size == 17 {
				require.NotZero(t, p.PX[11*8+1]>>24, "rounded width reaches the bottom row")
			}
		})
	}

	// Catalog dimensions and ARGB pixels in icon order.
	for _, tc := range []struct {
		size   int
		border uint8
		want   string
	}{
		{16, 0, "c5a1d510745bcf689f07bfd590fdd8cb05aa865c6bf1ce5eeb682707dcad9260"},
		{37, 168, "0aca6f58092d87e947cc1f596db04a875c61b167f5e86067193592c160852110"},
	} {
		t.Run(fmt.Sprintf("%dpx", tc.size), func(t *testing.T) {
			h := sha256.New()

			for _, icon := range allSVGs() {
				p := icon.SVGBitmapWithBorder(tc.size, [4]float32{0.6, 0.371, 0.9, 1}, tc.border)
				require.NotNil(t, p, icon.Name())

				for _, size := range [...]int{p.W, p.H} {
					if size <= 0 || size > math.MaxInt32 {
						t.Errorf("%s: invalid dimensions %dx%d", icon.Name(), p.W, p.H)

						return
					}

					require.NoError(t, binary.Write(h, binary.LittleEndian, uint32(size)))
				}

				require.NoError(t, binary.Write(h, binary.LittleEndian, p.PX))
			}

			require.Equal(t, tc.want, hex.EncodeToString(h.Sum(nil)))
		})
	}
}

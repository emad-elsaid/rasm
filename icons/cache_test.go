// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"testing"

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
}

func TestIcon_SVGBitmapWithBorder(t *testing.T) {
	require.Len(t, allSVGs(), 779)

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

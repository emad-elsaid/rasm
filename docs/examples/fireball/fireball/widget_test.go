// SPDX-License-Identifier: GPL-3.0-or-later

package fireball

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFireball_Shade(t *testing.T) {
	t.Run("ShadeFireball", func(t *testing.T) {
		const width, height = 16, 16

		dst := make([]byte, width*height*4)

		shadeFireball(dst, width, height, 500*time.Millisecond)

		changed := false

		for i := 0; i < len(dst); i += 4 {
			if dst[i] != 0 || dst[i+1] != 0 || dst[i+2] != 0 {
				changed = true
			}

			if dst[i+3] != 255 {
				t.Fatalf("pixel %d alpha = %d, want 255", i/4, dst[i+3])
			}
		}

		require.True(t, changed, "shading left every pixel black")
	})

	t.Run("ShadeFireballShapeAndMotion", func(t *testing.T) {
		const width, height = 160, 180

		first := make([]byte, width*height*4)
		second := make([]byte, width*height*4)

		shadeFireball(first, width, height, 400*time.Millisecond)
		shadeFireball(second, width, height, 1700*time.Millisecond)

		different := false
		brightPixels := 0

		for i := 0; i < len(first); i += 4 {
			if first[i] != second[i] || first[i+1] != second[i+1] || first[i+2] != second[i+2] {
				different = true
			}

			if first[i] > 180 && first[i+1] > 130 {
				brightPixels++
			}

			if first[i+3] != 255 {
				t.Fatalf("pixel %d alpha = %d, want 255", i/4, first[i+3])
			}
		}

		require.True(t, different, "fireball did not change between frames")
		require.Positive(t, brightPixels, "fireball has no hot regions")
		require.Equal(t, []byte{0, 0, 0}, first[:3], "background corner")
	})

	t.Run("ShadeFireballIgnoresInvalidBuffers", func(t *testing.T) {
		dst := []byte{1, 2, 3, 4}
		shadeFireball(dst, 2, 2, 0)
		require.Equal(t, []byte{1, 2, 3, 4}, dst)
	})
}

func shadeFireball(dst []byte, w, h int, elapsed time.Duration) {
	f := Fireball{elapsed: elapsed, heightScale: 1, brightness: 1, hue: 30}
	f.shade(dst, w, h)
}

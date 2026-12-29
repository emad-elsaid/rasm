// SPDX-License-Identifier: GPL-3.0-or-later

package fireball

import (
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestFireball_Tick(t *testing.T) {
	for _, tc := range []struct {
		name  string
		pause time.Duration
		draw  bool
	}{
		{"PauseBeforeTick", 8 * time.Millisecond, true},
		{"TickWhilePaused", time.Second, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := rasm.Init(&Fireball{})
			s := coretest.New(f, 32, 24)

			defer s.Close()

			s.Frame()

			f.speed = 0
			f.RequestFrame(0)

			if tc.draw {
				s.Frame()
			}

			s.Advance(tc.pause)

			f.speed = 1
			f.RequestFrame(0)

			s.Frame()
			s.Advance(8 * time.Millisecond)
			require.Zero(t, f.elapsed)
			s.Advance(8 * time.Millisecond)
			require.Equal(t, 16*time.Millisecond, f.elapsed)
		})
	}
}

func TestFireball_Shade(t *testing.T) {
	t.Run("ShadeFireball", func(t *testing.T) {
		const width, height = 16, 16

		dst := make([]byte, width*height*4)

		shadeFireball(dst, width, height, 500*time.Millisecond)

		changed := false

		for pixel := range slices.Chunk(dst, 4) {
			if pixel[0] != 0 || pixel[1] != 0 || pixel[2] != 0 {
				changed = true
			}

			require.Equal(t, byte(255), pixel[3])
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

		for i := range width * height {
			pixel := first[i*4 : i*4+4]
			if !slices.Equal(pixel[:3], second[i*4:i*4+3]) {
				different = true
			}

			if pixel[0] > 180 && pixel[1] > 130 {
				brightPixels++
			}

			require.Equal(t, byte(255), pixel[3], "pixel %d", i)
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

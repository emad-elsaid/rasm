// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/stretchr/testify/require"
)

func TestRaster_StreamSphere(t *testing.T) {
	t.Run("ClipDoesNotMoveHighlights", func(t *testing.T) {
		const side = 128

		draw := func(clipped bool) []uint32 {
			src, dst := NewRaster(side, side), NewRaster(side, side)
			src.AttachSink(NewSoftwareBackend(dst).Sink())
			src.BeginFrame(side, side)

			if clipped {
				src.SetClip(19, 23, 74, 79)
			}

			src.Sphere(64, 64, 60, [3]float32{0.4, -0.6, 0.7}, [4]float32{0.75, 0.75, 0.75, 1})
			require.NoError(t, src.EndFrame())

			return dst.Pixels()
		}
		_, _, worst := diffRect(draw(false), draw(true), side, 19, 23, 93, 102)
		require.Zero(t, worst)
	})

	for _, light := range [][3]float32{{0, 0, 1}, {0.4, -0.6, 0.7}, {-1, 0, 0}} {
		t.Run(fmt.Sprint(light), func(t *testing.T) {
			const side = 160

			dst, src := NewRaster(side, side), NewRaster(side, side)
			ss := NewSoftwareBackend(dst)
			src.AttachSink(ss.Sink())
			src.BeginFrame(side, side)
			src.SetClip(9, 7, 143, 150)

			color := [4]float32{0.75, 0.5, 0.25, 1}
			src.Sphere(79.5, 81, 73, light, color)

			require.NoError(t, src.EndFrame())
			require.Less(t, ss.Stats().Triangles, side*side/2)
			require.Zero(t, px(dst, 8, 81))
			require.Zero(t, px(dst, 152, 81))

			lighting := newSphereLighting(light, color)

			var worst int

			for y := 7; y < 157; y++ {
				for x := 9; x < 152; x++ {
					a := sphereReference(&lighting, float32(x), float32(y))
					b := sphereReference(&lighting, float32(x+1), float32(y+1))

					if a[3] == 0 || b[3] == 0 {
						continue
					}

					want := paintFrom(0, colors.Lerp(a, b, 0.5)).rgb

					got := px(dst, x, y)
					for shift := 0; shift < 24; shift += 8 {
						delta := int(want>>shift&255) - int(got>>shift&255)

						worst = max(worst, delta, -delta)
					}
				}
			}

			require.LessOrEqual(t, worst, 2)
		})
	}
}

func sphereReference(lighting *sphereLighting, x, y float32) [4]float32 {
	nx, ny := (x-79.5)/73, (81-y)/73
	d2 := nx*nx + ny*ny

	if d2 > 1 {
		return [4]float32{}
	}

	return lighting.shade(nx, ny, d2)
}

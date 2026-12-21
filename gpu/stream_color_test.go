// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRaster_StreamGradient(t *testing.T) {
	red, blue := [4]float32{1, 0, 0, 1}, [4]float32{0, 0, 1, 1}

	transparent := [4]float32{0, 0, 1, 0}

	bright := [4]float32{2, 0, 0, 1}
	for _, tc := range []struct {
		name           string
		tl, tr, br, bl [4]float32
		linear         bool
	}{
		{"RampStrip", red, blue, blue, red, true},
		{"Vertical", red, red, blue, blue, true},
		{"Bilinear", red, blue, red, blue, false},
		{"ChangingOpacity", red, transparent, transparent, red, false},
		{"ClampedHighlight", blue, bright, bright, blue, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, dst, src := NewRaster(32, 24), NewRaster(32, 24), NewRaster(32, 24)
			ss := NewSoftwareBackend(dst)
			src.AttachSink(ss.Sink())

			for _, r := range []*Raster{ref, src} {
				r.BeginFrame(32, 24)
				r.SetClip(3, 1, 16, 20)
				r.Gradient(3, 0, 2, 24, tc.tl, tc.tr, tc.br, tc.bl)
				require.NoError(t, r.EndFrame())
			}

			if tc.linear {
				require.EqualValues(t, 2, ss.Stats().Triangles)

				_, _, worst := diffFrames(ref.Pixels(), dst.Pixels())
				require.LessOrEqual(t, worst, 1)
			} else {
				require.Greater(t, int(ss.Stats().Triangles), 2)
			}
		})
	}
}

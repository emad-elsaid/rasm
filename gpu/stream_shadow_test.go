// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRaster_StreamBoxShadow(t *testing.T) {
	const W, H = 120, 100

	shadow := func(r *Raster) {
		r.BeginFrame(W, H)
		r.FillRect(0, 0, W, H, [4]float32{0.16, 0.16, 0.17, 1})
		r.BoxShadow([4]float32{10, 10, 80, 60}, 5, 0,
			[4]float32{0.1, 0.1, 0.4, 0.5}, [4]float32{20, 20, 60, 40}, 5)
		require.NoError(t, r.EndFrame())
	}

	cpu := NewRaster(W, H)
	shadow(cpu)

	src := NewRaster(W, H)
	dst := NewRaster(W, H)
	ss := NewSoftwareBackend(dst)
	src.AttachSink(ss.Sink())
	shadow(src)
	src.DetachSink()

	bad, gross, maxd := diffFrames(cpu.Pixels(), dst.Pixels())
	t.Logf("hard box shadow: %d bad, %d gross, max %d", bad, gross, maxd)

	// the ring interior is a solid alpha; double application would double it
	i := 15*W + 15
	require.Equal(t, cpu.Pixels()[i], dst.Pixels()[i])
	require.LessOrEqual(t, bad, W*H/100)
	require.Zero(t, gross)
}

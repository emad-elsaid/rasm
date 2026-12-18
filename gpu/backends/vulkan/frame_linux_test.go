//go:build linux && !js

// Headless parity against the software raster; skips with the loader
// diagnostic when no Vulkan device is present. The size test pins the
// struct ABI that the purego calls depend on.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestBackend_Resize renders frames of different sizes through one backend:
// the target, readback buffer and command buffer are recreated and reused.
func TestBackend_Resize(t *testing.T) {
	back, err := New()
	if err != nil {
		t.Skipf("no headless Vulkan device: %v", err)
	}
	defer back.Close()

	for _, size := range [][2]int{{16, 16}, {64, 32}, {17, 9}} {
		w, h := size[0], size[1]
		s := back.Sink()

		s.BeginFrame(w, h)
		s.ClearRect(0, 0, w, h, [4]float32{0, 0, 1, 1})
		s.Triangles([][2]float32{{0, 0}, {float32(w), 0}, {0, float32(h)}},
			[][4]float32{{1, 0, 0, 1}, {1, 0, 0, 1}, {1, 0, 0, 1}})
		s.EndFrame()

		fw, fh := back.FrameSize()
		require.Equal(t, w, fw)
		require.Equal(t, h, fh)

		px := make([]uint32, w*h)
		require.NoError(t, back.ReadFrame(px))
		require.Equal(t, uint32(0x0000FF), px[(h-1)*w+w-1]&0xFFFFFF, "blue background at %dx%d", w, h)
		require.Equal(t, uint32(0xFF0000), px[(h/4)*w+w/4]&0xFFFFFF, "red triangle at %dx%d", w, h)
	}
	require.ErrorContains(t, back.resize(back.maxTexDim+1, 1), "unsupported target size")
}

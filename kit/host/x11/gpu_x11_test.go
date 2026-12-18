//go:build linux

// Renderer selection and software fallback without a display.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/stretchr/testify/require"
)

func TestRendererCandidates(t *testing.T) {
	t.Setenv("DISPLAY", "")
	cands := RendererCandidates()
	require.Len(t, cands, 3)

	require.Equal(t, selection.Vulkan, cands[0].Name)
	require.False(t, cands[0].Available)
	require.Equal(t, selection.GL, cands[1].Name)
	require.False(t, cands[1].Available)
	require.Equal(t, selection.Software, cands[2].Name)
	require.True(t, cands[2].Available)
	require.Contains(t, cands[0].Detail, "DISPLAY")
}

func TestWindow_GpuSetup(t *testing.T) {
	t.Run("GPUSkipsTransparentWindows", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(gpuEnv, "")
		r := gpu.NewRaster(8, 8)
		auto := &Window{xid: 1, depth: 32, w: 8, h: 8, raster: r, gpuWanted: true}
		require.NoError(t, auto.gpuSetup(), "auto keeps transparent windows on software")
		require.False(t, r.SinkAttached())

		t.Setenv(gpuEnv, "gl")
		explicit := &Window{xid: 1, depth: 32, w: 8, h: 8, raster: r, gpuWanted: true}
		require.ErrorIs(t, explicit.gpuSetup(), ErrNoGLPresenter)
		require.False(t, r.SinkAttached())
	})

	t.Run("VulkanUnavailableFallsBackToSoftware", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(gpuEnv, "vulkan")
		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		require.ErrorIs(t, w.gpuSetup(), selection.ErrRendererUnavailable)
		require.Nil(t, w.vkBack)
		require.False(t, r.SinkAttached())
	})
}

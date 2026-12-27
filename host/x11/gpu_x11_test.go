//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// Renderer selection and software fallback without a display.

package x11

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/stretchr/testify/require"
)

func TestRendererCandidates(t *testing.T) {
	t.Setenv("DISPLAY", "")

	cands := RendererCandidates()
	require.NotEmpty(t, cands)
	require.Equal(t, selection.RendererOption{Name: selection.Software, Available: true}, cands[len(cands)-1])

	names := make([]string, 0, len(cands)-1)
	for _, c := range cands[:len(cands)-1] {
		_, ok := c.Driver.(gpu.X11Driver)
		require.True(t, ok)
		require.False(t, c.Available)
		require.Contains(t, c.Detail, "DISPLAY")

		names = append(names, c.Name)
	}

	require.Contains(t, names, selection.Vulkan)
	require.Less(t, slices.Index(names, selection.Vulkan), slices.Index(names, selection.GL))
}

func TestWindow_GpuSetup(t *testing.T) {
	t.Run("GPUSkipsTransparentWindows", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(selection.RendererEnv, "")

		r := gpu.NewRaster(8, 8)
		auto := &Window{xid: 1, depth: 32, w: 8, h: 8, raster: r, gpuWanted: true}
		require.NoError(t, auto.gpuSetup(), "auto keeps transparent windows on software")
		require.False(t, r.SinkAttached())

		t.Setenv(selection.RendererEnv, "gl")

		explicit := &Window{xid: 1, depth: 32, w: 8, h: 8, raster: r, gpuWanted: true}
		require.ErrorIs(t, explicit.gpuSetup(), ErrNoGLPresenter)
		require.False(t, r.SinkAttached())
	})

	t.Run("VulkanUnavailableFallsBackToSoftware", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(selection.RendererEnv, "vulkan")

		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		require.ErrorIs(t, w.gpuSetup(), selection.ErrRendererUnavailable)
		require.Nil(t, w.backend)
		require.False(t, r.SinkAttached())
	})
}

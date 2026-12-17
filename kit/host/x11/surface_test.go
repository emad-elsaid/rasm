//go:build linux

// GL presenter wiring: the opt-in switch, the software fallback and one live
// EGL-on-X11 presentation check.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu/backends/gl"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestWindow_Present(t *testing.T) {
	// TestLiveX11GLPresent renders one kit scene through the GL sink into a real
	// X11 window, presents it and compares the window surface to the software
	// raster with the H1 tolerance; it then resizes and forces a present failure
	// to check the software fallback. It opens one window and closes it at once.
	t.Run("LiveX11GLPresent", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Skip("no X11 display")
		}
		t.Setenv("BUI_UI_SCALE", "1")
		t.Setenv(gpuEnv, "gl")
		kit.SetAnimations(false)

		win, err := NewWindow("bui-go GL present", kit.NewContext(liveScene()), 96, 96)
		require.NoError(t, err)
		require.NotNil(t, win)
		defer win.Free()
		win.Show()
		waitViewable(t, win)

		win.SetGPU(true)
		win.RenderNow()
		if !win.GPU() {
			t.Skipf("EGL-on-X11 unavailable: %v", win.GPUErr())
		}
		require.NoError(t, win.GPUErr())
		require.True(t, win.raster.SinkAttached())
		win.mu.Lock()
		back := win.glBack
		win.mu.Unlock()
		require.True(t, back.SurfaceAttached())

		compareGL(t, win, back, "first frame")

		// the EGL window surface follows ConfigureNotify and the FBO follows the
		// stream's viewport; both must still match software
		win.SetSize(120, 100)
		win.sync()
		win.RenderNow()
		compareGL(t, win, back, "resized frame")

		// force a present failure: the host must drop the presenter and paint
		// the next frame with the software raster
		back.Detach()
		win.RenderNow()
		require.False(t, win.GPU(), "a failed present falls back to software")
		require.ErrorIs(t, win.GPUErr(), gl.ErrNoWindowSurface)
		require.False(t, win.raster.SinkAttached())

		win.RenderNow()
		ww, hh := win.GetSize()

		captured := captureWindow(t, win, ww, hh)
		for i, v := range captured {
			require.Equalf(t, win.raster.Pixels()[i]&0x00FFFFFF, v,
				"software fallback pixel %d at %dx%d", i, ww, hh)
		}

		win.Close()
		require.False(t, win.IsOpen())
	})

	// TestLiveX11VulkanPresent renders one kit scene through the Vulkan sink into
	// a real X11 window, presents it, and compares the window content to the
	// software raster with the H1 tolerance; it resizes once and then closes the
	// backend to check the software fallback. One window, closed at once.
	t.Run("LiveX11VulkanPresent", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Skip("no X11 display")
		}
		t.Setenv("BUI_UI_SCALE", "1")
		t.Setenv(gpuEnv, "vulkan")
		kit.SetAnimations(false)

		win, err := NewWindow("bui-go Vulkan present", kit.NewContext(liveScene()), 96, 96)
		require.NoError(t, err)
		require.NotNil(t, win)
		defer win.Free()
		win.Show()
		waitViewable(t, win)

		win.SetGPU(true)
		win.RenderNow()
		if !win.GPU() {
			t.Skipf("Vulkan-on-X11 unavailable: %v", win.GPUErr())
		}
		require.NoError(t, win.GPUErr())
		require.True(t, win.raster.SinkAttached())
		win.mu.Lock()
		back := win.vkBack
		win.mu.Unlock()
		require.NotNil(t, back)
		require.True(t, back.SurfaceAttached())

		compareVK(t, win, back, "first frame")

		win.SetSize(120, 100)
		win.sync()
		win.RenderNow()
		compareVK(t, win, back, "resized frame")

		// a closed presenter makes the next Present fail: the host drops the
		// sink and renders the following frame with the software raster.
		back.Close()
		win.RenderNow()
		require.False(t, win.GPU(), "a failed present falls back to software")
		require.ErrorIs(t, win.GPUErr(), vulkan.ErrNoWindowSurface)
		require.False(t, win.raster.SinkAttached())

		win.RenderNow()
		ww, hh := win.GetSize()

		captured := captureWindow(t, win, ww, hh)
		for i, v := range captured {
			require.Equalf(t, win.raster.Pixels()[i]&0x00FFFFFF, v,
				"software fallback pixel %d at %dx%d", i, ww, hh)
		}

		win.Close()
		require.False(t, win.IsOpen())
	})
}

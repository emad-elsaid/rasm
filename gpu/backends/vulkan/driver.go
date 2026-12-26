// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import "github.com/emad-elsaid/rasm/gpu"

// Driver opens Vulkan swapchains and offscreen renderers.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "vulkan"
}

// Probe checks for the Vulkan loader.
func (Driver) Probe() error {
	if !Available() {
		return ErrNoVulkan
	}

	return nil
}

// OpenX11 creates a swapchain on the supplied Xlib display.
func (Driver) OpenX11(_ *gpu.Runtime, display uintptr, xid, _ uint32, w, h int) (gpu.X11Surface, error) {
	b, err := NewWithConfig(Config{Display: display, Window: uintptr(xid), Width: w, Height: h})
	if err != nil {
		return nil, err
	}

	if !b.SurfaceAttached() {
		b.Close()

		return nil, ErrNoWindowSurface
	}

	return b, nil
}

// OpenReadback creates a target that can also export DMA-BUF images.
func (Driver) OpenReadback(_ *gpu.Runtime, w, h int) (gpu.Readback, error) {
	b, err := NewWithConfig(Config{Width: w, Height: h})
	if err != nil {
		return nil, err
	}

	return b, nil
}

// OpenOffscreen sizes the target on the first frame.
func (d Driver) OpenOffscreen(rt *gpu.Runtime) (gpu.Offscreen, error) {
	return d.OpenReadback(rt, 0, 0)
}

// OpenAndroid defers surface attachment until the activity lends a native window.
func (Driver) OpenAndroid() (gpu.AndroidSurface, error) {
	b, err := New()
	if err != nil {
		return nil, err
	}

	return b, nil
}

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import "github.com/emad-elsaid/rasm/gpu"

// Driver opens EGL window and offscreen renderers.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "gl"
}

// Probe checks for EGL and OpenGL ES.
func (Driver) Probe() error {
	if !Available() {
		return ErrNoGL
	}

	return nil
}

// OpenX11 creates an EGL context matching the window's visual.
func (Driver) OpenX11(rt *gpu.Runtime, display uintptr, xid, visual uint32, w, h int) (gpu.X11Surface, error) {
	if rt == nil {
		rt = gpu.NewRuntime()
	}

	b, err := NewWithConfig(Config{Runtime: rt, Display: display, Visual: visual, Width: w, Height: h})
	if err != nil {
		return nil, err
	}

	if err := b.AttachWindow(display, xid, w, h); err != nil {
		b.Close()

		return nil, err
	}

	return b, nil
}

// OpenOffscreen shares the runtime's EGL display.
func (Driver) OpenOffscreen(rt *gpu.Runtime) (gpu.Offscreen, error) {
	b, err := New(rt)
	if err != nil {
		return nil, err
	}

	return b, nil
}

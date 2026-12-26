// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"errors"

	"github.com/emad-elsaid/rasm/gpu"
)

// Driver opens Direct3D 11 swapchains.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "d3d11"
}

// Probe checks for the runtime and shader compiler.
func (Driver) Probe() error {
	if !Available() {
		return errors.New("Direct3D 11 is unavailable")
	}

	return nil
}

// OpenWin32 creates a swapchain for the supplied window.
func (Driver) OpenWin32(hwnd uintptr) (gpu.Win32Surface, error) {
	b, err := New(hwnd)
	if err != nil {
		return nil, err
	}

	return b, nil
}

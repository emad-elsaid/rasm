//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"

	"github.com/emad-elsaid/rasm/gpu"
)

// Driver opens Metal renderers on the AppKit thread.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "metal"
}

// Probe checks for a default Metal device.
func (Driver) Probe() error {
	if !Available() {
		return errors.New("metal: no default device")
	}

	return nil
}

// OpenCocoa creates a layer within the caller's autorelease pool.
func (Driver) OpenCocoa() (gpu.CocoaSurface, uintptr, error) {
	b, err := New()
	if err != nil {
		return nil, 0, err
	}

	layer := send(class("CAMetalLayer"), "layer")
	if layer == 0 {
		b.Close()

		return nil, 0, errors.New("metal: CAMetalLayer unavailable")
	}

	b.AttachLayer(layer)

	return b, uintptr(layer), nil
}

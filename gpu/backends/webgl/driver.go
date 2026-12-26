// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import "github.com/emad-elsaid/rasm/gpu"

// Driver opens WebGL canvas renderers.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "webgl"
}

// Probe tests a temporary canvas without touching the application canvas.
func (Driver) Probe() error {
	if !Available() {
		return ErrNoContext
	}

	return nil
}

// OpenCanvas preserves the drawing buffer between partial repaints.
func (Driver) OpenCanvas(element any) (gpu.CanvasSurface, error) {
	b, err := NewFromElementWithConfig(element, Config{PreserveDrawingBuffer: true})
	if err != nil {
		return nil, err
	}

	return b, nil
}

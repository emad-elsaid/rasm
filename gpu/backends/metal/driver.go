//go:build !darwin || ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"

	"github.com/emad-elsaid/rasm/gpu"
)

// Driver describes Metal for cross-platform renderer selection.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "metal"
}

// Probe reports that Metal requires macOS.
func (Driver) Probe() error {
	return errors.New("metal: requires macOS")
}

// OpenCocoa always fails outside macOS.
func (d Driver) OpenCocoa() (gpu.CocoaSurface, uintptr, error) {
	return nil, 0, d.Probe()
}

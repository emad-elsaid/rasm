//go:build !windows

// SPDX-License-Identifier: GPL-3.0-or-later

// Package d3d11 provides the Direct3D 11 renderer on Windows.
package d3d11

import (
	"errors"

	"github.com/emad-elsaid/rasm/gpu"
)

// Driver describes Direct3D 11 for cross-platform renderer selection.
type Driver struct{}

// Name returns the renderer selection key.
func (Driver) Name() string {
	return "d3d11"
}

// Probe reports that Direct3D 11 requires Windows.
func (Driver) Probe() error {
	return errors.New("d3d11: requires Windows")
}

// OpenWin32 always fails outside Windows.
func (d Driver) OpenWin32(uintptr) (gpu.Win32Surface, error) {
	return nil, d.Probe()
}

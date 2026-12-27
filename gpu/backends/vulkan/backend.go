//go:build !linux || js

// SPDX-License-Identifier: GPL-3.0-or-later

// The non-Linux stub: the Vulkan loader lives on the desktop only.

package vulkan

import (
	"image"

	"github.com/emad-elsaid/rasm/gpu"
)

// Backend is unavailable on this platform.
type Backend struct{}

// Available is always false outside Linux.
func Available() bool {
	return false
}

// New always fails with ErrUnsupported.
func New() (*Backend, error) {
	return nil, ErrUnsupported
}

// NewWithConfig always fails with ErrUnsupported.
func NewWithConfig(Config) (*Backend, error) {
	return nil, ErrUnsupported
}

// Sink returns nil: there is no backend.
func (b *Backend) Sink() gpu.Sink {
	return nil
}

// Info reports the empty device.
func (b *Backend) Info() Info {
	return Info{}
}

// FrameSize reports an empty target.
func (b *Backend) FrameSize() (width, height int) {
	return 0, 0
}

// SurfaceAttached reports that no native surface exists.
func (b *Backend) SurfaceAttached() bool {
	return false
}

// SetAndroidWindow always fails outside Linux.
func (b *Backend) SetAndroidWindow(uintptr, image.Point, image.Point) error {
	return ErrUnsupported
}

// Present always fails outside Linux.
func (b *Backend) Present() error {
	return ErrUnsupported
}

// SetVSync returns false without a native Vulkan surface.
func (b *Backend) SetVSync(bool) bool {
	return false
}

// Err reports ErrUnsupported outside Linux.
func (b *Backend) Err() error {
	return ErrUnsupported
}

// ReadFrame always fails with ErrUnsupported.
func (b *Backend) ReadFrame([]uint32) error {
	return ErrUnsupported
}

// ReadFrameRegions always fails with ErrUnsupported.
func (b *Backend) ReadFrameRegions([]uint32, [][4]int) error {
	return ErrUnsupported
}

// Close is a no-op.
func (b *Backend) Close() {}

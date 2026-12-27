//go:build !linux || android

// SPDX-License-Identifier: GPL-3.0-or-later

// The stub: the package keeps its API on every platform, but there is no
// native GL context, so the constructor reports ErrUnsupported. The wasm
// sibling is gpu/backends/webgl.

package gl

import "github.com/emad-elsaid/rasm/gpu"

// Backend is the native GL presenter; unavailable on this platform.
type Backend struct {
	sink *gpu.FuncSink
}

// Available is always false outside Linux.
func Available() bool {
	return false
}

// New always returns ErrUnsupported outside Linux.
func New(*gpu.Runtime) (*Backend, error) {
	return nil, ErrUnsupported
}

// NewWithConfig always returns ErrUnsupported outside Linux.
func NewWithConfig(cfg Config) (*Backend, error) {
	return nil, ErrUnsupported
}

// Sink returns the empty callback set of a backend that cannot draw.
func (b *Backend) Sink() gpu.Sink {
	if b.sink == nil {
		return nil
	}

	return b.sink
}

// Info returns an empty context description.
func (b *Backend) Info() Info {
	return Info{}
}

// SetVSync returns false without a native EGL window.
func (b *Backend) SetVSync(bool) bool {
	return false
}

// Err reports ErrUnsupported outside Linux.
func (b *Backend) Err() error {
	return ErrUnsupported
}

// ReadFrame always reports ErrUnsupported outside Linux.
func (b *Backend) ReadFrame(dst []uint32) error {
	return ErrUnsupported
}

// ReadPixels always reports ErrUnsupported outside Linux.
func (b *Backend) ReadPixels(dst []byte) error {
	return ErrUnsupported
}

// AttachWindow always reports ErrUnsupported outside Linux.
func (b *Backend) AttachWindow(display uintptr, window uint32, w, h int) error {
	return ErrUnsupported
}

// Detach is a no-op outside Linux.
func (b *Backend) Detach() {}

// SurfaceAttached is always false outside Linux.
func (b *Backend) SurfaceAttached() bool {
	return false
}

// Present always reports ErrUnsupported outside Linux.
func (b *Backend) Present() error {
	return ErrUnsupported
}

// ReadSurfacePixels always reports ErrUnsupported outside Linux.
func (b *Backend) ReadSurfacePixels(dst []uint32) error {
	return ErrUnsupported
}

// FrameSize reports an empty target.
func (b *Backend) FrameSize() (width, height int) {
	return 0, 0
}

// Close is a no-op.
func (b *Backend) Close() {}

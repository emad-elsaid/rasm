//go:build !js || !wasm

// SPDX-License-Identifier: GPL-3.0-or-later

// The non-JS stub: the package keeps its API and builds everywhere, but
// there is no GL, so constructors report ErrUnsupported.

package webgl

import "github.com/emad-elsaid/rasm/gpu"

// Backend is the WebGL presenter; unavailable outside the browser.
type Backend struct {
	sink *gpu.FuncSink
}

// Available is always false outside the browser.
func Available() bool {
	return false
}

// New always returns ErrUnsupported on a non-JS build.
func New(canvasID string) (*Backend, error) {
	return nil, ErrUnsupported
}

// NewWithConfig always returns ErrUnsupported on a non-JS build.
func NewWithConfig(cfg Config) (*Backend, error) {
	return nil, ErrUnsupported
}

// NewFromElement always returns ErrUnsupported on a non-JS build.
func NewFromElement(el any) (*Backend, error) {
	return nil, ErrUnsupported
}

// NewFromElementWithConfig always returns ErrUnsupported on a non-JS build.
func NewFromElementWithConfig(el any, cfg Config) (*Backend, error) {
	return nil, ErrUnsupported
}

// Sink returns the empty callback set of a backend that cannot draw.
func (b *Backend) Sink() gpu.Sink {
	if b.sink == nil {
		return nil
	}

	return b.sink
}

// Err reports ErrUnsupported outside the browser.
func (b *Backend) Err() error {
	return ErrUnsupported
}

// ContextLost reports that no browser context exists.
func (b *Backend) ContextLost() bool {
	return true
}

// ContextLossEvent returns no event outside the browser.
func (b *Backend) ContextLossEvent() string {
	return ""
}

// Close is a no-op.
func (b *Backend) Close() {}

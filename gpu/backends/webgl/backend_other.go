//go:build !js || !wasm

// The non-JS stub: the package keeps its API and builds everywhere, but
// there is no GL, so constructors report ErrUnsupported.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import "github.com/emad-elsaid/bui-go/gpu"

// Backend is the WebGL presenter; unavailable outside the browser.
type Backend struct {
	sink gpu.Sink
}

// Available is always false outside the browser.
func Available() bool { return false }

// New always returns ErrUnsupported on a non-JS build.
func New(canvasID string) (*Backend, error) { return nil, ErrUnsupported }

// NewWithConfig always returns ErrUnsupported on a non-JS build.
func NewWithConfig(cfg Config) (*Backend, error) { return nil, ErrUnsupported }

// NewFromElement always returns ErrUnsupported on a non-JS build.
func NewFromElement(el any) (*Backend, error) { return nil, ErrUnsupported }

// NewFromElementWithConfig always returns ErrUnsupported on a non-JS build.
func NewFromElementWithConfig(el any, cfg Config) (*Backend, error) { return nil, ErrUnsupported }

// Sink returns the empty callback set of a backend that cannot draw.
func (b *Backend) Sink() *gpu.Sink { return &b.sink }

// Capabilities reports no support outside the browser.
func (b *Backend) Capabilities() gpu.Capabilities { return gpu.Capabilities{} }

// Close is a no-op.
func (b *Backend) Close() {}

var _ gpu.Backend = (*Backend)(nil)

var _ gpu.Presenter = (*Backend)(nil)

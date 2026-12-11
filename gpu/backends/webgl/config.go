// Context configuration shared by both builds.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import "errors"

// Constructor errors. The browser build reports its own as well.
var (
	// ErrUnsupported is returned by the non-JS build: WebGL needs
	// GOOS=js GOARCH=wasm.
	ErrUnsupported = errors.New("webgl: backend requires GOOS=js GOARCH=wasm")
	// ErrNoCanvas means the canvas id or element is missing.
	ErrNoCanvas = errors.New("webgl: canvas not found")
	// ErrNoDocument means there is no document to look a canvas up in.
	ErrNoDocument = errors.New("webgl: no document")
	// ErrNoContext means the canvas refused both WebGL2 and WebGL1.
	ErrNoContext = errors.New("webgl: no WebGL context")
)

// Config selects the canvas and the context attributes.
type Config struct {
	// CanvasID names the canvas element; required by NewWithConfig.
	CanvasID string

	// Opaque makes the drawing buffer opaque instead of keeping alpha.
	Opaque bool

	// NoAntialias disables the browser's MSAA request.
	NoAntialias bool

	// PreserveDrawingBuffer keeps the previous frame between composites.
	// The default (false) gives every frame a clean buffer, which is what
	// a full-frame stream needs; set it only for partial-update streams.
	PreserveDrawingBuffer bool

	// NoText disables the Canvas2D text fallback, so Capabilities.Text is
	// false and the Text callback stays nil.
	NoText bool

	// MaxTextures bounds each texture cache (images, text). Zero uses
	// defaultMaxTextures.
	MaxTextures int
}

// defaultMaxTextures caps the cached image and text textures.
const defaultMaxTextures = 256

// SPDX-License-Identifier: GPL-3.0-or-later

// Context configuration shared by both builds.

package webgl

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

const (
	// ErrUnsupported is returned by the non-JS build: WebGL needs
	// GOOS=js GOARCH=wasm.
	ErrUnsupported sentinel = "webgl: backend requires GOOS=js GOARCH=wasm"
	// ErrNoCanvas means the canvas id or element is missing.
	ErrNoCanvas sentinel = "webgl: canvas not found"
	// ErrNoDocument means there is no document to look a canvas up in.
	ErrNoDocument sentinel = "webgl: no document"
	// ErrNoContext means the canvas refused both WebGL2 and WebGL1.
	ErrNoContext sentinel = "webgl: no WebGL context"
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

	// NoText disables the Canvas2D text fallback, so the text path is
	// false and the Text callback stays nil.
	NoText bool

	// MaxTextures bounds each image, mesh and text cache; zero uses 256.
	MaxTextures int
}

// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// NewRuntime creates a GPU owner; share it across concurrent rendering contexts.
func NewRuntime() *Runtime {
	return new(Runtime)
}

// Uniforms supplies scalar float uniforms. The renderer sets vec2 uResolution.
type Uniforms map[string]float64

// ErrShaderUnavailable means the platform cannot run a fragment shader.
const ErrShaderUnavailable sentinel = "gpu: fragment shaders unavailable"

type shaderDriver interface {
	draw(dst []byte, w, h int, source string, uniforms Uniforms) error
	close()
}

// ErrNoRuntime means a native graphics client has no display owner.
const ErrNoRuntime sentinel = "gpu: missing runtime"

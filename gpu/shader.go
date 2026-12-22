// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"errors"

	"github.com/emad-elsaid/rasm/gpu/internal/egl"
)

// Runtime coordinates displays for all GL and shader clients in a process.
type Runtime struct {
	Displays egl.Displays
}

// NewRuntime creates a GPU owner; share it across concurrent rendering contexts.
func NewRuntime() *Runtime {
	return new(Runtime)
}

// Close stops new EGL acquisitions without invalidating outstanding clients.
func (rt *Runtime) Close() {
	rt.Displays.Close()
}

// NewShaderCache creates a cache whose driver shares this runtime's displays.
func (rt *Runtime) NewShaderCache() ShaderCache {
	return ShaderCache{runtime: rt}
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

// ShaderCache owns one context's programs. Create it with Runtime.NewShaderCache.
type ShaderCache struct {
	runtime *Runtime
	driver  shaderDriver
	err     error
}

// Render writes straight-alpha RGBA rows, top to bottom.
func (c *ShaderCache) Render(dst []byte, w, h int, source string, uniforms Uniforms) error {
	if w <= 0 || h <= 0 || w > len(dst)/4/h {
		return errors.New("gpu: invalid shader target")
	}

	if _, reserved := uniforms["uResolution"]; reserved {
		return errors.New("gpu: uResolution is set by the renderer")
	}

	if source == "" {
		return ErrShaderUnavailable
	}

	if c.driver == nil && c.err == nil {
		c.driver, c.err = openShaderDriver(c.runtime)
	}

	if c.err != nil {
		return c.err
	}

	return c.driver.draw(dst[:w*h*4], w, h, source, uniforms)
}

// Close releases the context and all cached programs.
func (c *ShaderCache) Close() {
	if c.driver != nil {
		c.driver.close()
	}

	*c = ShaderCache{runtime: c.runtime}
}

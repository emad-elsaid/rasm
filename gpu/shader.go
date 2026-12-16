// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "errors"

// Uniforms supplies scalar float uniforms. The renderer sets vec2 uResolution.
type Uniforms map[string]float64

// ErrShaderUnavailable means the platform cannot run a fragment shader.
var ErrShaderUnavailable = errors.New("gpu: fragment shaders unavailable")

const shaderVertex = `#version 300 es
void main() {
    vec2 p = vec2((gl_VertexID << 1) & 2, gl_VertexID & 2);
    gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}`

type shaderDriver interface {
	draw(dst []byte, w, h int, source string, uniforms Uniforms) error
	close()
}

// ShaderCache owns the programs of one rendering context. Its zero value is ready to use.
type ShaderCache struct {
	driver shaderDriver
	err    error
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
		c.driver, c.err = openShaderDriver()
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
	*c = ShaderCache{}
}

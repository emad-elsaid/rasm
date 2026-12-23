// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"errors"
)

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

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"fmt"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// Device provides a GLES context sharing textures with the UI but isolated from its state.
type Device struct{ b *Backend }

// Context lends a bound RGBA framebuffer with a full-size viewport for one callback.
type Context struct {
	target  gpu.Target
	surface *surface
}

type surface struct {
	b       *Backend
	tex, fb uint32
}

// Backend identifies the native command API.
func (d *Device) Backend() string {
	return "gl"
}

// Handle returns the borrowed EGL context after the first target allocation.
func (d *Device) Handle() uintptr {
	if d.b.closed && !d.b.closingWidget {
		return 0
	}

	return d.b.widgetContext
}

// ProcAddr resolves an OpenGL ES function for use during rendering.
func (d *Device) ProcAddr(name string) uintptr {
	if d.b.closed && !d.b.closingWidget {
		return 0
	}

	return d.b.egl.api.getProcAddress(name)
}

// NewTarget creates a framebuffer with a sampleable color texture.
func (d *Device) NewTarget(w, h int) (gpu.Target, error) {
	return d.b.targets.NewTarget(w, h)
}

// Retire runs cleanup with the widget context current before its destruction.
func (d *Device) Retire(fn func()) {
	if fn == nil || d.b.widgetContext == 0 {
		return
	}

	d.b.targets.Retire(func() { d.b.releaseWidget(fn) })
}

// OnClose runs with the widget context current, or Handle zero if unavailable.
func (d *Device) OnClose(fn func()) func() {
	return d.b.targets.OnClose(fn)
}

// Device returns the owner of the shared context.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// Framebuffer returns the borrowed framebuffer name.
func (c *Context) Framebuffer() uint32 {
	return c.surface.fb
}

// Texture returns the borrowed GL_TEXTURE_2D color attachment.
func (c *Context) Texture() uint32 {
	return c.surface.tex
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	b := s.b
	if err := b.bindWidget(); err != nil {
		return err
	}

	defer func() {
		b.gl.finish()

		if err := b.egl.bindCurrent(); err != nil {
			b.err = err
		}
	}()

	w, h := t.Size()

	b.gl.bindFramebuffer(glFramebuffer, s.fb)
	b.gl.viewport(0, 0, frame.Int32(w), frame.Int32(h))
	b.gl.disable(glScissorTest)

	err := fn(&Context{t, s})
	for code := b.gl.getError(); code != glNoError; code = b.gl.getError() {
		if err == nil {
			err = fmt.Errorf("gl: widget render: %#x", code)
		}
	}

	return err
}

func (s *surface) Release() {
	s.b.releaseWidget(s.destroy)
}

func (s *surface) destroy() {
	s.b.gl.deleteFramebuffers(1, &s.fb)
	s.b.gl.deleteTextures(1, &s.tex)
}

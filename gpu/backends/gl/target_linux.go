//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"fmt"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

type surface struct {
	b       *Backend
	tex, fb uint32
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

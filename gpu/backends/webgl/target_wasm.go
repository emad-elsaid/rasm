//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"fmt"
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu"
)

const glFramebuffer = 0x8d40

type surface struct {
	b       *Backend
	tex, fb js.Value
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	gl := s.b.gl
	defer s.b.restoreUI()

	w, h := t.Size()

	gl.Call("bindFramebuffer", glFramebuffer, s.fb)
	gl.Call("viewport", 0, 0, w, h)
	gl.Call("disable", glScissorTest)

	err := fn(&Context{t, s})
	for code := gl.Call("getError").Int(); code != 0; code = gl.Call("getError").Int() {
		if err == nil {
			err = fmt.Errorf("webgl: widget render: %#x", code)
		}
	}

	return err
}

func (s *surface) Release() {
	s.b.gl.Call("deleteFramebuffer", s.fb)
	s.b.gl.Call("deleteTexture", s.tex)
}

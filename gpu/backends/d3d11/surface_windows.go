// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
)

type surface struct {
	b                 *Backend
	tex, view, sample *object
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) (err error) {
	const finishCommandList, executeCommandList = 114, 58

	d := s.b.deferred
	w, h := t.Size()
	viewport := [6]float32{0, 0, float32(w), float32(h), 0, 1}
	d.call(rsSetViewports, 1, uintptr(unsafe.Pointer(&viewport)))
	d.call(omSetRenderTargets, 1, uintptr(unsafe.Pointer(&s.view)), 0)

	var commands *object

	complete := false

	defer func() {
		hr := d.call(finishCommandList, 0, uintptr(unsafe.Pointer(&commands)))
		defer commands.release()

		if !complete {
			return
		}

		if err = check("finish widget commands", hr); err == nil {
			s.b.context.call(executeCommandList, uintptr(unsafe.Pointer(commands)), 1)
		}
	}()

	err = fn(&Context{t, s})
	complete = err == nil

	return err
}

func (s *surface) Release() {
	s.sample.release()
	s.view.release()
	s.tex.release()
}

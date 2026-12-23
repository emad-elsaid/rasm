// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"github.com/emad-elsaid/rasm/gpu"
)

type surface struct {
	b   *Backend
	tex *texture
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	b := s.b
	if b.err != nil || !b.beginCommands() {
		return b.err
	}

	s.transition(s.tex.layout, vkImageLayoutGeneral)

	if err := fn(&Context{t, s}); err != nil {
		return err
	}

	s.transition(vkImageLayoutGeneral, vkImageLayoutShaderReadOnly)
	b.submitCommands()

	if b.err != nil {
		return b.err
	}

	s.tex.layout = vkImageLayoutShaderReadOnly

	return nil
}

func (s *surface) Release() {
	s.b.destroyTexture(s.tex)
}

func (s *surface) transition(from, to uint32) {
	b := s.b
	barrier := b.imageBarrier(s.tex.image, from, to)
	b.api.cmdPipelineBarrier(
		b.cmd,
		vkPipelineStageAllCommands,
		vkPipelineStageAllCommands,
		0,
		0,
		nil,
		0,
		nil,
		1,
		&barrier,
	)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"errors"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

type shaderState struct {
	cache gpu.ShaderCache
	rgba  []byte
	image gpu.Pixmap
}

func (rd *Renderer) closeShaders() {
	if rd.shaders != nil {
		rd.shaders.cache.Close()

		rd.shaders = nil
	}
}

// Shader draws GLSL ES 3.00; the optional fallback fills top-down, straight-alpha RGBA bytes.
func (rd *Renderer) Shader(rect Rect, source string, uniforms gpu.Uniforms, fallback ...func([]byte, int, int)) error {
	if rd.R == nil || !rd.ClipVisible(rect) || rect.Xmax <= rect.Xmin || rect.Ymax <= rect.Ymin {
		return nil
	}

	w, h := rect.W(), rect.H()
	if w <= 0 || h <= 0 || w > (1<<26)/h {
		return errors.New("rasm: shader target exceeds 64 megapixels")
	}

	if len(fallback) > 1 {
		return errors.New("rasm: expected at most one shader fallback")
	}

	owner := rd
	if rd.Ctx != nil && rd.Ctx.RD != nil {
		owner = rd.Ctx.RD
	}

	if owner.shaders == nil {
		owner.shaders = &shaderState{}
		if owner.Ctx != nil {
			owner.shaders.cache = owner.Ctx.GPU().NewShaderCache()
		}
	}

	s := owner.shaders
	n := w * h

	if cap(s.rgba) < n*4 {
		s.rgba = make([]byte, n*4)
		s.image.PX = make([]uint32, n)
	}

	rgba := s.rgba[:n*4]
	if err := s.cache.Render(rgba, w, h, source, uniforms); err != nil {
		if len(fallback) == 0 || fallback[0] == nil || !errors.Is(err, gpu.ErrShaderUnavailable) {
			return err
		}

		clear(rgba)
		fallback[0](rgba, w, h)
	}

	s.image.W, s.image.H = w, h
	s.image.PX = s.image.PX[:n]
	imbuf.Premultiply(s.image.PX, rgba, n)
	rd.R.DrawImage(float32(rect.Xmin), float32(rect.Ymin), float32(w), float32(h), &s.image, nil, 1, 0)

	return nil
}

//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

type (
	extent     struct{ Width, Height, Depth int }
	clearColor struct{ Red, Green, Blue, Alpha float64 }
)

func (b *Backend) begin(w, h int) {
	if b.atlas.Stale(b.batch.TextResources()) {
		b.atlas.Reset()

		for _, id := range b.pages {
			send(id, "release")
		}

		b.pages = nil
	}

	if w != b.batch.Width() || h != b.batch.Height() {
		send(b.target, "release")

		b.target = 0
	}

	b.batch.Begin(w, h)
}

func (b *Backend) end() error {
	defer pool()()
	defer b.targets.End()
	defer b.releaseTextures()

	b.presented = false
	if b.err != nil || b.batch.Width() == 0 || b.batch.Height() == 0 {
		return b.Err()
	}

	const load, clearTarget = 1, 2

	action := load

	if b.target == 0 {
		b.target = b.newTexture(b.batch.Width(), b.batch.Height(), bgra8)
		action = clearTarget
	}

	if b.target == 0 {
		b.err = errors.New("metal: no render target")

		return b.Err()
	}

	pass := send(class("MTLRenderPassDescriptor"), "renderPassDescriptor")
	color := send(send(pass, "colorAttachments"), "objectAtIndexedSubscript:", 0)
	send(color, "setTexture:", b.target)
	send(color, "setClearColor:", clearColor{})
	send(color, "setLoadAction:", action)
	send(color, "setStoreAction:", 1)

	cmd := send(b.queue, "commandBuffer")
	encoder := send(cmd, "renderCommandEncoderWithDescriptor:", pass)

	if encoder == 0 {
		b.err = errors.New("metal: no render command encoder")

		return b.Err()
	}

	b.encode(encoder)
	send(encoder, "endEncoding")

	if b.err != nil {
		return b.Err()
	}

	if b.layer != 0 {
		b.present(cmd)

		if b.err != nil {
			return b.Err()
		}
	}

	b.err = submit(cmd)

	return b.Err()
}

func (b *Backend) present(cmd objc.ID) {
	drawable := send(b.layer, "nextDrawable")
	dst := send(drawable, "texture")

	if dst == 0 || int(send(dst, "width")) != b.batch.Width() || int(send(dst, "height")) != b.batch.Height() {
		return
	}

	blit := send(cmd, "blitCommandEncoder")
	if blit == 0 {
		b.err = errors.New("metal: no presentation blit encoder")

		return
	}

	send(blit, "copyFromTexture:toTexture:", b.target, dst)
	send(blit, "endEncoding")
	send(cmd, "presentDrawable:", drawable)

	b.presented = true
}

func submit(cmd objc.ID) error {
	send(cmd, "commit")
	send(cmd, "waitUntilCompleted")

	if send(cmd, "status") != 4 {
		return failure("execute commands", send(cmd, "error"))
	}

	return nil
}

func (b *Backend) encode(enc objc.ID) {
	w, h := b.batch.Width(), b.batch.Height()
	if data := b.batch.Data(); len(data) > 0 {
		vbo := send(b.device, "newBufferWithBytes:length:options:", &data[0], len(data), 0)
		if vbo == 0 {
			b.err = errors.New("metal: vertex buffer allocation failed")

			return
		}

		defer send(vbo, "release")

		size := [2]float32{float32(w), float32(h)}

		send(enc, "setVertexBuffer:offset:atIndex:", vbo, 0, 0)
		send(enc, "setVertexBytes:length:atIndex:", &size[0], 8, 1)
	}

	var (
		last     frame.DrawKind
		previous scissor
		bound    texture
	)

	for _, d := range b.batch.Draws() {
		box, ok := clip(d, w, h)
		if !ok {
			continue
		}

		if box != previous {
			send(enc, "setScissorRect:", box)

			previous = box
		}

		if last != d.Kind {
			send(enc, "setRenderPipelineState:", b.pipelines[d.Kind])

			last = d.Kind
		}

		b.draw(enc, d, &bound)
	}
}

func (b *Backend) draw(enc objc.ID, d frame.Draw, bound *texture) {
	const triangles = 3

	if d.Kind == frame.DrawClear {
		send(enc, "setFragmentBytes:length:atIndex:", &d.Color[0], 16, 0)
		send(enc, "drawPrimitives:vertexStart:vertexCount:", triangles, 0, 3)

		return
	}

	if d.Kind == frame.DrawLCD {
		send(enc, "setBlendColorRed:green:blue:alpha:", d.Color[0], d.Color[1], d.Color[2], float32(1))
	}

	t := texture{b.white, b.nearest}
	if d.Texture <= frame.TargetSlot {
		t = texture{frame.Sample[*surface](&b.targets, d.Texture).id, b.linear}
	} else if d.Texture != frame.BlankTexture {
		t = b.textures[d.Texture]
	}

	if bound.id != t.id {
		send(enc, "setFragmentTexture:atIndex:", t.id, 0)
	}

	if bound.sampler != t.sampler {
		send(enc, "setFragmentSamplerState:atIndex:", t.sampler, 0)
	}

	*bound = t

	send(enc, "drawPrimitives:vertexStart:vertexCount:", triangles, d.First, d.Count)
}

// ReadFrame copies the retained frame as top-down premultiplied ARGB words.
func (b *Backend) ReadFrame() ([]uint32, error) {
	if b.err != nil {
		return nil, b.err
	}

	if b.device == 0 || b.target == 0 {
		return nil, errors.New("metal: no offscreen frame")
	}

	pixels, err := b.readPixels()

	b.err = err

	return pixels, err
}

func (b *Backend) readPixels() ([]uint32, error) {
	defer pool()()

	w, h := b.batch.Width(), b.batch.Height()
	pitch := (w*4 + 255) &^ 255
	buf := send(b.device, "newBufferWithLength:options:", pitch*h, 0)

	if buf == 0 {
		return nil, errors.New("metal: readback allocation failed")
	}

	defer send(buf, "release")

	cmd := send(b.queue, "commandBuffer")
	blit := send(cmd, "blitCommandEncoder")

	if blit == 0 {
		return nil, errors.New("metal: no blit encoder")
	}

	send(
		blit,
		"copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:",
		b.target,
		0,
		0,
		extent{},
		extent{w, h, 1},
		buf,
		0,
		pitch,
		pitch*h,
	)
	send(blit, "endEncoding")

	if err := submit(cmd); err != nil {
		return nil, err
	}

	src := unsafe.Slice(objc.Send[*uint32](buf, objc.RegisterName("contents")), pitch/4*h)
	dst := make([]uint32, w*h)

	for y := range h {
		copy(dst[y*w:(y+1)*w], src[y*(pitch/4):])
	}

	return dst, nil
}

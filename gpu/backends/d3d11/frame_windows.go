// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"errors"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

func (b *Backend) begin(w, h int) {
	if b.err != nil {
		return
	}

	if b.atlas.Stale(b.batch.TextResources()) {
		b.releasePages()
		b.atlas.Reset()
	}

	b.batch.Begin(w, h)
}

func (b *Backend) end() error {
	defer b.targets.End()
	defer b.releaseTextures()

	if b.err != nil || b.batch.Width() == 0 || b.batch.Height() == 0 {
		return b.Err()
	}

	if err := b.resize(b.batch.Width(), b.batch.Height()); err != nil {
		b.err = err

		return b.Err()
	}

	if len(b.batch.Draws()) == 0 {
		return b.Err()
	}

	b.updatePages()

	if err := b.uploadVertices(); err != nil {
		b.err = err

		return b.Err()
	}

	b.draw()

	return b.Err()
}

func (b *Backend) uploadVertices() error {
	data := b.batch.Data()
	draws := b.batch.Draws()
	n := len(data)

	for i := range draws {
		if draws[i].Kind == frame.DrawClear {
			draws[i].First, draws[i].Count = n/frame.VertexBytes, 3

			n += 3 * frame.VertexBytes
		}
	}

	if n <= 0 || n > 1<<30 {
		return errors.New("d3d11: invalid vertex buffer size")
	}

	if n > b.capacity {
		b.vertices.release()

		b.vertices = nil
		b.capacity = max(n, 64<<10)

		d := bufferDesc{bytes: frame.Uint32(b.capacity), usage: 2, bind: 1, cpu: 0x10000}
		hr := b.device.call(3, uintptr(unsafe.Pointer(&d)), 0, uintptr(unsafe.Pointer(&b.vertices)))

		if err := check("create vertex buffer", hr); err != nil {
			return err
		}
	}

	var mapped mapping

	hr := b.context.call(mapResource, uintptr(unsafe.Pointer(b.vertices)), 0, 4, 0, uintptr(unsafe.Pointer(&mapped)))

	if err := check("map dynamic vertices", hr); err != nil {
		return err
	}

	copy(unsafe.Slice((*byte)(mapped.data), n), data)

	for _, d := range draws {
		if d.Kind == frame.DrawClear {
			dst := unsafe.Add(mapped.data, d.First*frame.VertexBytes)
			b.clearTriangle((*[3][8]float32)(dst), d.Color)
		}
	}

	b.context.call(unmap, uintptr(unsafe.Pointer(b.vertices)), 0)

	stride, offset := uint32(frame.VertexBytes), uint32(0)
	b.context.call(
		iaSetVertexBuffers,
		0,
		1,
		uintptr(unsafe.Pointer(&b.vertices)),
		uintptr(unsafe.Pointer(&stride)),
		uintptr(unsafe.Pointer(&offset)),
	)

	return nil
}

func (b *Backend) clearTriangle(dst *[3][8]float32, c [4]float32) {
	for i := range dst {
		dst[i] = [8]float32{0, 0, c[0], c[1], c[2], c[3]}
	}

	dst[1][0] = float32(b.width * 2)
	dst[2][1] = float32(b.height * 2)
}

func (b *Backend) draw() {
	var (
		bound texture
		kind  frame.DrawKind
		clip  [4]int32
	)

	for _, d := range b.batch.Draws() {
		box, ok := b.scissor(d.Scissor)
		if !ok {
			continue
		}

		if box != clip {
			clip = box
			b.context.call(rsSetScissorRects, 1, uintptr(unsafe.Pointer(&clip)))
		}

		if kind != d.Kind || d.Kind == frame.DrawLCD {
			kind = d.Kind
			b.setBlend(d)
		}

		t := texture{b.white, b.nearest}
		if d.Texture <= frame.TargetSlot {
			t = texture{frame.Sample[*surface](&b.targets, d.Texture).sample, b.linear}
		} else if d.Texture != frame.BlankTexture {
			t = b.textures[d.Texture]
		}

		if bound.view != t.view {
			b.context.call(psSetShaderResources, 0, 1, uintptr(unsafe.Pointer(&t.view)))
		}

		if bound.sampler != t.sampler {
			b.context.call(psSetSamplers, 0, 1, uintptr(unsafe.Pointer(&t.sampler)))
		}

		bound = t

		b.context.call(draw, uintptr(d.Count), uintptr(d.First))
	}

	var empty *object

	b.context.call(psSetShaderResources, 0, 1, uintptr(unsafe.Pointer(&empty)))
}

func (b *Backend) setBlend(d frame.Draw) {
	var state *object

	switch d.Kind {
	case frame.DrawTriangles:
		state = b.blend
	case frame.DrawClear:
		state = nil
	case frame.DrawLCD:
		state = b.lcd
	}

	b.context.call(omSetBlendState, uintptr(unsafe.Pointer(state)), uintptr(unsafe.Pointer(&d.Color)), 0xffffffff)
}

func (b *Backend) scissor(r [4]int) ([4]int32, bool) {
	x, y, w, h := r[0], r[1], r[2], r[3]
	if w <= 0 || h <= 0 {
		return [4]int32{0, 0, frame.Int32(b.width), frame.Int32(b.height)}, true
	}

	if x >= b.width || y >= b.height || x <= -w || y <= -h {
		return [4]int32{}, false
	}

	right, bottom := x+min(w, b.width-x), y+min(h, b.height-y)

	return [4]int32{frame.Int32(max(0, x)), frame.Int32(max(0, y)), frame.Int32(right), frame.Int32(bottom)}, true
}

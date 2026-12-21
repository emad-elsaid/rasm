//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"
	"fmt"
	"math"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

type region struct{ X, Y, Z, Width, Height, Depth int }

type texture struct {
	id, sampler objc.ID
}

type imageKey struct {
	key    gpu.PixmapKey
	w, h   int
	format gpu.PixmapFormat
}

func (b *Backend) newTexture(w, h, format int) objc.ID {
	if !frame.TextureFits(w, h, b.maxTexDim) {
		return 0
	}

	defer pool()()

	d := send(
		class("MTLTextureDescriptor"),
		"texture2DDescriptorWithPixelFormat:width:height:mipmapped:",
		format,
		w,
		h,
		false,
	)
	if format == bgra8 {
		send(d, "setUsage:", 5)
		send(d, "setStorageMode:", 2)
	}

	return send(b.device, "newTextureWithDescriptor:", d)
}

func (b *Backend) upload(w, h int, pixels []byte) objc.ID {
	if !frame.TextureFits(w, h, b.maxTexDim) || len(pixels) < w*h*4 {
		return 0
	}

	id := b.newTexture(w, h, rgba8)
	if id == 0 {
		b.err = errors.New("metal: texture allocation failed")

		return 0
	}

	send(
		id,
		"replaceRegion:mipmapLevel:withBytes:bytesPerRow:",
		region{Width: w, Height: h, Depth: 1},
		0,
		&pixels[0],
		w*4,
	)

	return id
}

func (b *Backend) slot(id objc.ID, nearest bool) int {
	if id == 0 {
		return frame.BlankTexture
	}

	sampler := b.linear
	if nearest {
		sampler = b.nearest
	}

	b.textures = append(b.textures, texture{id, sampler})

	return len(b.textures) - 1
}

func (b *Backend) releaseTextures() {
	for _, t := range b.textures {
		send(t.id, "release")
	}

	b.textures = b.textures[:0]
	b.pageSlots = b.pageSlots[:0]
}

func (b *Backend) image(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32, alpha float32, flags int) {
	if !frame.VisibleImage(img, w, h, alpha) || !frame.TextureFits(img.W, img.H, b.maxTexDim) {
		return
	}

	uv, ok := frame.ImageSourceUV(img.W, img.H, src)
	if !ok {
		return
	}

	id := b.imageTexture(img)
	if id == 0 {
		return
	}

	slot := b.slot(id, flags&gpu.ImageNearest != 0)
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, [4]float32{1, 1, 1, alpha}, slot)
}

func (b *Backend) imageTexture(img *gpu.Pixmap) objc.ID {
	key := imageKey{img.Key, img.W, img.H, img.Format}
	if id, found := b.images.Get(key); found {
		return send(id, "retain")
	}

	id := b.upload(img.W, img.H, frame.PixmapRGBA(img))
	if id == 0 || img.Key == (gpu.PixmapKey{}) {
		return id
	}

	if old, evicted := b.images.Put(key, send(id, "retain")); evicted {
		send(old, "release")
	}

	return id
}

func (b *Backend) mesh(vertices []gpu.MeshVertex, indices []uint32, id *gpu.Texture, flags int, x, y float32) {
	if b.err != nil || len(vertices) == 0 || len(indices) < 3 {
		return
	}

	slot := frame.BlankTexture

	if id != nil {
		w, h, data, _, err := frame.MeshTexture(id, b.maxTexDim)
		if err != nil {
			b.err = fmt.Errorf("metal: %w", err)

			return
		}

		slot = b.slot(b.upload(w, h, frame.PremultiplyRGBA(data)), flags&gpu.MeshNearest != 0)
		if slot < 0 {
			return
		}
	}

	b.batch.Mesh(vertices, indices, slot, x, y)
}

func (b *Backend) clear(x, y, w, h int, color [4]float32) {
	if w <= 0 || h <= 0 {
		return
	}

	if color[3] != 1 || len(b.atlas.Pages) == 0 {
		b.batch.Clear(x, y, w, h, color)

		return
	}

	// A white atlas texel lets opaque backgrounds batch with adjacent glyphs.
	e, ok := b.atlas.Lookup(frame.GlyphKey{R: -1})
	if !ok {
		b.batch.Clear(x, y, w, h, color)

		return
	}

	slot := b.page(e.Page, b.atlas.Pages[e.Page])
	uv := b.atlas.UV(e)
	u, v := (uv[0]+uv[2])/2, (uv[1]+uv[3])/2
	b.batch.TexturedQuad(
		[4]float32{float32(x), float32(y), float32(w), float32(h)},
		[4]float32{u, v, u, v},
		color,
		slot,
	)
}

func (b *Backend) text(x, y float32, s string, size float32, color [4]float32) {
	if s == "" || size <= 0 || color[3] <= 0 {
		return
	}

	if len(b.atlas.Pages) == 0 {
		b.atlas.Add(frame.GlyphKey{R: -1}, []byte{255}, 1, 1)
	}

	if b.atlas.DrawGlyphs(&b.batch, x, y, s, size, color, b.page) {
		return
	}

	run, _ := b.batch.TextResources().PrepareText(b.batch.FontFamily(), b.batch.FontFlags(), size, s)
	_, w, h, ox, oy, ok := run.Mask()

	if !ok || !frame.TextureFits(w, h, b.maxTexDim) {
		return
	}

	slot := b.slot(b.upload(w, h, frame.TextRGBA(run)), true)
	if slot < 0 {
		return
	}

	x = float32(math.Floor(float64(x)+0.5)) - float32(ox)
	y = float32(math.Floor(float64(y)+0.5)) - float32(oy)
	b.batch.TextQuad([4]float32{x, y, float32(w), float32(h)}, color, slot)
}

func (b *Backend) page(i int, p *frame.AtlasPage) int {
	if i == len(b.pages) {
		id := b.upload(p.W, p.H, p.Pix)
		if id == 0 {
			return -1
		}

		b.pages = append(b.pages, id)

		p.ClearDirty()
	}

	if x, y, w, h, ok := p.DirtyRect(); ok {
		box := region{X: x, Y: y, Width: w, Height: h, Depth: 1}
		send(b.pages[i], "replaceRegion:mipmapLevel:withBytes:bytesPerRow:", box, 0, &p.Pix[(y*p.W+x)*4], p.W*4)
		p.ClearDirty()
	}

	if i == len(b.pageSlots) {
		b.pageSlots = append(b.pageSlots, b.slot(send(b.pages[i], "retain"), true))
	}

	return b.pageSlots[i]
}

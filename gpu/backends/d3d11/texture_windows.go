// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

type texture struct{ view, sampler *object }

type page struct {
	resource, view *object
	slot           int
}

type imageKey struct {
	key    gpu.PixmapKey
	w, h   int
	format gpu.PixmapFormat
}

func (b *Backend) upload(w, h int, pixels []byte) *object {
	if !frame.TextureFits(w, h, b.limit) || len(pixels) < w*h*4 {
		return nil
	}

	tex, view := b.sampled(w, h)
	if tex == nil {
		return nil
	}

	b.context.call(
		updateSubresource,
		uintptr(unsafe.Pointer(tex)),
		0,
		0,
		uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(w*4),
		0,
	)
	tex.release()

	return view
}

func (b *Backend) sampled(w, h int) (*object, *object) {
	d := surfaceDesc(w, h, rgba8)

	d.bind = 8

	tex := b.newTexture(d)

	if tex == nil {
		return nil, nil
	}

	var view *object

	hr := b.device.call(7, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&view)))

	if err := check("create shader resource view", hr); err != nil {
		tex.release()

		b.err = err

		return nil, nil
	}

	return tex, view
}

func (b *Backend) slot(view *object, nearest bool) int {
	if view == nil {
		return frame.BlankTexture
	}

	filter := b.linear
	if nearest {
		filter = b.nearest
	}

	b.textures = append(b.textures, texture{view, filter})

	return len(b.textures) - 1
}

func (b *Backend) releaseTextures() {
	for _, t := range b.textures {
		t.view.release()
	}

	b.textures = b.textures[:0]

	for i := range b.pages {
		b.pages[i].slot = -1
	}
}

func (b *Backend) releasePages() {
	for _, p := range b.pages {
		p.view.release()
		p.resource.release()
	}

	b.pages = nil
}

func (b *Backend) image(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32, alpha float32, flags int) {
	if !frame.VisibleImage(img, w, h, alpha) || !frame.TextureFits(img.W, img.H, b.limit) {
		return
	}

	uv, ok := frame.ImageSourceUV(img.W, img.H, src)
	if !ok {
		return
	}

	view := b.imageView(img)
	if view == nil {
		return
	}

	slot := b.slot(view, flags&gpu.ImageNearest != 0)
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, [4]float32{1, 1, 1, alpha}, slot)
}

func (b *Backend) imageView(img *gpu.Pixmap) *object {
	key := imageKey{img.Key, img.W, img.H, img.Format}
	if view, found := b.images.Get(key); found {
		view.call(1) // AddRef for this frame

		return view
	}

	view := b.upload(img.W, img.H, frame.PixmapRGBA(img))
	if view == nil || img.Key == (gpu.PixmapKey{}) {
		return view
	}

	view.call(1)

	if old, evicted := b.images.Put(key, view); evicted {
		old.release()
	}

	return view
}

func (b *Backend) mesh(vertices []gpu.MeshVertex, indices []uint32, id *gpu.Texture, flags int, x, y float32) {
	if b.err != nil || len(vertices) == 0 || len(indices) < 3 {
		return
	}

	slot := frame.BlankTexture

	if id != nil {
		w, h, data, _, err := frame.MeshTexture(id, b.limit)
		if err != nil {
			b.err = fmt.Errorf("d3d11: %w", err)

			return
		}

		slot = b.slot(b.upload(w, h, frame.PremultiplyRGBA(data)), flags&gpu.MeshNearest != 0)
	}

	b.batch.Mesh(vertices, indices, slot, x, y)
}

func (b *Backend) text(x, y float32, s string, size float32, color [4]float32) {
	if s == "" || size <= 0 || color[3] <= 0 {
		return
	}

	if b.atlas.DrawGlyphs(&b.batch, x, y, s, size, color, b.pageSlot) {
		return
	}

	run, _ := b.batch.TextResources().PrepareText(b.batch.FontFamily(), b.batch.FontFlags(), size, s)
	_, w, h, ox, oy, ok := run.Mask()

	if !ok || !frame.TextureFits(w, h, b.limit) {
		return
	}

	slot := b.slot(b.upload(w, h, frame.TextRGBA(run)), true)

	x = float32(math.Floor(float64(x)+0.5)) - float32(ox)
	y = float32(math.Floor(float64(y)+0.5)) - float32(oy)
	b.batch.TextQuad([4]float32{x, y, float32(w), float32(h)}, color, slot)
}

func (b *Backend) pageSlot(i int, p *frame.AtlasPage) int {
	if i == len(b.pages) {
		tex, view := b.sampled(p.W, p.H)
		if tex == nil {
			return -1
		}

		b.pages = append(b.pages, page{tex, view, -1})
	}

	entry := &b.pages[i]
	if entry.slot < 0 {
		entry.view.call(1)

		entry.slot = b.slot(entry.view, true)
	}

	return entry.slot
}

func (b *Backend) updatePages() {
	for i, entry := range b.pages {
		p := b.atlas.Pages[i]
		x, y, w, h, dirty := p.DirtyRect()

		if !dirty {
			continue
		}

		box := [6]uint32{frame.Uint32(x), frame.Uint32(y), 0, frame.Uint32(x + w), frame.Uint32(y + h), 1}
		data := &p.Pix[(y*p.W+x)*4]
		b.context.call(updateSubresource, uintptr(unsafe.Pointer(entry.resource)), 0, uintptr(unsafe.Pointer(&box)),
			uintptr(unsafe.Pointer(data)), uintptr(p.W*4), 0)
		p.ClearDirty()
	}
}

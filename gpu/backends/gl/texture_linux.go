//go:build linux && !js

// Texture slots, uploads and the image, mesh and text caches.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"fmt"
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/internal/frame"
)

type imageKey struct {
	key     uint64
	ptr     uintptr
	w, h    int
	format  gpu.PixmapFormat
	nearest bool
}

type imageEntry struct {
	tex      uint32
	slot     int
	volatile bool
}

type textKey struct {
	gen    uint
	family string
	flags  int
	size   float32
	text   string
}

type meshKey struct {
	id      int
	nearest bool
}

type meshEntry struct {
	tex  uint32
	slot int
	gen  uint32
}

// atlasPage is one uploaded glyph-atlas page and the generation it holds.
type atlasPage struct {
	tex  uint32
	slot int
	gen  uint32
}

type textEntry struct {
	tex  uint32
	slot int
	w, h int
	ox   int
	oy   int
}

// newTexture creates a texture with clamped, filtered sampling.
func (b *Backend) newTexture(nearest bool) uint32 {
	filter := int32(glLinear)
	if nearest {
		filter = glNearest
	}
	var t uint32
	b.gl.genTextures(1, &t)
	b.gl.bindTexture(glTexture2D, t)
	b.gl.texParameteri(glTexture2D, glTextureMinFilter, filter)
	b.gl.texParameteri(glTexture2D, glTextureMagFilter, filter)
	b.gl.texParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	b.gl.texParameteri(glTexture2D, glTextureWrapT, glClampToEdge)

	return t
}

// uploadError drains stale errors, runs up and reports a GL error it raised.
func (b *Backend) uploadError(what string, up func()) error {
	for i := 0; i < 4 && b.gl.getError() != glNoError; i++ {
		// stale errors would be blamed on this upload
	}
	up()
	if code := b.gl.getError(); code != glNoError {
		return fmt.Errorf("gl: %s: 0x%04X", what, code)
	}

	return nil
}

// uploadRGBA uploads top-down RGBA8 rows and keeps row 0 at v = 0.
func (b *Backend) uploadRGBA(tex uint32, data []byte, w, h int) error {
	if len(data) < w*h*4 || w <= 0 || h <= 0 {
		return fmt.Errorf("gl: texture data too short for %dx%d", w, h)
	}

	return b.uploadError("texImage2D", func() {
		b.gl.bindTexture(glTexture2D, tex)
		b.gl.texImage2D(glTexture2D, 0, glRGBA, int32(w), int32(h), 0,
			glRGBA, glUnsignedByte, data)
	})
}

// newUploaded creates a texture holding data, deleting it when the upload fails.
func (b *Backend) newUploaded(nearest bool, data []byte, w, h int) (uint32, error) {
	tex := b.newTexture(nearest)
	if err := b.uploadRGBA(tex, data, w, h); err != nil {
		b.gl.deleteTextures(1, &tex)

		return 0, err
	}

	return tex, nil
}

// addTexture records a texture and returns its draw slot.
func (b *Backend) addTexture(t uint32) int {
	if n := len(b.freeSlots); n > 0 {
		s := b.freeSlots[n-1]
		b.freeSlots = b.freeSlots[:n-1]
		b.textures[s] = t

		return s
	}
	b.textures = append(b.textures, t)

	return len(b.textures) - 1
}

// release keeps evicted textures alive until the current frame is flushed.
func (b *Backend) release(t uint32, slot int) {
	b.pending = append(b.pending, t)
	b.freeNext = append(b.freeNext, slot)
}

// deletePending frees the released textures once their frame is flushed.
func (b *Backend) deletePending() {
	for _, t := range b.pending {
		b.gl.deleteTextures(1, &t)
	}

	for _, s := range b.freeNext {
		b.textures[s] = 0
	}
	b.pending = b.pending[:0]
}

// drawImage uploads a pixmap by content key and draws its quad.
func (b *Backend) drawImage(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32,
	alpha float32, flags int,
) {
	if b.closed {
		return
	}
	if !frame.VisibleImage(img, w, h, alpha) {
		return
	}
	uv, ok := frame.ImageSourceUV(img.W, img.H, src)
	if !ok {
		return // empty or fully clipped source: the CPU path draws nothing
	}
	slot := b.imageSlot(img, flags)
	if slot < 0 {
		return
	}
	// straight white: the builder premultiplies once, as software does.
	c := [4]float32{1, 1, 1, alpha}
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, c, slot)
}

func (b *Backend) imageSlot(img *gpu.Pixmap, flags int) int {
	if img.W > b.maxTexDim || img.H > b.maxTexDim {
		return -1
	}
	volatile := img.Key == 0
	nearest := flags&gpu.ImageNearest != 0
	k := imageKey{w: img.W, h: img.H, format: img.Format, nearest: nearest}
	if volatile {
		k.ptr = frame.PixmapPtr(img)
	} else {
		k.key = img.Key
	}
	if e, ok := b.images.Get(k); ok {
		return b.cachedImage(e, img, volatile)
	}
	data := frame.PixmapRGBA(img)
	if data == nil {
		return -1
	}
	tex, err := b.newUploaded(nearest, data, img.W, img.H)
	if err != nil {
		return -1
	}
	e := &imageEntry{tex: tex, slot: b.addTexture(tex), volatile: volatile}
	if old, ok := b.images.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e.slot
}

func (b *Backend) cachedImage(e *imageEntry, img *gpu.Pixmap, volatile bool) int {
	if volatile {
		data := frame.PixmapRGBA(img)
		if data == nil {
			return -1
		}
		if err := b.uploadRGBA(e.tex, data, img.W, img.H); err != nil {
			// never draw the stale pixels of the previous upload
			b.uploadErr = err

			return -1
		}
	}

	return e.slot
}

// drawMesh draws an indexed mesh, uploading its gpu texture on first use
// and on every update generation.
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex int, flags int, ox, oy float32) {
	if b.closed || len(vtx) == 0 || len(idx) < 3 {
		return
	}
	slot := frame.BlankTexture
	if tex != 0 {
		if s := b.meshSlot(tex, flags); s >= 0 {
			slot = s
		}
	}
	b.batch.Mesh(vtx, idx, slot, ox, oy)
}

func (b *Backend) meshSlot(id, flags int) int {
	w, h, data, gen, ok := gpu.TextureData(id)
	if !ok || !frame.TextureFits(w, h, b.maxTexDim) {
		return -1
	}
	nearest := flags&gpu.MeshNearest != 0
	k := meshKey{id: id, nearest: nearest}
	if e, ok := b.meshes.Get(k); ok {
		if e.gen != gen {
			if b.uploadRGBA(e.tex, frame.PremultiplyRGBA(data), w, h) != nil {
				return -1
			}
			e.gen = gen
		}

		return e.slot
	}
	tex, err := b.newUploaded(nearest, frame.PremultiplyRGBA(data), w, h)
	if err != nil {
		return -1
	}
	e := &meshEntry{tex: tex, slot: b.addTexture(tex), gen: gen}
	if old, ok := b.meshes.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e.slot
}

// drawText draws a string from the per-glyph atlas, falling back to one
// whole-run mask texture when a glyph cannot be packed or the run cannot be
// split (underline).
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || text == "" {
		return
	}
	if !(rgba[3] > 0) || !(size > 0) || !b.textAvail {
		return
	}
	if b.drawGlyphs(x, y, text, size, rgba) {
		return
	}
	k := textKey{
		gen:    gpu.TextGeneration(),
		family: b.batch.FontFamily(),
		flags:  b.batch.FontFlags(),
		size:   size,
		text:   text,
	}
	e, _ := b.texts.Get(k)
	if e == nil {
		e = b.makeText(k)
		if e == nil {
			return
		}
	}
	// snap like the software pen so nearest sampling maps texels 1:1.
	qx := float32(math.Floor(float64(x)+0.5)) - float32(e.ox)
	qy := float32(math.Floor(float64(y)+0.5)) - float32(e.oy)
	b.batch.TextQuad([4]float32{qx, qy, float32(e.w), float32(e.h)}, rgba, e.slot)
}

// drawGlyphs draws one quad per glyph from the atlas; false means fall back.
func (b *Backend) drawGlyphs(x, y float32, text string, size float32, rgba [4]float32) bool {
	if b.atlas == nil {
		return false
	}
	if b.atlas.Stale() {
		b.resetAtlas()
	}

	return b.atlas.DrawGlyphs(&b.batch, x, y, text, size, rgba, b.ensureAtlasPage)
}

func (b *Backend) ensureAtlasPage(i int, p *frame.AtlasPage) int {
	for len(b.atlasPages) <= i {
		b.atlasPages = append(b.atlasPages, atlasPage{})
	}
	e := &b.atlasPages[i]
	if e.tex == 0 {
		tex, err := b.newUploaded(true, p.Pix, p.W, p.H)
		if err != nil {
			return -1
		}
		e.tex = tex
		e.slot = b.addTexture(tex)
		e.gen = p.Gen
		p.ClearDirty()

		return e.slot
	}
	if e.gen != p.Gen {
		if x, y, w, h, ok := p.DirtyRect(); ok {
			if b.uploadSubRGBA(e.tex, x, y, w, h, p.Pix, p.W*4) != nil {
				return -1
			}
		}
		e.gen = p.Gen
		p.ClearDirty()
	}

	return e.slot
}

// uploadSubRGBA replaces a rectangle of top-down RGBA8 rows.
func (b *Backend) uploadSubRGBA(tex uint32, x, y, w, h int, pix []byte, pitch int) error {
	if w <= 0 || h <= 0 || pitch < w*4 || len(pix) < (y+h)*pitch {
		return fmt.Errorf("gl: bad sub-texture rect %dx%d", w, h)
	}

	rect := make([]byte, w*h*4)
	for row := range h {
		copy(rect[row*w*4:(row+1)*w*4], pix[(y+row)*pitch+x*4:(y+row)*pitch+x*4+w*4])
	}

	return b.uploadError("texSubImage2D", func() {
		b.gl.bindTexture(glTexture2D, tex)
		b.gl.texSubImage2D(glTexture2D, 0, int32(x), int32(y), int32(w), int32(h),
			glRGBA, glUnsignedByte, rect)
	})
}

// resetAtlas drops the pages after the frame that may still draw them.
func (b *Backend) resetAtlas() {
	for _, e := range b.atlasPages {
		if e.tex != 0 {
			b.release(e.tex, e.slot)
		}
	}
	b.atlasPages = nil
	b.atlas.Reset()
}

// makeText rasterizes one string with gpu.PrepareText and uploads its mask.
func (b *Backend) makeText(k textKey) *textEntry {
	run, _ := gpu.PrepareText(k.family, k.flags, k.size, k.text)
	_, w, h, ox, oy, ok := run.Mask()
	if !ok || !frame.TextureFits(w, h, b.maxTexDim) {
		return nil
	}
	tex, err := b.newUploaded(true, frame.TextRGBA(run), w, h)
	if err != nil {
		return nil
	}
	e := &textEntry{tex: tex, slot: b.addTexture(tex), w: w, h: h, ox: ox, oy: oy}
	if old, ok := b.texts.Put(k, e); ok {
		b.release(old.tex, old.slot)
	}

	return e
}

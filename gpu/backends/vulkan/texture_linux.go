//go:build linux && !js

// Textures, uploads and the image, mesh, text and glyph caches.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/internal/frame"
)

// texture is one sampled image plus its descriptor set.
type texture struct {
	image     uint64
	mem       uint64
	view      uint64
	set       uint64
	pool      *descriptorPool
	w, h      int
	layout    uint32
	dirty     []byte
	dirtyRect [4]int // pending upload rect x, y, w, h; zero means full
}

// textKey identifies one cached glyph run.
type textKey struct {
	gen    uint
	family string
	flags  int
	size   float32
	text   string
}

// textEntry is an uploaded glyph mask and its quad layout.
type textEntry struct {
	slot   int
	w, h   int
	ox, oy int
}

// imageKey identifies a cached pixmap: content key, or slice identity for
// uncached (volatile) pixmaps.
type imageKey struct {
	key     uint64
	ptr     uintptr
	w, h    int
	format  gpu.PixmapFormat
	nearest bool
}

// meshKey identifies a cached gpu texture at one sampling mode.
type meshKey struct {
	id      int
	nearest bool
}

// entry is a cached texture's draw slot and the generation it was built from.
type entry struct {
	slot int
	gen  uint32
}

// vkAtlasPage is one uploaded glyph-atlas page and its generation.
type vkAtlasPage struct {
	tex  *texture
	slot int
	gen  uint32
}

// newTexture creates a sampled image, its view and descriptor set.
func (b *Backend) newTexture(w, h int, nearest bool) (t *texture, err error) {
	return b.makeTexture(w, h, nearest, 0)
}

func (b *Backend) makeTexture(w, h int, nearest bool, usage uint32) (t *texture, err error) {
	if !frame.TextureFits(w, h, b.maxTexDim) {
		return nil, fmt.Errorf("vulkan: unsupported texture size %dx%d", w, h)
	}
	a := b.api
	t = &texture{w: w, h: h, layout: vkImageLayoutUndefined}
	defer func(t *texture) {
		if err != nil {
			b.destroyTexture(t)
		}
	}(t)

	img := imageCreateInfo{
		SType:         stImageCreateInfo,
		ImageType:     vkImageType2D,
		Format:        vkFormatRGBA8UNorm,
		Extent:        extent3D{uint32(w), uint32(h), 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vkSampleCount1,
		Tiling:        vkImageTilingOptimal,
		Usage:         vkImageUsageSampled | vkImageUsageTransferDst | usage,
		SharingMode:   vkSharingModeExclusive,
		InitialLayout: vkImageLayoutUndefined,
	}
	if res := a.createImage(b.dev, &img, nil, &t.image); res != 0 {
		return nil, fmt.Errorf("vulkan: texture image: %d", res)
	}

	var req memoryRequirements
	a.imageMemoryReqs(b.dev, t.image, &req)
	idx, err := b.memoryType(req.MemoryTypeBits, vkMemoryPropertyDeviceLocal)
	if err != nil {
		return nil, err
	}
	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &t.mem); res != 0 {
		return nil, fmt.Errorf("vulkan: texture memory: %d", res)
	}
	if res := a.bindImageMemory(b.dev, t.image, t.mem, 0); res != 0 {
		return nil, fmt.Errorf("vulkan: bind texture memory: %d", res)
	}

	view := imageViewCreateInfo{
		SType:    stImageViewCreateInfo,
		Image:    t.image,
		ViewType: vkImageViewType2D,
		Format:   vkFormatRGBA8UNorm,
		SubresourceRange: imageSubresourceRange{
			AspectMask: vkImageAspectColor, LevelCount: 1, LayerCount: 1,
		},
	}
	if res := a.createImageView(b.dev, &view, nil, &t.view); res != 0 {
		return nil, fmt.Errorf("vulkan: texture view: %d", res)
	}

	samp := b.samplers[0]
	if !nearest {
		samp = b.samplers[1]
	}
	if err := b.allocateTextureSet(t); err != nil {
		return nil, err
	}

	info := descriptorImageInfo{
		Sampler: samp, ImageView: t.view, ImageLayout: vkImageLayoutShaderReadOnly,
	}
	write := writeDescriptorSet{
		SType:           stWriteDescriptorSet,
		DstSet:          t.set,
		DstBinding:      0,
		DescriptorCount: 1,
		DescriptorType:  vkDescriptorTypeCombinedImageSampler,
		PImageInfo:      &info,
	}
	a.updateDescSets(b.dev, 1, &write, 0, nil)

	return t, nil
}

func (b *Backend) allocateTextureSet(t *texture) error {
	pool, err := b.texturePool()
	if err != nil {
		return err
	}
	layout := b.descLayout
	ds := descriptorSetAllocateInfo{
		SType:              stDescriptorSetAllocateInfo,
		DescriptorPool:     pool.handle,
		DescriptorSetCount: 1,
		PSetLayouts:        &layout,
	}
	if res := b.api.allocateDescSets(b.dev, &ds, &t.set); res != 0 {
		return fmt.Errorf("vulkan: descriptor set: %d", res)
	}
	t.pool = pool
	pool.live++

	return nil
}

// destroyTexture releases a cached texture; its slot can be reused.
func (b *Backend) destroyTexture(t *texture) {
	a := b.api
	if t.pool != nil {
		a.freeDescSets(b.dev, t.pool.handle, 1, &t.set)
		t.pool.live--
	}
	if t.view != 0 {
		a.destroyImageView(b.dev, t.view, nil)
	}
	if t.image != 0 {
		a.destroyImage(b.dev, t.image, nil)
	}
	if t.mem != 0 {
		a.freeMemory(b.dev, t.mem, nil)
	}
}

// markDirty borrows owned upload bytes or an atlas page through EndFrame.
func (b *Backend) markDirty(t *texture, data []byte) {
	if len(data) < t.w*t.h*4 {
		return
	}
	t.dirty = data[:t.w*t.h*4]
	t.dirtyRect = [4]int{}
}

// markDirtyRect queues one tightly packed rectangle for upload.
func (b *Backend) markDirtyRect(t *texture, x, y, w, h int, pix []byte, pitch int) {
	if w <= 0 || h <= 0 || pitch < w*4 || len(pix) < (y+h)*pitch {
		return
	}
	if x < 0 || y < 0 || x+w > t.w || y+h > t.h {
		return
	}

	if t.dirtyRect[2] == 0 && len(t.dirty) > 0 {
		return // The queued full atlas page already includes this edit.
	}

	t.dirty = t.dirty[:0]
	for row := range h {
		t.dirty = append(t.dirty, pix[(y+row)*pitch+x*4:(y+row)*pitch+x*4+w*4]...)
	}
	t.dirtyRect = [4]int{x, y, w, h}
}

// recordUploads copies every dirty texture through one pre-sized staging
// buffer, transitioning each image to shader-read layout. The buffer is
// sized before recording: freeing it mid-record would dangle the copies.
func (b *Backend) recordUploads() {
	a := b.api
	all := make([]*texture, 0, len(b.textures)+1)
	if b.blank != nil {
		all = append(all, b.blank)
	}
	all = append(all, b.textures...)
	type upload struct {
		t   *texture
		off int
	}
	var jobs []upload
	total := 0

	for _, t := range all {
		if t == nil || len(t.dirty) == 0 {
			continue
		}
		jobs = append(jobs, upload{t, total})
		total += len(t.dirty)
	}
	if total == 0 {
		return
	}
	if err := b.ensureStaging(total); err != nil {
		b.err = err

		return
	}

	staged := unsafe.Slice((*byte)(b.stagingPtr), b.stagingCap)
	for _, j := range jobs {
		copy(staged[j.off:], j.t.dirty)
	}

	for _, j := range jobs {
		t := j.t
		barrier := b.imageBarrier(t.image, t.layout, vkImageLayoutTransferDst)
		a.cmdPipelineBarrier(b.cmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands,
			0, 0, nil, 0, nil, 1, &barrier)
		r := t.dirtyRect
		if r[2] <= 0 || r[3] <= 0 {
			r = [4]int{0, 0, t.w, t.h}
		}
		region := bufferImageCopy{
			SType:            stBufferImageCopy2,
			BufferOffset:     uint64(j.off),
			ImageSubresource: imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1},
			ImageOffset:      offset3D{X: int32(r[0]), Y: int32(r[1])},
			ImageExtent:      extent3D{uint32(r[2]), uint32(r[3]), 1},
		}
		copyInfo := copyBufferToImageInfo2{
			SType:          stCopyBufferToImageInfo2,
			SrcBuffer:      b.staging,
			DstImage:       t.image,
			DstImageLayout: vkImageLayoutTransferDst,
			RegionCount:    1,
			PRegions:       &region,
		}
		a.cmdCopyBufferToImage2(b.cmd, &copyInfo)
		barrier = b.imageBarrier(t.image, vkImageLayoutTransferDst, vkImageLayoutShaderReadOnly)
		a.cmdPipelineBarrier(b.cmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands,
			0, 0, nil, 0, nil, 1, &barrier)
		t.layout = vkImageLayoutShaderReadOnly
		t.dirty = nil
	}
}

// ensureStaging grows the mapped staging buffer to at least size bytes.
func (b *Backend) ensureStaging(size int) error {
	if size <= b.stagingCap {
		return nil
	}
	a := b.api
	if b.staging != 0 {
		a.destroyBuffer(b.dev, b.staging, nil)
		b.staging = 0
	}
	if b.stagingMem != 0 {
		if b.stagingPtr != nil {
			a.unmapMemory(b.dev, b.stagingMem)
			b.stagingPtr = nil
		}
		a.freeMemory(b.dev, b.stagingMem, nil)
		b.stagingMem = 0
	}
	buf := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        uint64(size),
		Usage:       vkBufferUsageTransferSrc,
		SharingMode: vkSharingModeExclusive,
	}
	if res := a.createBuffer(b.dev, &buf, nil, &b.staging); res != 0 {
		return fmt.Errorf("vulkan: staging buffer: %d", res)
	}
	var req memoryRequirements
	a.bufferMemoryReqs(b.dev, b.staging, &req)
	idx, err := b.memoryType(req.MemoryTypeBits,
		vkMemoryPropertyHostVisible|vkMemoryPropertyHostCoherent)
	if err != nil {
		return err
	}
	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &b.stagingMem); res != 0 {
		return fmt.Errorf("vulkan: staging memory: %d", res)
	}
	if res := a.bindBufferMemory(b.dev, b.staging, b.stagingMem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind staging memory: %d", res)
	}
	if res := a.mapMemory(b.dev, b.stagingMem, 0, ^uint64(0), 0, &b.stagingPtr); res != 0 {
		return fmt.Errorf("vulkan: map staging memory: %d", res)
	}
	b.stagingCap = int(req.Size)

	return nil
}

// imageBarrier builds a layout transition with the coarse all-commands scope.
func (b *Backend) imageBarrier(image uint64, from, to uint32) imageMemoryBarrier {
	return imageMemoryBarrier{
		SType:         stImageMemoryBarrier,
		SrcAccessMask: vkAccessMemoryWrite,
		DstAccessMask: vkAccessMemoryRead | vkAccessMemoryWrite,
		OldLayout:     from,
		NewLayout:     to,
		Image:         image,
		SubresourceRange: imageSubresourceRange{
			AspectMask: vkImageAspectColor, LevelCount: 1, LayerCount: 1,
		},
	}
}

// drawImage uploads a pixmap by content key and draws its quad.
func (b *Backend) drawImage(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32,
	alpha float32, flags int,
) {
	if b.closed || b.err != nil {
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
	c := [4]float32{1, 1, 1, alpha}
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, c, slot)
}

// drawMesh draws an indexed mesh, uploading its gpu texture on first use
// and on every update generation.
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex int, flags int, ox, oy float32) {
	if b.closed || b.err != nil || len(vtx) == 0 || len(idx) < 3 {
		return
	}
	slot := frame.BlankTexture
	if tex != 0 {
		slot = b.meshSlot(tex, flags)
		if slot < 0 {
			return
		}
	}
	b.batch.Mesh(vtx, idx, slot, ox, oy)
}

func (b *Backend) meshSlot(id, flags int) int {
	w, h, data, gen, err := frame.MeshTexture(id, b.maxTexDim)
	if err != nil {
		b.err = fmt.Errorf("vulkan: %w", err)

		return -1
	}
	nearest := flags&gpu.MeshNearest != 0
	k := meshKey{id: id, nearest: nearest}
	if e, ok := b.meshes.Get(k); ok && e.gen == gen {
		return e.slot
	}
	t, err := b.newTexture(w, h, nearest)
	if err != nil {
		b.err = err

		return -1
	}
	b.markDirty(t, frame.PremultiplyRGBA(data))
	e := &entry{slot: b.addTexture(t), gen: gen}
	if old, ok := b.meshes.Put(k, e); ok {
		b.retire(old.slot)
	}

	return e.slot
}

// drawText draws a string from the per-glyph atlas, falling back to one
// whole-run mask texture when a glyph cannot be packed or the run cannot be
// split (underline).
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || b.err != nil || text == "" {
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
		b.atlasPages = append(b.atlasPages, vkAtlasPage{slot: -1})
	}
	e := &b.atlasPages[i]
	if e.tex == nil {
		t, err := b.newTexture(p.W, p.H, true)
		if err != nil {
			return -1
		}
		e.tex = t
		e.slot = b.addTexture(t)
		e.gen = 0
	}
	if e.gen != p.Gen {
		x, y, w, h, ok := p.DirtyRect()
		if e.gen != 0 && ok {
			b.markDirtyRect(e.tex, x, y, w, h, p.Pix, p.W*4)
		} else {
			b.markDirty(e.tex, p.Pix)
		}
		e.gen = p.Gen
	}

	return e.slot
}

// resetAtlas retires the pages after the frame that may still draw them.
func (b *Backend) resetAtlas() {
	for _, e := range b.atlasPages {
		if e.tex != nil {
			b.retire(e.slot)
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
	tex, err := b.newTexture(w, h, true)
	if err != nil {
		return nil
	}
	b.markDirty(tex, frame.TextRGBA(run))
	e := &textEntry{slot: b.addTexture(tex), w: w, h: h, ox: ox, oy: oy}
	if old, ok := b.texts.Put(k, e); ok {
		b.retire(old.slot)
	}

	return e
}

// retired is a texture evicted mid-frame: it stays addressable until the
// frame's draws finish, then the slot is cleared and the texture released.
type retired struct {
	slot int
	tex  *texture
}

// retire schedules a texture for release after the in-flight frame. The slot
// is not reused until beginFrame, so earlier draws still see the texture.
func (b *Backend) retire(slot int) {
	if slot < 0 || slot >= len(b.textures) {
		return
	}
	if t := b.textures[slot]; t != nil {
		b.pending = append(b.pending, retired{slot, t})
		b.slotsDirty = true
	}
}

// compactTextures drops the slots retired last frame and remaps the caches,
// so the slot array stays proportional to the live textures.
func (b *Backend) compactTextures() {
	b.slotsDirty = false
	next := make([]*texture, 0, len(b.textures))

	remap := make([]int, len(b.textures))
	for i, t := range b.textures {
		if t == nil {
			remap[i] = -1
			continue
		}
		remap[i] = len(next)
		next = append(next, t)
	}
	b.images.Each(func(k imageKey, e *entry) {
		if remap[e.slot] < 0 {
			b.images.Delete(k)

			return
		}
		e.slot = remap[e.slot]
	})
	b.texts.Each(func(_ textKey, e *textEntry) {
		if remap[e.slot] >= 0 {
			e.slot = remap[e.slot]
		}
	})
	b.meshes.Each(func(_ meshKey, e *entry) {
		if remap[e.slot] >= 0 {
			e.slot = remap[e.slot]
		}
	})

	for i := range b.atlasPages {
		if s := b.atlasPages[i].slot; s >= 0 && s < len(remap) && remap[s] >= 0 {
			b.atlasPages[i].slot = remap[s]
		}
	}
	b.textures = next
}

// imageSlot returns the cached draw slot of a pixmap, uploading it when
// new or volatile.
func (b *Backend) imageSlot(img *gpu.Pixmap, flags int) int {
	if !frame.TextureFits(img.W, img.H, b.maxTexDim) {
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
		t := b.textures[e.slot]
		if t != nil && volatile {
			if data := frame.PixmapRGBA(img); data != nil {
				b.markDirty(t, data)
			}
		}

		return e.slot
	}
	data := frame.PixmapRGBA(img)
	if data == nil {
		return -1
	}
	t, err := b.newTexture(img.W, img.H, nearest)
	if err != nil {
		return -1
	}
	b.markDirty(t, data)
	e := &entry{slot: b.addTexture(t)}
	if old, ok := b.images.Put(k, e); ok {
		b.retire(old.slot)
	}

	return e.slot
}

// addTexture records a texture and returns its draw slot. Retired slots are
// compacted at the next beginFrame, never reused within a frame.
func (b *Backend) addTexture(t *texture) int {
	b.textures = append(b.textures, t)

	return len(b.textures) - 1
}

// destroyTextures frees every cached texture and the blank one.
func (b *Backend) destroyTextures() {
	for _, t := range b.textures {
		if t != nil {
			b.destroyTexture(t)
		}
	}
	if b.blank != nil {
		b.destroyTexture(b.blank)
		b.blank = nil
	}

	for _, pool := range b.descPools {
		b.api.destroyDescPool(b.dev, pool.handle, nil)
	}
	b.descPools = nil
}

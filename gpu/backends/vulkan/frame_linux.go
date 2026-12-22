//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Frame recording, the offscreen target, vertex buffer and readback.

package vulkan

import (
	"fmt"
	"os"
	"time"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// beginFrame sizes the target and starts the frame builder.
func (b *Backend) beginFrame(w, h int) {
	if b.closed || w <= 0 || h <= 0 {
		return
	}

	if b.atlas != nil && b.atlas.Stale(b.batch.TextResources()) {
		b.resetAtlas()
	}

	b.batch.Begin(w, h)

	b.frameOpen = true
	if b.slotsDirty {
		b.compactTextures()
	}

	if d := b.dmaTarget(); d != nil {
		if d.w != w || d.h != h {
			b.err = fmt.Errorf("%w: frame %dx%d, image %dx%d", ErrDmabufSize, w, h, d.w, d.h)

			return
		}

		b.destroyTarget()

		b.fw, b.fh = w, h

		return
	}

	if err := b.resize(w, h); err != nil {
		b.err = err

		return
	}
}

func (b *Backend) endFrame() error {
	if !b.frameOpen {
		return b.Err()
	}

	b.frameOpen = false

	defer b.targets.End()

	if b.closed || b.err != nil {
		return b.Err()
	}

	data, draws := b.batch.Data(), b.batch.Draws()
	if err := b.uploadVertices(data); err != nil {
		b.err = err

		return b.Err()
	}

	if !b.beginCommands() {
		return b.Err()
	}

	b.recordUploads()

	if b.err != nil {
		return b.Err()
	}

	if b.atlas != nil { // NoText leaves no atlas to clear
		for _, p := range b.atlas.Pages {
			p.ClearDirty()
		}
	}

	b.recordPass(len(data) > 0, draws)
	b.submitFrame()

	b.dma.last = b.dma.sel

	return b.Err()
}

func (b *Backend) recordPass(hasVertices bool, draws []frame.Draw) {
	pass, fbuf, dma := b.renderPass, b.fb, b.dmaTarget()
	load, retained := b.loadPass, &b.retained

	if dma != nil {
		pass, fbuf = b.dma.pass, dma.fb
		load, retained = b.dma.loadPass, &dma.retained
	}

	damage := [4]int{0, 0, b.fw, b.fh}

	if *retained {
		pass = load
		damage = drawBounds(draws, damage)
	}

	*retained = true

	initial := clearValue{Color: clearColorValue{Float32: [4]float32{0, 0, 0, 0}}}
	rp := renderPassBeginInfo{
		SType:       stRenderPassBeginInfo,
		RenderPass:  pass,
		Framebuffer: fbuf,
		RenderArea: rect2D{
			Offset: offset2D{frame.Int32(damage[0]), frame.Int32(damage[1])},
			Extent: extent2D{frame.Uint32(damage[2]), frame.Uint32(damage[3])},
		},
		ClearValueCount: 1,
		PClearValues:    &initial,
	}
	b.api.cmdBeginRenderPass(b.cmd, &rp, 0)
	b.api.cmdBindPipeline(b.cmd, vkPipelineBindPointGraphics, b.pipeline)

	vp := viewport{Width: float32(b.fw), Height: float32(b.fh), MaxDepth: 1}
	b.api.cmdSetViewport(b.cmd, 0, 1, &vp)

	if hasVertices && len(draws) > 0 {
		off := uint64(0)
		b.api.cmdBindVertexBuffers(b.cmd, 0, 1, &b.vbo, &off)

		size := [2]float32{float32(b.fw), float32(b.fh)}
		b.api.cmdPushConstants(b.cmd, b.layout, vkShaderStageVertex, 0, pushBytes,
			unsafe.Pointer(&size[0]))
	}

	b.recordDraws(draws)
	b.api.cmdEndRenderPass(b.cmd)

	if dma == nil {
		b.recordReadback(damage)
	}
}

func containsRect(bounds, r [4]int) bool {
	if r[2] <= 0 || r[3] <= 0 || r[0] < bounds[0] || r[1] < bounds[1] {
		return false
	}

	return r[0] <= bounds[0]+bounds[2]-r[2] && r[1] <= bounds[1]+bounds[3]-r[3]
}

// A scissor bounds writes but never guarantees full coverage.
func drawBounds(draws []frame.Draw, full [4]int) [4]int {
	if len(draws) == 0 {
		return full
	}

	x, y, right, bottom := full[2], full[3], 0, 0

	for _, d := range draws {
		s := d.Scissor
		if s == full || !containsRect(full, s) {
			return full
		}

		x, y = min(x, s[0]), min(y, s[1])
		right, bottom = max(right, s[0]+s[2]), max(bottom, s[1]+s[3])
	}

	return [4]int{x, y, right - x, bottom - y}
}

func (b *Backend) recordDraws(draws []frame.Draw) {
	full := rect2D{Extent: extent2D{frame.Uint32(b.fw), frame.Uint32(b.fh)}}
	b.api.cmdSetScissor(b.cmd, 0, 1, &full)

	// Draws are grouped by (texture, scissor): a bind or scissor only when
	// the state actually changes, and contiguous ranges merge into one draw.
	curScissor := [4]int{}
	bindKey := -2
	runFirst, runCount, runKey := 0, 0, -2
	flush := func() {
		if runCount > 0 {
			b.api.cmdDraw(b.cmd, frame.Uint32(runCount), 1, frame.Uint32(runFirst), 0)

			runFirst, runCount, runKey = 0, 0, -2
		}
	}

	for _, d := range draws {
		if d.Kind == frame.DrawClear {
			flush()
			b.setScissor(d.Scissor)
			b.recordClear(d)

			curScissor = d.Scissor
			bindKey = -2

			continue
		}

		if d.Scissor != curScissor {
			flush()
			b.setScissor(d.Scissor)

			curScissor = d.Scissor
		}

		tex, key := b.drawTexture(d.Texture)
		if key != bindKey {
			flush()
			b.api.cmdBindDescriptorSets(b.cmd, vkPipelineBindPointGraphics, b.layout, 0, 1, &tex.set, 0, nil)

			bindKey = key
		}

		if d.Kind == frame.DrawLCD {
			flush()
			b.drawLCD(d)

			continue
		}

		if runCount > 0 && key == runKey && d.First == runFirst+runCount {
			runCount += d.Count

			continue
		}

		flush()

		runFirst, runCount, runKey = d.First, d.Count, key
	}

	flush()
}

func (b *Backend) drawTexture(slot int) (*texture, int) {
	if slot <= frame.TargetSlot {
		return frame.Sample[*surface](&b.targets, slot).tex, slot
	}

	if slot >= 0 && slot < len(b.textures) && b.textures[slot] != nil {
		return b.textures[slot], slot
	}

	return b.blank, frame.BlankTexture
}

func (b *Backend) drawLCD(d frame.Draw) {
	b.api.cmdBindPipeline(b.cmd, vkPipelineBindPointGraphics, b.lcdPipeline)
	b.api.cmdSetBlendConstants(b.cmd, &d.Color)
	b.api.cmdDraw(b.cmd, frame.Uint32(d.Count), 1, frame.Uint32(d.First), 0)
	b.api.cmdBindPipeline(b.cmd, vkPipelineBindPointGraphics, b.pipeline)
}

func (b *Backend) beginCommands() bool {
	if res := b.api.resetCommandBuffer(b.cmd, 0); res != 0 {
		b.err = fmt.Errorf("vulkan: reset command buffer: %d", res)

		return false
	}

	begin := commandBufferBeginInfo{SType: stCommandBufferBeginInfo, Flags: vkCommandBufferOneTime}
	if res := b.api.beginCommandBuffer(b.cmd, &begin); res != 0 {
		b.err = fmt.Errorf("vulkan: begin command buffer: %d", res)

		return false
	}

	return true
}

func (b *Backend) submitCommands() {
	if res := b.api.endCommandBuffer(b.cmd); res != 0 {
		b.err = fmt.Errorf("vulkan: end command buffer: %d", res)

		return
	}

	cmd := b.cmd
	submit := submitInfo{
		SType:              stSubmitInfo,
		CommandBufferCount: 1,
		PCommandBuffers:    &cmd,
	}

	if res := b.api.queueSubmit(b.queue, 1, &submit, b.fence); res != 0 {
		b.err = fmt.Errorf("vulkan: queue submit: %d", res)

		return
	}

	if res := b.api.waitForFences(b.dev, 1, &b.fence, 1, uint64(fenceTimeout)); res != 0 {
		b.api.deviceWaitIdle(b.dev)

		b.err = fmt.Errorf("vulkan: wait for fence: %d", res)

		return
	}

	if res := b.api.resetFences(b.dev, 1, &b.fence); res != 0 {
		b.err = fmt.Errorf("vulkan: reset fence: %d", res)
	}
}

func (b *Backend) submitFrame() {
	b.submitCommands()

	if b.err != nil {
		return
	}

	for _, r := range b.pending {
		if r.slot >= 0 && r.slot < len(b.textures) && b.textures[r.slot] == r.tex {
			b.textures[r.slot] = nil
		}

		b.destroyTexture(r.tex)
	}

	clear(b.pending)

	b.pending = b.pending[:0]
}

// recordReadback copies the target into the host-visible readback buffer.
func (b *Backend) recordReadback(d [4]int) {
	region := bufferImageCopy{
		SType:            stBufferImageCopy2,
		BufferOffset:     deviceSize(d[1]*b.fw+d[0]) * 4,
		BufferRowLength:  frame.Uint32(b.fw),
		ImageOffset:      offset3D{X: frame.Int32(d[0]), Y: frame.Int32(d[1])},
		ImageSubresource: imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1},
		ImageExtent:      extent3D{frame.Uint32(d[2]), frame.Uint32(d[3]), 1},
	}
	copyInfo := copyImageToBufferInfo2{
		SType:          stCopyImageToBufferInfo2,
		SrcImage:       b.image,
		SrcImageLayout: vkImageLayoutTransferSrc,
		DstBuffer:      b.readBuf,
		RegionCount:    1,
		PRegions:       &region,
	}
	b.api.cmdCopyImageToBuffer2(b.cmd, &copyInfo)
}

// setScissor applies a draw's clip; w/h <= 0 is the whole target.
func (b *Backend) setScissor(s [4]int) {
	r := rect2D{Extent: extent2D{frame.Uint32(b.fw), frame.Uint32(b.fh)}}
	if s[2] > 0 && s[3] > 0 {
		r = rect2D{
			Offset: offset2D{X: frame.Int32(s[0]), Y: frame.Int32(s[1])},
			Extent: extent2D{frame.Uint32(s[2]), frame.Uint32(s[3])},
		}
	}

	b.api.cmdSetScissor(b.cmd, 0, 1, &r)
}

// recordClear records one replace-style rectangle clear.
func (b *Backend) recordClear(d frame.Draw) {
	att := clearAttachment{
		AspectMask: vkImageAspectColor,
		ClearValue: clearValue{Color: clearColorValue{
			Float32: [4]float32{d.Color[0], d.Color[1], d.Color[2], d.Color[3]},
		}},
	}
	rect := clearRect{
		Rect: rect2D{
			Offset: offset2D{X: frame.Int32(d.Scissor[0]), Y: frame.Int32(d.Scissor[1])},
			Extent: extent2D{frame.Uint32(d.Scissor[2]), frame.Uint32(d.Scissor[3])},
		},
		LayerCount: 1,
	}
	b.api.cmdClearAttachments(b.cmd, 1, &att, 1, &rect)
}

// resize recreates the target image, view, framebuffer and readback buffer.
func (b *Backend) resize(w, h int) error {
	if !frame.TextureFits(w, h, b.maxTexDim) {
		return fmt.Errorf("vulkan: unsupported target size %dx%d", w, h)
	}

	if b.image != 0 && b.fw == w && b.fh == h {
		return nil
	}

	b.destroyTarget()

	a := b.api
	img := colorImageInfo(w, h, b.targetFmt, vkImageUsageColorAttachment|vkImageUsageTransferSrc)

	if res := a.createImage(b.dev, &img, nil, &b.image); res != 0 {
		return fmt.Errorf("vulkan: target image: %d", res)
	}

	var req memoryRequirements

	a.imageMemoryReqs(b.dev, b.image, &req)

	idx, err := b.memoryType(req.MemoryTypeBits, vkMemoryPropertyDeviceLocal)
	if err != nil {
		return err
	}

	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &b.imageMem); res != 0 {
		return fmt.Errorf("vulkan: target memory: %d", res)
	}

	if res := a.bindImageMemory(b.dev, b.image, b.imageMem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind target memory: %d", res)
	}

	view := colorViewInfo(b.image, b.targetFmt)
	if res := a.createImageView(b.dev, &view, nil, &b.imageView); res != 0 {
		return fmt.Errorf("vulkan: target view: %d", res)
	}

	fb := framebufferCreateInfo{
		SType:           stFramebufferCreateInfo,
		RenderPass:      b.renderPass,
		AttachmentCount: 1,
		PAttachments:    &b.imageView,
		Width:           frame.Uint32(w),
		Height:          frame.Uint32(h),
		Layers:          1,
	}
	if res := a.createFramebuffer(b.dev, &fb, nil, &b.fb); res != 0 {
		return fmt.Errorf("vulkan: framebuffer: %d", res)
	}

	if err := b.createReadback(w, h); err != nil {
		return err
	}

	b.fw, b.fh = w, h

	return nil
}

func colorImageInfo(w, h int, format, usage uint32) imageCreateInfo {
	return imageCreateInfo{
		SType:         stImageCreateInfo,
		ImageType:     vkImageType2D,
		Format:        format,
		Extent:        extent3D{frame.Uint32(w), frame.Uint32(h), 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vkSampleCount1,
		Tiling:        vkImageTilingOptimal,
		Usage:         usage,
		SharingMode:   vkSharingModeExclusive,
		InitialLayout: vkImageLayoutUndefined,
	}
}

func colorViewInfo(image uint64, format uint32) imageViewCreateInfo {
	return imageViewCreateInfo{
		SType:    stImageViewCreateInfo,
		Image:    image,
		ViewType: vkImageViewType2D,
		Format:   format,
		SubresourceRange: imageSubresourceRange{
			AspectMask: vkImageAspectColor, LevelCount: 1, LayerCount: 1,
		},
	}
}

func deviceSize(n int) uint64 {
	if n < 0 {
		panic("vulkan: negative buffer size or offset")
	}

	return uint64(n)
}

// createReadback allocates and maps the host-visible copy destination.
func (b *Backend) createReadback(w, h int) error {
	a := b.api
	buf := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        deviceSize(w) * deviceSize(h) * 4,
		Usage:       vkBufferUsageTransferDst,
		SharingMode: vkSharingModeExclusive,
	}

	if res := a.createBuffer(b.dev, &buf, nil, &b.readBuf); res != 0 {
		return fmt.Errorf("vulkan: readback buffer: %d", res)
	}

	var req memoryRequirements

	a.bufferMemoryReqs(b.dev, b.readBuf, &req)

	idx, err := b.memoryType(req.MemoryTypeBits,
		vkMemoryPropertyHostVisible|vkMemoryPropertyHostCoherent)
	if err != nil {
		return err
	}

	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &b.readMem); res != 0 {
		return fmt.Errorf("vulkan: readback memory: %d", res)
	}

	if res := a.bindBufferMemory(b.dev, b.readBuf, b.readMem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind readback memory: %d", res)
	}

	if res := a.mapMemory(b.dev, b.readMem, 0, ^uint64(0), 0, &b.readPtr); res != 0 {
		return fmt.Errorf("vulkan: map readback memory: %d", res)
	}

	return nil
}

func (b *Backend) uploadVertices(data []byte) error {
	page := os.Getpagesize()
	need := max(b.batch.VertexDemand(), len(data), b.vboMin)

	if len(data) > b.vboCap {
		if err := b.growVertexBuffer(len(data)); err != nil {
			return err
		}
	} else if b.vboCap > page && need < b.vboCap/4 {
		b.trimVertexBuffer((need + page - 1) & -page)
	}

	if len(data) == 0 {
		return nil
	}

	copy(unsafe.Slice((*byte)(b.vboPtr), b.vboCap), data)

	return nil
}

func (b *Backend) trimVertexBuffer(size int) {
	if size > 0 && time.Now().Before(b.vboRetry) {
		return
	}

	if err := b.createVertexBuffer(size); err != nil {
		// Keep drawing with the old mapping instead of retrying on every frame.
		b.vboRetry = time.Now().Add(time.Second)
	}
}

func (b *Backend) growVertexBuffer(required int) error {
	page := os.Getpagesize()
	size := max(required, b.vboCap+b.vboCap/4)

	size = max(size, (size+page-1)&-page)

	b.freeBuffer(&b.vbo, &b.vboMem, &b.vboPtr)

	b.vboCap = 0

	err := b.createVertexBuffer(size)

	if err != nil && size > required {
		return b.createVertexBuffer(required)
	}

	return err
}

func (b *Backend) createVertexBuffer(size int) error {
	if size == 0 {
		b.freeBuffer(&b.vbo, &b.vboMem, &b.vboPtr)

		b.vboCap = 0

		return nil
	}

	a := b.api

	var (
		vbo, mem uint64
		ptr      unsafe.Pointer
	)

	buf := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        deviceSize(size),
		Usage:       vkBufferUsageVertex,
		SharingMode: vkSharingModeExclusive,
	}

	if res := a.createBuffer(b.dev, &buf, nil, &vbo); res != 0 {
		return fmt.Errorf("vulkan: vertex buffer: %d", res)
	}

	defer b.freeBuffer(&vbo, &mem, &ptr)

	var req memoryRequirements

	a.bufferMemoryReqs(b.dev, vbo, &req)

	idx, err := b.memoryType(req.MemoryTypeBits, vkMemoryPropertyHostVisible|vkMemoryPropertyHostCoherent)
	if err != nil {
		return err
	}

	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &mem); res != 0 {
		mem = 0

		return fmt.Errorf("vulkan: vertex memory: %d", res)
	}

	if res := a.bindBufferMemory(b.dev, vbo, mem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind vertex memory: %d", res)
	}

	if res := a.mapMemory(b.dev, mem, 0, ^uint64(0), 0, &ptr); res != 0 {
		ptr = nil

		return fmt.Errorf("vulkan: map vertex memory: %d", res)
	}

	b.vbo, vbo = vbo, b.vbo
	b.vboMem, mem = mem, b.vboMem
	b.vboPtr, ptr = ptr, b.vboPtr
	b.vboCap = size

	return nil
}

// ReadFrame copies the last frame into dst as top-down premultiplied 0xAARRGGBB words,
// matching Raster.Pixels with alpha on.
func (b *Backend) ReadFrame(dst []uint32) error {
	return b.ReadFrameRegions(dst, nil)
}

// ReadFrameRegions updates x,y,width,height rectangles in a full-size destination, or the whole frame for an empty list.
func (b *Backend) ReadFrameRegions(dst []uint32, rects [][4]int) error {
	if b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}

	if len(dst) < b.fw*b.fh {
		return ErrShortBuffer
	}

	if b.err != nil {
		return b.err
	}

	if b.readPtr == nil {
		return ErrDmabufFrame
	}

	if b.targetFmt != vkFormatBGRA8UNorm && b.targetFmt != vkFormatRGBA8UNorm {
		return fmt.Errorf("%w: format %d", ErrNoFormat, b.targetFmt)
	}

	raw := unsafe.Slice((*uint32)(b.readPtr), b.fw*b.fh)
	if len(rects) == 0 {
		b.copyPixels(dst, raw)

		return nil
	}

	for _, r := range rects {
		if !containsRect([4]int{0, 0, b.fw, b.fh}, r) {
			return fmt.Errorf("vulkan: invalid readback rectangle %v", r)
		}

		x, y, w, h := r[0], r[1], r[2], r[3]

		for row := y; row < y+h; row++ {
			i := row*b.fw + x
			b.copyPixels(dst[i:i+w], raw[i:i+w])
		}
	}

	return nil
}

func (b *Backend) copyPixels(dst, raw []uint32) {
	if b.targetFmt == vkFormatBGRA8UNorm {
		// BGRA8 bytes pack as 0xAARRGGBB, the frame's own layout.
		copy(dst, raw)

		return
	}

	for i, v := range raw {
		// RGBA8 bytes pack as 0xAABBGGRR; frames are 0xAARRGGBB.
		dst[i] = v&0xFF000000 | v&0xFF<<16 | v&0xFF00 | v>>16&0xFF
	}
}

func (b *Backend) sample(x, y int) (uint32, bool) {
	if b.closed || b.err != nil {
		return 0, false
	}

	if x < 0 || y < 0 || x >= b.fw || y >= b.fh {
		return 0, false
	}

	i := y*b.fw + x
	if b.dma.last > 0 {
		pixels := make([]uint32, b.fw*b.fh)
		if b.ReadDmabufImage(b.dma.last-1, pixels) != nil {
			return 0, false
		}

		return pixels[i], true
	}

	if b.readPtr == nil {
		return 0, false
	}

	v := unsafe.Slice((*uint32)(b.readPtr), b.fw*b.fh)[i]
	if b.targetFmt == vkFormatRGBA8UNorm {
		v = v&0xFF000000 | v&0xFF<<16 | v&0xFF00 | v>>16&0xFF
	}

	return v, true
}

// destroyTarget frees the offscreen image, view, framebuffer and readback.
func (b *Backend) destroyTarget() {
	b.retained = false

	a := b.api

	if b.fb != 0 {
		a.destroyFramebuffer(b.dev, b.fb, nil)

		b.fb = 0
	}

	if b.imageView != 0 {
		a.destroyImageView(b.dev, b.imageView, nil)

		b.imageView = 0
	}

	if b.image != 0 {
		a.destroyImage(b.dev, b.image, nil)

		b.image = 0
	}

	if b.imageMem != 0 {
		a.freeMemory(b.dev, b.imageMem, nil)

		b.imageMem = 0
	}

	if b.readBuf != 0 {
		a.destroyBuffer(b.dev, b.readBuf, nil)

		b.readBuf = 0
	}

	if b.readMem != 0 {
		if b.readPtr != nil {
			a.unmapMemory(b.dev, b.readMem)

			b.readPtr = nil
		}

		a.freeMemory(b.dev, b.readMem, nil)

		b.readMem = 0
	}

	b.fw, b.fh = 0, 0
}

// destroyBuffers frees the mapped vertex and staging buffers.
func (b *Backend) destroyBuffers() {
	b.freeBuffer(&b.vbo, &b.vboMem, &b.vboPtr)
	b.freeBuffer(&b.staging, &b.stagingMem, &b.stagingPtr)
}

func (b *Backend) freeBuffer(buf, mem *uint64, ptr *unsafe.Pointer) {
	a := b.api
	if *buf != 0 {
		a.destroyBuffer(b.dev, *buf, nil)

		*buf = 0
	}

	if *mem != 0 {
		if *ptr != nil {
			a.unmapMemory(b.dev, *mem)

			*ptr = nil
		}

		a.freeMemory(b.dev, *mem, nil)

		*mem = 0
	}
}

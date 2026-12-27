//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// The Vulkan presenter: instance, device, offscreen target and readback,
// plus an optional X11 surface/swapchain (Config.Display) that Present
// copies each finished frame into. Without a display it is headless.

package vulkan

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"runtime"
	"slices"
	"syscall"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// fenceTimeout bounds GPU waits so a hung device fails over.
const fenceTimeout = 2 * time.Second

// pushBytes is the vertex shader's push constant: the viewport size.
const pushBytes = 8

// Subpass dependency constants for the single color attachment.
const (
	vkSubpassExternal            = 0xFFFFFFFF
	vkPipelineStageColorOutput   = 0x00000400
	vkPipelineStageTransfer      = 0x00001000
	vkAccessColorAttachmentRead  = 0x00000080
	vkAccessColorAttachmentWrite = 0x00000100
	vkAccessTransferRead         = 0x00000800
	vkDescriptorPoolFreeSet      = 0x0001
)

// Backend is the headless Vulkan presenter of a gpu.Sink stream.
type Backend struct {
	frameOpen                bool
	targets                  frame.Targets
	api                      *api
	info                     Info
	instanceExts, deviceExts []string

	inst    uint64
	phys    uint64
	dev     uint64
	queue   uint64
	pqueue  uint64 // present queue; equal to queue when one family does both
	qfam    uint32
	pfam    uint32
	memProp physicalDeviceMemoryProperties

	cmdPool uint64
	cmd     uint64
	fence   uint64

	surface    uint64
	swap       uint64
	immediate  bool
	direct     *directSwap
	directPass uint64

	swapColor  uint32
	targetFmt  uint32
	swapW      int
	swapH      int
	swapReqW   int
	swapReqH   int
	swapImages []uint64
	swapLayout []uint32
	acquireSem uint64
	renderSems []uint64
	pcmd       uint64
	pfence     uint64

	renderPass  uint64
	loadPass    uint64
	retained    bool
	layout      uint64
	pipeline    uint64
	lcdPipeline uint64
	descLayout  uint64
	descPools   []*descriptorPool
	samplers    [2]uint64 // 0 nearest, 1 linear

	image     uint64
	imageMem  uint64
	imageView uint64
	fb        uint64
	readback  mappedBuffer

	vbo      mappedBuffer
	vboMin   int
	vboRetry time.Time

	staging        mappedBuffer
	volatilePixels []any

	maxTexDim  int
	textures   []*texture
	pending    []retired
	slotsDirty bool
	images     *frame.Cache[frame.ImageKey, *entry]
	meshes     *frame.Cache[frame.MeshKey, *entry]
	blank      *texture

	texts     *frame.Cache[frame.TextKey, *textEntry]
	textAvail bool

	atlas                 *frame.GlyphAtlas
	atlasPages            []vkAtlasPage
	atlasSize, atlasBytes int

	batch frame.Builder
	sink  *gpu.FuncSink

	fw, fh int
	closed bool
	err    error

	debugMsg uint64
	debugCb  uintptr

	cleanup []func()

	dmabufExts bool
	dma        dmabufState
}

// New creates a headless Vulkan backend with the default config.
func New() (*Backend, error) {
	return NewWithConfig(Config{})
}

// NewWithConfig creates the instance, device and pipeline, then probes the
// optional headless surface. The frame size comes from Sink.BeginFrame.
func NewWithConfig(cfg Config) (*Backend, error) {
	a, lib, err := loadVulkan()
	if err != nil {
		return nil, err
	}

	b := &Backend{
		api:       a,
		images:    frame.NewCache[frame.ImageKey, *entry](cfg.MaxTextures),
		meshes:    frame.NewCache[frame.MeshKey, *entry](cfg.MaxTextures),
		texts:     frame.NewCache[frame.TextKey, *textEntry](cfg.MaxTextures),
		textAvail: !cfg.NoText, atlasSize: cfg.AtlasSize, atlasBytes: cfg.AtlasBytes,
		targetFmt: vkFormatBGRA8UNorm, vboMin: cfg.VertexBytes,
	}
	b.onClose(func() { closeLoader(lib) })

	// RGBA8 is a required color attachment format. Android drivers need
	// not support the desktop BGRA8 readback and DMA-BUF format.
	if runtime.GOOS == "android" {
		b.targetFmt = vkFormatRGBA8UNorm
	}

	ok := false

	defer func() {
		if !ok {
			b.dispose()
		}
	}()

	if err := b.openInstance(cfg); err != nil {
		return nil, err
	}

	if err := b.openDevice(); err != nil {
		return nil, err
	}

	if err := b.init(); err != nil {
		return nil, err
	}

	if cfg.Width > 0 && cfg.Height > 0 {
		if err := b.resize(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
	}

	if cfg.Width > 0 && cfg.Height > 0 && b.surface != 0 {
		if err := b.ensureSwapchain(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
	}

	b.initSink()

	ok = true

	return b, nil
}

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (b *Backend) Sink() gpu.Sink {
	return b.sink
}

// Info returns the device identity of the live instance.
func (b *Backend) Info() Info {
	return b.info
}

// GPUInfo describes the active device for host diagnostics.
func (b *Backend) GPUInfo() string {
	return b.Info().String()
}

// FrameSize returns the offscreen target size of the last frame.
func (b *Backend) FrameSize() (width, height int) {
	return b.fw, b.fh
}

// Close releases every Vulkan object and turns the Sink into a no-op.
func (b *Backend) Close() {
	b.dispose()
}

// DrmDevices returns the dev_t of the device's DRM primary and render nodes
// (0 when absent); ok is false when the driver cannot report them.
func (b *Backend) DrmDevices() (primary, render uint64, ok bool) {
	if b.closed || b.api.physicalProps2 == nil || !b.hasDeviceExt("VK_EXT_physical_device_drm") {
		return 0, 0, false
	}

	drm := drmProperties(b.api, b.phys)

	if drm.HasPrimary != 0 {
		primary = mkdev(drm.PrimaryMajor, drm.PrimaryMinor)
	}

	if drm.HasRender != 0 {
		render = mkdev(drm.RenderMajor, drm.RenderMinor)
	}

	return primary, render, primary != 0 || render != 0
}

// DmabufFormats lists the formats and modifiers the device can render into
// and export; nil when the device or driver cannot do it.
func (b *Backend) DmabufFormats() []gpu.DmabufFormat {
	b.probeDmabuf()

	out := make([]gpu.DmabufFormat, len(b.dma.formats))
	for i, f := range b.dma.formats {
		out[i] = gpu.DmabufFormat{Fourcc: f.Fourcc, Modifiers: slices.Clone(f.Modifiers)}
	}

	if len(out) == 0 {
		return nil
	}

	return out
}

// NewDmabufImages creates n exportable render targets of one format. The
// driver picks a modifier from the intersection of modifiers and what it
// supports. Any previous set is freed first.
func (b *Backend) NewDmabufImages(w, h, n int, fourcc uint32, modifiers []uint64) ([]gpu.DmabufImage, error) {
	b.FreeDmabufImages()
	b.probeDmabuf()

	if len(b.dma.formats) == 0 {
		return nil, ErrNoDmabuf
	}

	if !frame.TextureFits(w, h, b.maxTexDim) || n <= 0 {
		return nil, fmt.Errorf("vulkan: dmabuf images %dx%d x%d", w, h, n)
	}

	if fourcc != DRMFormatARGB8888 && fourcc != DRMFormatXRGB8888 {
		return nil, fmt.Errorf("%w: fourcc %#x", ErrNoDmabuf, fourcc)
	}

	mods := slices.DeleteFunc(slices.Clone(modifiers), func(m uint64) bool {
		return !slices.Contains(b.dma.formats[0].Modifiers, m)
	})
	if len(mods) == 0 {
		return nil, fmt.Errorf("%w: no common modifier", ErrNoDmabuf)
	}

	if err := b.hookDmabuf(); err != nil {
		return nil, err
	}

	var out []gpu.DmabufImage

	for range n {
		t, img, err := b.newDmabufImage(w, h, fourcc, mods)
		if err != nil {
			for _, o := range out {
				closePlanes(o.Planes)
			}

			b.FreeDmabufImages()

			return nil, err
		}

		b.dma.targets = append(b.dma.targets, t)
		out = append(out, img)
	}

	return out, nil
}

// UseDmabufImage makes image i the target of the next frame; -1 returns to
// the readback target. While one is selected ReadFrame reports ErrDmabufFrame.
func (b *Backend) UseDmabufImage(i int) error {
	b.clearSizeErr()

	if i == -1 {
		b.dma.sel = 0

		return nil
	}

	if i < 0 || i >= len(b.dma.targets) {
		return fmt.Errorf("vulkan: dmabuf image %d of %d", i, len(b.dma.targets))
	}

	b.dma.sel = i + 1

	return nil
}

// FreeDmabufImages releases every exported image; it is idempotent. The
// caller's fd dups stay valid.
func (b *Backend) FreeDmabufImages() {
	b.clearSizeErr()

	if len(b.dma.targets) == 0 {
		b.dma.sel = 0

		return
	}

	if b.dev != 0 && b.api.deviceReady {
		b.api.deviceWaitIdle(b.dev)

		for _, t := range b.dma.targets {
			b.destroyDmabufTarget(t)
		}
	}

	b.dma.targets, b.dma.sel, b.dma.last = nil, 0, 0
}

// Err is the sticky frame error, nil while the backend is healthy.
func (b *Backend) Err() error {
	return b.err
}

// ReadDmabufImage copies the pixels of exported image i into dst on demand.
func (b *Backend) ReadDmabufImage(i int, dst []uint32) error {
	if b.closed || b.err != nil || i < 0 || i >= len(b.dma.targets) {
		return fmt.Errorf("vulkan: dmabuf image %d of %d", i, len(b.dma.targets))
	}

	t := b.dma.targets[i]
	n := t.w * t.h

	if len(dst) < n {
		return ErrShortBuffer
	}

	buf, err := b.newMappedBuffer(n*4, vkBufferUsageTransferDst)
	if err != nil {
		return err
	}

	if err := b.copyDmabuf(t, buf.handle); err != nil {
		// A timed-out copy may still own the buffer until device teardown.
		b.onClose(func() { b.freeBuffer(&buf) })

		return err
	}

	copy(dst, buf.pixels())
	b.freeBuffer(&buf)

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

	if b.readback.ptr == nil {
		return ErrDmabufFrame
	}

	if b.targetFmt != vkFormatBGRA8UNorm && b.targetFmt != vkFormatRGBA8UNorm {
		return fmt.Errorf("%w: format %d", ErrNoFormat, b.targetFmt)
	}

	raw := b.readback.pixels()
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

// SurfaceAttached reports whether a window surface was created by the
// constructor (Config.Display).
func (b *Backend) SurfaceAttached() bool {
	return b.surface != 0 && !b.closed
}

// SetVSync selects FIFO or, when supported, immediate presentation on the next swap.
func (b *Backend) SetVSync(on bool) bool {
	if !b.SurfaceAttached() {
		return false
	}

	if b.immediate == !on {
		return true
	}

	if !on && !b.supportsImmediate() {
		return false
	}

	b.immediate = !on
	b.swapReqW = 0

	return true
}

// Present queues the rendered Android image or copies the offscreen X11 frame
// into the swapchain before queuing it.
func (b *Backend) Present() error {
	if b.closed || b.surface == 0 || b.api.queuePresent == nil {
		return ErrNoWindowSurface
	}

	if b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}

	if b.err != nil {
		return b.err
	}

	if b.dmaTarget() != nil {
		return ErrDmabufFrame
	}

	if b.direct != nil {
		return b.presentDirect()
	}

	if err := b.ensureSwapchain(b.fw, b.fh); err != nil {
		return err
	}

	if b.swap == 0 {
		return nil // zero-sized surface: nothing to present
	}

	idx, err := b.acquireImage()
	if err != nil {
		return err
	}

	if err := b.copyToSwapchain(idx); err != nil {
		b.destroySwapchain()

		return err
	}

	res := b.presentImage(idx)
	if res == vkErrorOutOfDate || res == vkSuboptimal {
		b.destroySwapchain()

		return nil
	}

	if res != vkSuccess {
		return fmt.Errorf("%w: vkQueuePresentKHR %d", ErrPresent, res)
	}

	return nil
}

// SetAndroidWindow binds a borrowed ANativeWindow for full-frame drawing at
// origin within the physical screen. Passing zero resumes offscreen readback.
func (b *Backend) SetAndroidWindow(window uintptr, screen, origin image.Point) error {
	if b.direct != nil && b.direct.window != window {
		b.detachAndroid()
	}

	if window == 0 {
		return nil
	}

	if b.closed || !slices.Contains(b.deviceExts, "VK_KHR_swapchain") || !canPresent(b.api) {
		return ErrNoPresent
	}

	if b.direct == nil {
		if err := b.attachAndroid(window); err != nil {
			b.detachAndroid()

			return err
		}
	}

	if err := b.ensureSwapchain(screen.X, screen.Y); err != nil {
		b.detachAndroid()

		return err
	}

	if b.swap == 0 || screen != image.Pt(b.swapW, b.swapH) {
		b.detachAndroid()

		return ErrNoPresent
	}

	b.direct.origin = offset2D{frame.Int32(origin.X), frame.Int32(origin.Y)}

	return nil
}

func (b *Backend) attachAndroid(window uintptr) error {
	surface, err := androidSurface(b.api, b.inst, window)
	if err != nil {
		return err
	}

	b.direct = &directSwap{window: window, index: -1}
	b.surface = surface

	var supported uint32

	if b.api.surfaceSupport(b.phys, b.qfam, surface, &supported) != vkSuccess || supported == 0 {
		return ErrNoPresent
	}

	f, err := b.chooseFormat()
	if err != nil || f.Format != b.targetFmt {
		return ErrNoFormat
	}

	if b.directPass == 0 {
		b.directPass, err = b.createRenderPass(vkImageLayoutPresentSrc, false)
		if err != nil {
			return err
		}
	}

	b.destroyTarget()

	b.swapColor = f.ColorSpace
	b.info.Surface = true

	return nil
}

func (b *Backend) presentDirect() error {
	idx := b.direct.index
	if idx < 0 {
		return ErrNoFrame
	}

	b.direct.index = -1

	if res := b.presentImage(idx); res != vkSuccess && res != vkSuboptimal {
		return fmt.Errorf("%w: vkQueuePresentKHR %d", ErrPresent, res)
	}

	return nil
}

func (b *Backend) detachAndroid() {
	if b.direct == nil {
		return
	}

	b.destroySwapchain()
	b.api.destroySurface(b.inst, b.surface, nil)

	b.surface = 0
	b.direct = nil
	b.info.Surface = false
	b.retained = false
}

// onClose registers a destroyer; dispose runs them in reverse order.
func (b *Backend) onClose(f func()) {
	b.cleanup = append(b.cleanup, f)
}

func (b *Backend) openInstance(cfg Config) error {
	a := b.api

	ir, err := newInstance(a, cfg.Display != 0, cfg.Validation)
	if err != nil {
		return err
	}

	inst := ir.inst

	b.inst = inst
	b.instanceExts = ir.extensions
	b.onClose(func() { a.destroyInstance(inst, nil) })

	b.info.HeadlessSurface = ir.headless
	b.info.Validation = ir.validated

	if ir.debug {
		if err := b.startDebugMessenger(); err != nil {
			return err
		}
	}

	if cfg.Display != 0 {
		surface, err := createXlibSurface(a, inst, cfg.Display, cfg.Window)
		if err != nil {
			return err
		}

		b.surface = surface
		b.onClose(func() {
			if a.destroySurface != nil {
				a.destroySurface(inst, surface, nil)
			}
		})

		b.info.Surface = true
	}

	return nil
}

func (b *Backend) openDevice() error {
	phys, qfam, pfam, props, err := pickDevice(b.api, b.inst, b.surface)
	if err != nil {
		return err
	}

	b.phys, b.qfam, b.pfam = phys, qfam, pfam

	if props.APIVersion < vk13 {
		return fmt.Errorf("%w: device reports %d.%d", ErrNoVersion,
			props.APIVersion>>22, props.APIVersion>>12&0x3FF)
	}

	b.info.DeviceName = bytesToString(props.DeviceName[:])
	b.info.APIVersion = props.APIVersion
	b.info.DriverVersion = props.DriverVersion
	b.info.VendorID = props.VendorID
	b.info.QueueFamily = qfam
	// VkPhysicalDeviceLimits opens with maxImageDimension1D/2D/3D.
	b.maxTexDim = int(binary.LittleEndian.Uint32(props.Limits[4:8]))

	if err := b.createDevice(); err != nil {
		return err
	}

	if b.surface != 0 {
		// render into the surface's format so the present copy is a byte copy
		f, err := b.chooseFormat()
		if err != nil {
			return err
		}

		b.targetFmt, b.swapColor = f.Format, f.ColorSpace
	}

	return nil
}

// initSink wires the Sink callbacks. Text is the software glyph atlas
// uploaded as a texture, exactly as the GL backend does it.
func (b *Backend) initSink() {
	b.sink = &gpu.FuncSink{
		BeginFrameFunc:       b.beginFrame,
		ScissorFunc:          b.batch.Scissor,
		ClearRectFunc:        b.batch.Clear,
		TrianglesFunc:        b.batch.Triangles,
		BorrowTriangles:      true,
		LinesFunc:            b.batch.Lines,
		PointsFunc:           b.batch.Points,
		SetTextResourcesFunc: b.batch.SetTextResources,
		FontFunc:             b.batch.SetFont,
		ImageFunc:            b.drawImage,
		MeshFunc:             b.drawMesh,
		EndFrameFunc:         b.endFrame,
		SampleFunc:           b.sample,
	}
	b.targets.Bind(b.sink, &b.batch, &Device{b}, b.maxTexDim, false, b.newSurface)

	if b.textAvail {
		b.sink.TextFunc = b.drawText

		size := b.atlasSize

		if size <= 0 {
			size = frame.DefaultAtlasSize
		}

		b.atlas = frame.NewGlyphAtlasWithBudget(min(size, b.maxTexDim), b.atlasBytes)
	}
}

// dispose runs the registered destroyers in reverse; safe to call twice.
func (b *Backend) dispose() {
	if b.closed {
		return
	}

	b.closed = true
	if b.api == nil {
		return
	}

	if b.dev != 0 && b.api.deviceReady {
		b.api.deviceWaitIdle(b.dev)
	}

	b.targets.Close()
	b.detachAndroid()

	for _, v := range slices.Backward(b.cleanup) {
		v()
	}

	b.cleanup = nil
	b.dev, b.inst, b.surface = 0, 0, 0
	b.textures = nil
	b.volatilePixels = nil
	b.images = nil
	b.meshes = nil
	b.texts = nil
	b.sink = &gpu.FuncSink{}
}

// deviceExtensions lists the device extensions to enable: swapchain for a
// surface, and the dmabuf set when the device has all of it.
func (b *Backend) deviceExtensions() []string {
	var names []string

	if b.surface != 0 {
		names = append(names, "VK_KHR_swapchain")
	}

	a := b.api
	if a.enumDeviceExt == nil {
		return names
	}

	var count uint32

	if a.enumDeviceExt(b.phys, nil, &count, nil) != 0 || count == 0 {
		return names
	}

	exts := make([]extensionProperties, count)
	if a.enumDeviceExt(b.phys, nil, &count, &exts[0]) != 0 {
		return names
	}

	has := map[string]bool{}
	for _, e := range exts[:count] {
		has[bytesToString(e.Name[:])] = true
	}

	if b.targetFmt != vkFormatBGRA8UNorm {
		if has["VK_KHR_swapchain"] && slices.Contains(b.instanceExts, "VK_KHR_android_surface") {
			return []string{"VK_KHR_swapchain"}
		}

		return names
	}

	required := []string{drmFormatModifier, "VK_KHR_external_memory_fd", "VK_EXT_external_memory_dma_buf"}
	for _, n := range required {
		if !has[n] {
			return names
		}
	}

	return append(names, required...)
}

func (b *Backend) dmaTarget() *dmabufTarget {
	if b.dma.sel > 0 && b.dma.sel <= len(b.dma.targets) {
		return b.dma.targets[b.dma.sel-1]
	}

	return nil
}

// dmabufReady reports whether export is possible on this device and target.
func (b *Backend) dmabufReady() bool {
	a := b.api

	return !b.closed && b.dmabufExts && b.targetFmt == vkFormatBGRA8UNorm &&
		a.formatProps2 != nil && a.imageFormatProps2 != nil && a.getImageSubresourceLayout != nil
}

func (b *Backend) probeDmabuf() {
	if b.dma.probed {
		return
	}

	b.dma.probed = true
	if !b.dmabufReady() {
		return
	}

	props := drmModifiers(b.api, b.phys)
	if len(props) == 0 {
		return
	}

	b.dma.planes = map[uint64]uint32{}

	var mods []uint64

	for _, p := range props {
		// export and readback both need their format features on this tiling
		if p.TilingFeatures&vkFormatFeatureColorAttach == 0 ||
			p.TilingFeatures&vkFormatFeatureTransferSrc == 0 ||
			!modifierExportable(b.api, b.phys, p.Modifier) {
			continue
		}

		mods = append(mods, p.Modifier)
		b.dma.planes[p.Modifier] = p.PlaneCount
	}

	if len(mods) == 0 {
		return
	}

	for _, fc := range []uint32{DRMFormatARGB8888, DRMFormatXRGB8888} {
		b.dma.formats = append(b.dma.formats, gpu.DmabufFormat{Fourcc: fc, Modifiers: slices.Clone(mods)})
	}
}

func (b *Backend) hasDeviceExt(name string) bool {
	a := b.api

	var count uint32

	if a.enumDeviceExt == nil || a.enumDeviceExt(b.phys, nil, &count, nil) != 0 || count == 0 {
		return false
	}

	exts := make([]extensionProperties, count)
	if a.enumDeviceExt(b.phys, nil, &count, &exts[0]) != 0 {
		return false
	}

	for _, e := range exts[:count] {
		if bytesToString(e.Name[:]) == name {
			return true
		}
	}

	return false
}

// hookDmabuf creates the GENERAL-layout render pass once and registers the
// cleanup, ordered so images are freed before the pass and the device.
func (b *Backend) hookDmabuf() error {
	if b.dma.hooked {
		return nil
	}

	pass, err := b.createRenderPass(vkImageLayoutGeneral, false)
	if err != nil {
		return err
	}

	b.dma.loadPass, err = b.createRenderPass(vkImageLayoutGeneral, true)
	if err != nil {
		return err
	}

	b.dma.pass, b.dma.hooked = pass, true
	b.onClose(b.FreeDmabufImages)

	return nil
}

func (b *Backend) newDmabufImage(w, h int, fc uint32, mods []uint64) (t *dmabufTarget, out gpu.DmabufImage, err error) {
	t = &dmabufTarget{w: w, h: h}

	defer func() {
		if err != nil {
			b.destroyDmabufTarget(t)
		}
	}()

	if allocErr := b.allocateDmabufImage(t, mods); allocErr != nil {
		return t, out, allocErr
	}

	modifier, nplanes, err := b.dmabufModifier(t.image)
	if err != nil {
		return t, out, err
	}

	gfd := memoryGetFdInfoKHR{SType: stMemoryGetFdInfoKHR, Memory: t.mem, HandleType: vkHandleTypeDmabuf}

	var fd int32

	if res := b.api.getMemoryFd(b.dev, &gfd, &fd); res != 0 {
		return t, out, fmt.Errorf("vulkan: export dmabuf: %d", res)
	}

	defer func() { _ = syscall.Close(int(fd)) }()

	out = gpu.DmabufImage{Width: w, Height: h, Fourcc: fc, Modifier: modifier}

	for i := range nplanes {
		var sl subresourceLayout

		b.api.getImageSubresourceLayout(b.dev, t.image, &imageSubresource{AspectMask: vkMemoryPlane0Aspect << i}, &sl)

		if sl.Offset > math.MaxUint32 || sl.RowPitch > math.MaxUint32 {
			closePlanes(out.Planes)

			return t, gpu.DmabufImage{}, errors.New("vulkan: dmabuf plane layout exceeds 32 bits")
		}

		dup, derr := syscall.Dup(int(fd))
		if derr != nil {
			closePlanes(out.Planes)

			return t, gpu.DmabufImage{}, fmt.Errorf("vulkan: dup dmabuf fd: %w", derr)
		}

		plane := gpu.DmabufPlane{FD: dup, Offset: uint32(sl.Offset), Stride: uint32(sl.RowPitch)}

		out.Planes = append(out.Planes, plane)
	}

	if err := b.createDmabufFramebuffer(t); err != nil {
		closePlanes(out.Planes)

		return t, gpu.DmabufImage{}, err
	}

	return t, out, nil
}

func (b *Backend) createDmabufFramebuffer(t *dmabufTarget) error {
	view := colorViewInfo(t.image, vkFormatBGRA8UNorm)
	if res := b.api.createImageView(b.dev, &view, nil, &t.view); res != 0 {
		return fmt.Errorf("vulkan: dmabuf view: %d", res)
	}

	fb := framebufferCreateInfo{
		SType: stFramebufferCreateInfo, RenderPass: b.dma.pass, AttachmentCount: 1, PAttachments: &t.view,
		Width: frame.Uint32(t.w), Height: frame.Uint32(t.h), Layers: 1,
	}
	if res := b.api.createFramebuffer(b.dev, &fb, nil, &t.fb); res != 0 {
		return fmt.Errorf("vulkan: dmabuf framebuffer: %d", res)
	}

	return nil
}

func (b *Backend) allocateDmabufImage(t *dmabufTarget, mods []uint64) error {
	ci := dmabufImageInfo(t.w, t.h, mods)

	if res := b.api.createImage(b.dev, &ci, nil, &t.image); res != 0 {
		return fmt.Errorf("vulkan: dmabuf image: %d", res)
	}

	return b.bindDmabufMemory(t)
}

func (b *Backend) dmabufModifier(handle uint64) (uint64, uint32, error) {
	a := b.api

	var mp imageDrmFormatModifierPropertiesEXT

	mp.SType = stImageDrmModifierProperties

	if res := a.getImageModifierProps(b.dev, handle, &mp); res != 0 {
		return 0, 0, fmt.Errorf("vulkan: dmabuf modifier: %d", res)
	}

	nplanes, ok := b.dma.planes[mp.Modifier]
	if !ok {
		return 0, 0, fmt.Errorf("%w: unexpected modifier %#x", ErrNoDmabuf, mp.Modifier)
	}

	return mp.Modifier, nplanes, nil
}

func (b *Backend) destroyDmabufTarget(t *dmabufTarget) {
	a := b.api
	if t.fb != 0 {
		a.destroyFramebuffer(b.dev, t.fb, nil)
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

	*t = dmabufTarget{}
}

// clearSizeErr drops a sticky size mismatch so the backend is usable again.
func (b *Backend) clearSizeErr() {
	if errors.Is(b.err, gpu.ErrDmabufSize) {
		b.err = nil
	}
}

func (b *Backend) bindDmabufMemory(t *dmabufTarget) error {
	a := b.api

	var req memoryRequirements

	a.imageMemoryReqs(b.dev, t.image, &req)

	idx, merr := b.memoryType(req.MemoryTypeBits, vkMemoryPropertyDeviceLocal)
	if merr != nil {
		if idx, merr = b.memoryType(req.MemoryTypeBits, 0); merr != nil {
			return merr
		}
	}

	alloc := dmabufMemoryInfo(t.image, req.Size, idx)

	if res := a.allocateMemory(b.dev, &alloc, nil, &t.mem); res != 0 {
		return fmt.Errorf("vulkan: dmabuf memory: %d", res)
	}

	if res := a.bindImageMemory(b.dev, t.image, t.mem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind dmabuf memory: %d", res)
	}

	return nil
}

func (b *Backend) copyDmabuf(t *dmabufTarget, buf uint64) error {
	if !b.beginCommands() {
		return b.Err()
	}

	a := b.api
	bar := b.imageBarrier(t.image, vkImageLayoutGeneral, vkImageLayoutTransferSrc)

	bar.SrcQueueFamilyIndex, bar.DstQueueFamilyIndex = 0xFFFFFFFF, 0xFFFFFFFF
	a.cmdPipelineBarrier(b.cmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands, 0, 0, nil, 0, nil, 1, &bar)

	region := bufferImageCopy{
		SType:            stBufferImageCopy2,
		ImageSubresource: imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1},
		ImageExtent:      extent3D{frame.Uint32(t.w), frame.Uint32(t.h), 1},
	}
	cp := copyImageToBufferInfo2{
		SType: stCopyImageToBufferInfo2, SrcImage: t.image, SrcImageLayout: vkImageLayoutTransferSrc,
		DstBuffer: buf, RegionCount: 1, PRegions: &region,
	}
	a.cmdCopyImageToBuffer2(b.cmd, &cp)

	back := b.imageBarrier(t.image, vkImageLayoutTransferSrc, vkImageLayoutGeneral)

	back.SrcQueueFamilyIndex, back.DstQueueFamilyIndex = 0xFFFFFFFF, 0xFFFFFFFF
	a.cmdPipelineBarrier(b.cmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands, 0, 0, nil, 0, nil, 1, &back)

	b.submitCommands()

	return b.Err()
}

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

	if b.direct != nil {
		b.fw, b.fh = w, h

		return
	}

	if d := b.dmaTarget(); d != nil {
		if d.w != w || d.h != h {
			b.err = fmt.Errorf("%w: frame %dx%d, image %dx%d", gpu.ErrDmabufSize, w, h, d.w, d.h)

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

	defer func() {
		clear(b.volatilePixels)

		b.volatilePixels = b.volatilePixels[:0]
	}()
	defer b.targets.End()

	if b.closed || b.err != nil {
		return b.Err()
	}

	data, draws := b.batch.Data(), b.batch.Draws()
	if err := b.uploadVertices(data); err != nil {
		b.err = err

		return b.Err()
	}

	// Acquire before consuming dirty uploads. A failed acquire must leave
	// the atlas and texture layouts intact for the readback retry.
	if b.direct != nil {
		if err := b.acquireDirect(); err != nil {
			return err
		}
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

func (b *Backend) acquireDirect() error {
	d := b.direct
	if d.index >= 0 || d.origin.X < 0 || d.origin.Y < 0 {
		return ErrNoPresent
	}

	if b.fw > b.swapW-int(d.origin.X) || b.fh > b.swapH-int(d.origin.Y) {
		return ErrNoPresent
	}

	idx, err := b.acquireImage()
	if err != nil {
		return err
	}

	d.index = idx

	return nil
}

func (b *Backend) recordPass(hasVertices bool, draws []frame.Draw) {
	pass, fbuf, dma := b.renderPass, b.fb, b.dmaTarget()
	load, retained := b.loadPass, &b.retained

	if dma != nil {
		pass, fbuf = b.dma.pass, dma.fb
		load, retained = b.dma.loadPass, &dma.retained
	}

	damage := [4]int{0, 0, b.fw, b.fh}

	if b.direct != nil {
		pass, fbuf = b.directPass, b.direct.images[b.direct.index].fb
		damage = [4]int{0, 0, b.swapW, b.swapH}
	} else if *retained {
		pass = load
		damage = drawBounds(draws, damage)
	}

	*retained = true

	initial := clearValue{}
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
	if b.direct != nil {
		vp.X, vp.Y = float32(b.direct.origin.X), float32(b.direct.origin.Y)
	}

	b.api.cmdSetViewport(b.cmd, 0, 1, &vp)

	if hasVertices && len(draws) > 0 {
		off := uint64(0)
		b.api.cmdBindVertexBuffers(b.cmd, 0, 1, &b.vbo.handle, &off)

		size := [2]float32{float32(b.fw), float32(b.fh)}
		b.api.cmdPushConstants(b.cmd, b.layout, vkShaderStageVertex, 0, pushBytes, &size)
	}

	b.recordDraws(draws)
	b.api.cmdEndRenderPass(b.cmd)

	if dma == nil && b.direct == nil {
		b.recordReadback(damage)
	}
}

func (b *Backend) recordDraws(draws []frame.Draw) {
	b.setScissor([4]int{})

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

	b.waitFence(&b.fence)
}

func (b *Backend) waitFence(fence *uint64) {
	if res := b.api.waitForFences(b.dev, 1, fence, 1, uint64(fenceTimeout)); res != 0 {
		b.err = fmt.Errorf("vulkan: wait for fence: %d", res)

		return
	}

	if res := b.api.resetFences(b.dev, 1, fence); res != 0 {
		b.err = fmt.Errorf("vulkan: reset fence: %d", res)
	}
}

func (b *Backend) submitFrame() {
	if b.direct == nil {
		b.submitCommands()
	} else if res := b.api.endCommandBuffer(b.cmd); res != vkSuccess {
		b.err = fmt.Errorf("vulkan: end command buffer: %d", res)
	} else {
		b.err = b.submitPresent(b.direct.index)
	}

	if b.err != nil {
		b.api.deviceWaitIdle(b.dev)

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
		DstBuffer:      b.readback.handle,
		RegionCount:    1,
		PRegions:       &region,
	}
	b.api.cmdCopyImageToBuffer2(b.cmd, &copyInfo)
}

func (b *Backend) drawRect(s [4]int) rect2D {
	r := rect2D{Extent: extent2D{frame.Uint32(b.fw), frame.Uint32(b.fh)}}
	if s[2] > 0 && s[3] > 0 {
		r = rect2D{
			Offset: offset2D{X: frame.Int32(s[0]), Y: frame.Int32(s[1])},
			Extent: extent2D{frame.Uint32(s[2]), frame.Uint32(s[3])},
		}
	}

	if b.direct != nil {
		r.Offset.X += b.direct.origin.X
		r.Offset.Y += b.direct.origin.Y
	}

	return r
}

// setScissor applies a draw's clip; w/h <= 0 is the whole target.
func (b *Backend) setScissor(s [4]int) {
	r := b.drawRect(s)
	b.api.cmdSetScissor(b.cmd, 0, 1, &r)
}

// recordClear records one replace-style rectangle clear.
func (b *Backend) recordClear(d frame.Draw) {
	att := clearAttachment{
		AspectMask: vkImageAspectColor,
		ClearValue: clearValue(d.Color),
	}
	rect := clearRect{
		Rect:       b.drawRect(d.Scissor),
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
		SType: stFramebufferCreateInfo, RenderPass: b.renderPass,
		AttachmentCount: 1, PAttachments: &b.imageView,
		Width: frame.Uint32(w), Height: frame.Uint32(h), Layers: 1,
	}
	if res := a.createFramebuffer(b.dev, &fb, nil, &b.fb); res != 0 {
		return fmt.Errorf("vulkan: framebuffer: %d", res)
	}

	b.readback, err = b.newMappedBuffer(w*h*4, vkBufferUsageTransferDst)
	if err != nil {
		return err
	}

	b.fw, b.fh = w, h

	return nil
}

func (b *Backend) uploadVertices(data []byte) error {
	page := os.Getpagesize()
	need := max(b.batch.VertexDemand(), len(data), b.vboMin)

	if len(data) > b.vbo.size {
		if err := b.growVertexBuffer(len(data)); err != nil {
			return err
		}
	} else if b.vbo.size > page && need < b.vbo.size/4 {
		b.trimVertexBuffer((need + page - 1) & -page)
	}

	if len(data) == 0 {
		return nil
	}

	copy(b.vbo.bytes(), data)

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
	size := max(required, b.vbo.size+b.vbo.size/4)

	size = max(size, (size+page-1)&-page)

	b.freeBuffer(&b.vbo)

	err := b.createVertexBuffer(size)

	if err != nil && size > required {
		return b.createVertexBuffer(required)
	}

	return err
}

func (b *Backend) createVertexBuffer(size int) error {
	if size == 0 {
		b.freeBuffer(&b.vbo)

		return nil
	}

	buf, err := b.newMappedBuffer(size, vkBufferUsageVertex)
	if err != nil {
		return err
	}

	b.freeBuffer(&b.vbo)

	b.vbo = buf

	return nil
}

func (b *Backend) newMappedBuffer(size int, usage uint32) (mappedBuffer, error) {
	a := b.api
	info := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        deviceSize(size),
		Usage:       usage,
		SharingMode: vkSharingModeExclusive,
	}

	var buf mappedBuffer

	if res := a.createBuffer(b.dev, &info, nil, &buf.handle); res != 0 {
		return mappedBuffer{}, fmt.Errorf("vulkan: create buffer: %d", res)
	}

	defer func() {
		if buf.ptr == nil {
			b.freeBuffer(&buf)
		}
	}()

	var req memoryRequirements

	a.bufferMemoryReqs(b.dev, buf.handle, &req)

	idx, err := b.mappedMemoryType(req.MemoryTypeBits, usage)
	if err != nil {
		return mappedBuffer{}, err
	}

	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &buf.memory); res != 0 {
		buf.memory = 0

		return mappedBuffer{}, fmt.Errorf("vulkan: allocate buffer memory: %d", res)
	}

	if res := a.bindBufferMemory(b.dev, buf.handle, buf.memory, 0); res != 0 {
		return mappedBuffer{}, fmt.Errorf("vulkan: bind buffer memory: %d", res)
	}

	if res := a.mapMemory(b.dev, buf.memory, 0, info.Size, 0, &buf.ptr); res != 0 || buf.ptr == nil {
		buf.ptr = nil

		return mappedBuffer{}, fmt.Errorf("vulkan: map buffer memory: %d", res)
	}

	buf.size = size

	return buf, nil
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

	if b.readback.ptr == nil {
		return 0, false
	}

	v := b.readback.pixels()[i]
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

	b.freeBuffer(&b.readback)

	b.fw, b.fh = 0, 0
}

func (b *Backend) destroyBuffers() {
	b.freeBuffer(&b.vbo)
	b.freeBuffer(&b.staging)
}

func (b *Backend) freeBuffer(buf *mappedBuffer) {
	if buf.handle != 0 {
		b.api.destroyBuffer(b.dev, buf.handle, nil)
	}

	if buf.ptr != nil {
		b.api.unmapMemory(b.dev, buf.memory)
	}

	if buf.memory != 0 {
		b.api.freeMemory(b.dev, buf.memory, nil)
	}

	*buf = mappedBuffer{}
}

// startDebugMessenger hooks validation output to stderr.
func (b *Backend) startDebugMessenger() error {
	a := b.api
	if a.createDebugMessenger == nil {
		return nil
	}

	b.debugCb = debugCallbackAddress(debugCallback)
	if b.debugCb == 0 {
		return nil
	}

	ci := debugUtilsMessengerCreateInfoEXT{
		SType:           stDebugUtilsMessengerCreateInfoEXT,
		MessageSeverity: debugSeverityError | debugSeverityWarning,
		MessageType:     debugTypeGeneral | debugTypeValidation | debugTypePerformance,
		PfnCallback:     b.debugCb,
	}

	if res := a.createDebugMessenger(b.inst, &ci, nil, &b.debugMsg); res != 0 {
		b.debugCb = 0

		return fmt.Errorf("vulkan: debug messenger: %d", res)
	}

	b.onClose(func() {
		if a.destroyDebugMessenger != nil {
			a.destroyDebugMessenger(b.inst, b.debugMsg, nil)
		}
	})

	return nil
}

// createDevice makes the logical device and its graphics queue, plus a
// separate present queue family when the surface needs one.
func (b *Backend) createDevice() error {
	prio := float32(1)
	families := []uint32{b.qfam}

	if b.pfam != b.qfam {
		families = append(families, b.pfam)
	}

	qcis := make([]deviceQueueCreateInfo, len(families))
	for i, fam := range families {
		qcis[i] = deviceQueueCreateInfo{
			SType:            stDeviceQueueCreateInfo,
			QueueFamilyIndex: fam,
			QueueCount:       1,
			PQueuePriorities: &prio,
		}
	}

	ci := deviceCreateInfo{
		SType:                stDeviceCreateInfo,
		QueueCreateInfoCount: frame.Uint32(len(qcis)),
		PQueueCreateInfos:    &qcis[0],
	}

	names := b.deviceExtensions()
	extNames := extensionPointers(names)

	if len(extNames) > 0 {
		ci.EnabledExtensionCount = frame.Uint32(len(extNames))
		ci.PPEnabledExtensionNames = &extNames[0]
	}

	if res := b.api.createDevice(b.phys, &ci, nil, &b.dev); res != 0 {
		return fmt.Errorf("vulkan: vkCreateDevice: %d", res)
	}

	b.onClose(func() { b.api.destroyDevice(b.dev, nil) })

	b.deviceExts = names

	runtime.KeepAlive(extNames)

	if err := b.api.bindDevice(b.dev); err != nil {
		return err
	}

	if b.surface != 0 && b.api.createSwapchain == nil {
		return fmt.Errorf("%w: VK_KHR_swapchain", ErrNoPresent)
	}

	b.dmabufExts = slices.Contains(names, drmFormatModifier) && b.api.getMemoryFd != nil &&
		b.api.getImageModifierProps != nil
	b.fetchQueues()
	b.api.memoryProperties(b.phys, &b.memProp)

	return nil
}

// fetchQueues binds the graphics queue and, when the surface needs another
// family, a present queue from that family. Presentation from a graphics
// queue of a different family is invalid in Vulkan.
func (b *Backend) fetchQueues() {
	b.api.getDeviceQueue(b.dev, b.qfam, 0, &b.queue)

	if b.pfam == b.qfam {
		b.pqueue = b.queue

		return
	}

	b.api.getDeviceQueue(b.dev, b.pfam, 0, &b.pqueue)
}

// presentQueue returns the queue vkQueuePresentKHR must use.
func (b *Backend) presentQueue() uint64 {
	if b.pqueue != 0 {
		return b.pqueue
	}

	return b.queue
}

func (b *Backend) mappedMemoryType(bits, usage uint32) (uint32, error) {
	const host = vkMemoryPropertyHostVisible | vkMemoryPropertyHostCoherent

	if usage == vkBufferUsageTransferDst {
		if idx, err := b.memoryType(bits, host|vkMemoryPropertyHostCached); err == nil {
			return idx, nil
		}
	}

	return b.memoryType(bits, host)
}

// memoryType picks a memory type with all required property flags.
func (b *Backend) memoryType(bits, props uint32) (uint32, error) {
	for i := range b.memProp.MemoryTypeCount {
		t := b.memProp.MemoryTypes[i]
		if bits&(1<<uint(i)) != 0 && t.PropertyFlags&props == props {
			return i, nil
		}
	}

	return 0, ErrNoMemory
}

// init builds the render pass, pipeline, descriptor layout and resources.
func (b *Backend) init() error {
	rp, err := b.createRenderPass(vkImageLayoutTransferSrc, false)
	if err != nil {
		return err
	}

	b.renderPass = rp

	b.loadPass, err = b.createRenderPass(vkImageLayoutTransferSrc, true)
	if err != nil {
		return err
	}

	if pipelineErr := b.createPipeline(); pipelineErr != nil {
		return pipelineErr
	}

	if samplerErr := b.initSamplers(); samplerErr != nil {
		return samplerErr
	}

	if commandErr := b.initCommands(); commandErr != nil {
		return commandErr
	}

	b.onClose(b.destroySwapchain)
	b.onClose(b.destroyTarget)
	b.onClose(b.destroyBuffers)
	b.onClose(b.destroyTextures)

	blank, err := b.newTexture(1, 1, true)
	if err != nil {
		return err
	}

	b.blank = blank
	b.markDirty(blank, []byte{255, 255, 255, 255})

	if b.vboMin > 0 {
		return b.createVertexBuffer(b.vboMin)
	}

	return nil
}

// The shared graphics pipeline requires identical dependencies on every render target.
func (b *Backend) createRenderPass(final uint32, load bool) (uint64, error) {
	att := attachmentDescription{
		Format:        b.targetFmt,
		Samples:       vkSampleCount1,
		LoadOp:        vkAttachmentLoadClear,
		StoreOp:       vkAttachmentStoreStore,
		InitialLayout: vkImageLayoutUndefined,
		FinalLayout:   final,
	}
	if load {
		att.LoadOp = vkAttachmentLoadLoad
		att.InitialLayout = final
	}

	ref := attachmentReference{Attachment: 0, Layout: vkImageLayoutColorAttachment}
	sub := subpassDescription{
		PipelineBindPoint:    vkPipelineBindPointGraphics,
		ColorAttachmentCount: 1,
		PColorAttachments:    &ref,
	}
	deps := [2]subpassDependency{
		{
			SrcSubpass:    vkSubpassExternal,
			DstSubpass:    0,
			SrcStageMask:  vkPipelineStageAllCommands,
			DstStageMask:  vkPipelineStageColorOutput,
			SrcAccessMask: vkAccessMemoryWrite,
			DstAccessMask: vkAccessColorAttachmentRead | vkAccessColorAttachmentWrite,
		},
		{
			SrcSubpass:    0,
			DstSubpass:    vkSubpassExternal,
			SrcStageMask:  vkPipelineStageColorOutput,
			DstStageMask:  vkPipelineStageTransfer,
			SrcAccessMask: vkAccessColorAttachmentWrite,
			DstAccessMask: vkAccessTransferRead,
		},
	}
	ci := renderPassCreateInfo{
		SType:           stRenderPassCreateInfo,
		AttachmentCount: 1,
		PAttachments:    &att,
		SubpassCount:    1,
		PSubpasses:      &sub,
		DependencyCount: 2,
		PDependencies:   &deps[0],
	}

	var pass uint64

	if res := b.api.createRenderPass(b.dev, &ci, nil, &pass); res != 0 {
		return 0, fmt.Errorf("vulkan: render pass: %d", res)
	}

	b.onClose(func() { b.api.destroyRenderPass(b.dev, pass, nil) })

	return pass, nil
}

func (b *Backend) createPipelineLayout() error {
	a := b.api
	binding0 := descriptorSetLayoutBinding{
		Binding: 0, DescriptorType: vkDescriptorTypeCombinedImageSampler,
		DescriptorCount: 1, StageFlags: vkShaderStageFragment,
	}
	dl := descriptorSetLayoutCreateInfo{
		SType: stDescriptorSetLayoutCreateInfo, BindingCount: 1, PBindings: &binding0,
	}

	if res := a.createDescSetLayout(b.dev, &dl, nil, &b.descLayout); res != 0 {
		return fmt.Errorf("vulkan: descriptor set layout: %d", res)
	}

	b.onClose(func() { a.destroyDescSetLayout(b.dev, b.descLayout, nil) })

	pr := pushConstantRange{
		StageFlags: vkShaderStageVertex, Offset: 0, Size: pushBytes,
	}
	pl := pipelineLayoutCreateInfo{
		SType: stPipelineLayoutCreateInfo, SetLayoutCount: 1, PSetLayouts: &b.descLayout,
		PushConstantRangeCount: 1, PPushConstantRanges: &pr,
	}

	if res := a.createPipelineLayout(b.dev, &pl, nil, &b.layout); res != 0 {
		return fmt.Errorf("vulkan: pipeline layout: %d", res)
	}

	b.onClose(func() { a.destroyPipelineLayout(b.dev, b.layout, nil) })

	return nil
}

func (b *Backend) createPipeline() error {
	a := b.api
	gi := pipelineState()

	if err := b.createPipelineLayout(); err != nil {
		return err
	}

	vert, err := b.shaderModule(vertSPV)
	if err != nil {
		return err
	}
	defer a.destroyShaderModule(b.dev, vert, nil)

	frag, err := b.shaderModule(fragSPV)
	if err != nil {
		return err
	}
	defer a.destroyShaderModule(b.dev, frag, nil)

	main, _ := syscall.BytePtrFromString("main")
	stages := [2]pipelineShaderStageCreateInfo{
		{SType: stPipelineShaderStageCreateInfo, Stage: vkShaderStageVertex, Module: vert, PName: main},
		{SType: stPipelineShaderStageCreateInfo, Stage: vkShaderStageFragment, Module: frag, PName: main},
	}

	gi.StageCount = 2
	gi.PStages = &stages[0]
	gi.Layout = b.layout
	gi.RenderPass = b.renderPass

	if res := a.createGraphicsPipeline(b.dev, 0, 1, &gi, nil, &b.pipeline); res != 0 {
		return fmt.Errorf("vulkan: graphics pipeline: %d", res)
	}

	b.onClose(func() { a.destroyPipeline(b.dev, b.pipeline, nil) })

	return b.createLCDPipeline(&gi)
}

func (b *Backend) createLCDPipeline(gi *graphicsPipelineCreateInfo) error {
	a := b.api

	gi.PDynamicState.DynamicStateCount = 3

	blend := gi.PColorBlendState.PAttachments

	blend.SrcColorBlendFactor = vkBlendFactorConstantColor
	blend.DstColorBlendFactor = vkBlendFactorOneMinusSrcColor

	if res := a.createGraphicsPipeline(b.dev, 0, 1, gi, nil, &b.lcdPipeline); res != 0 {
		return fmt.Errorf("vulkan: LCD pipeline: %d", res)
	}

	b.onClose(func() { a.destroyPipeline(b.dev, b.lcdPipeline, nil) })

	return nil
}

// shaderModule uploads one SPIR-V blob.
func (b *Backend) shaderModule(code string) (uint64, error) {
	if len(code) == 0 || len(code)%4 != 0 {
		return 0, fmt.Errorf("vulkan: invalid SPIR-V size: %d", len(code))
	}

	words := make([]uint32, len(code)/4)
	for i := range words {
		words[i] = binary.LittleEndian.Uint32([]byte(code[i*4 : i*4+4]))
	}

	ci := shaderModuleCreateInfo{
		SType:    stShaderModuleCreateInfo,
		CodeSize: uintptr(len(code)),
		PCode:    &words[0],
	}

	var mod uint64

	if res := b.api.createShaderModule(b.dev, &ci, nil, &mod); res != 0 {
		return 0, fmt.Errorf("vulkan: shader module: %d", res)
	}

	return mod, nil
}

// texturePool grows independently of cache size because retired draws retain their sets.
func (b *Backend) texturePool() (*descriptorPool, error) {
	const poolSets = 256

	for _, p := range b.descPools {
		if p.live < poolSets {
			return p, nil
		}
	}

	poolSize := descriptorPoolSize{
		Type: vkDescriptorTypeCombinedImageSampler, DescriptorCount: poolSets,
	}
	pool := descriptorPoolCreateInfo{
		SType:         stDescriptorPoolCreateInfo,
		Flags:         vkDescriptorPoolFreeSet,
		MaxSets:       poolSets,
		PoolSizeCount: 1,
		PPoolSizes:    &poolSize,
	}
	p := new(descriptorPool)

	if res := b.api.createDescPool(b.dev, &pool, nil, &p.handle); res != 0 {
		return nil, fmt.Errorf("vulkan: descriptor pool: %d", res)
	}

	b.descPools = append(b.descPools, p)

	return p, nil
}

func (b *Backend) initSamplers() error {
	a := b.api

	for i, nearest := range []bool{true, false} {
		s := samplerCreateInfo{
			SType:        stSamplerCreateInfo,
			MagFilter:    vkFilterNearest,
			MinFilter:    vkFilterNearest,
			MipmapMode:   vkSamplerMipmapNearest,
			AddressModeU: vkSamplerAddressClampToEdge,
			AddressModeV: vkSamplerAddressClampToEdge,
			AddressModeW: vkSamplerAddressClampToEdge,
			MaxLod:       0,
		}
		if !nearest {
			s.MagFilter, s.MinFilter = vkFilterLinear, vkFilterLinear
		}

		if res := a.createSampler(b.dev, &s, nil, &b.samplers[i]); res != 0 {
			return fmt.Errorf("vulkan: sampler: %d", res)
		}

		sampler := b.samplers[i]
		b.onClose(func() { a.destroySampler(b.dev, sampler, nil) })
	}

	return nil
}

func (b *Backend) initCommands() error {
	a := b.api
	cp := commandPoolCreateInfo{SType: stCommandPoolCreateInfo, Flags: vkCommandPoolReset, QueueFamilyIndex: b.qfam}

	if res := a.createCommandPool(b.dev, &cp, nil, &b.cmdPool); res != 0 {
		return fmt.Errorf("vulkan: command pool: %d", res)
	}

	b.onClose(func() { a.destroyCommandPool(b.dev, b.cmdPool, nil) })

	alloc := commandBufferAllocateInfo{
		SType: stCommandBufferAllocateInfo, CommandPool: b.cmdPool,
		Level: vkCommandBufferPrimary, CommandBufferCount: 2,
	}
	cmds := [2]uint64{}

	if res := a.allocateCommandBufs(b.dev, &alloc, &cmds[0]); res != 0 {
		return fmt.Errorf("vulkan: command buffer: %d", res)
	}

	b.cmd, b.pcmd = cmds[0], cmds[1]

	fence := fenceCreateInfo{SType: stFenceCreateInfo}

	if res := a.createFence(b.dev, &fence, nil, &b.fence); res != 0 {
		return fmt.Errorf("vulkan: fence: %d", res)
	}

	b.onClose(func() { a.destroyFence(b.dev, b.fence, nil) })

	if res := a.createFence(b.dev, &fence, nil, &b.pfence); res != 0 {
		return fmt.Errorf("vulkan: present fence: %d", res)
	}

	b.onClose(func() { a.destroyFence(b.dev, b.pfence, nil) })

	return nil
}

func (b *Backend) supportsImmediate() bool {
	query := b.api.surfacePresentModes

	var count uint32

	if query == nil || query(b.phys, b.surface, &count, nil) != vkSuccess || count == 0 {
		return false
	}

	modes := make([]uint32, count)
	if query(b.phys, b.surface, &count, &modes[0]) != vkSuccess {
		return false
	}

	return slices.Contains(modes[:count], uint32(vkPresentModeImmediate))
}

// ensureSwapchain recreates the swapchain when the frame size or pacing changes.
func (b *Backend) ensureSwapchain(w, h int) error {
	if b.surface == 0 {
		return ErrNoWindowSurface
	}

	if b.swap != 0 && b.swapReqW == w && b.swapReqH == h {
		return nil
	}

	return b.createSwapchain(w, h)
}

// chooseFormat picks the surface format the render target uses too. Only the
// two UNORM layouts ReadFrame knows how to unpack are accepted, so a driver
// without them fails clearly instead of presenting a misread frame.
func (b *Backend) chooseFormat() (surfaceFormat, error) {
	a := b.api
	count := uint32(0)

	if res := a.surfaceFormats(b.phys, b.surface, &count, nil); res != 0 || count == 0 {
		return surfaceFormat{}, fmt.Errorf("%w: surface formats %d", ErrNoPresent, res)
	}

	formats := make([]surfaceFormat, count)
	if res := a.surfaceFormats(b.phys, b.surface, &count, &formats[0]); res != 0 {
		return surfaceFormat{}, fmt.Errorf("%w: surface formats %d", ErrNoPresent, res)
	}

	if b.direct != nil {
		for _, f := range formats[:count] {
			if f.Format == b.targetFmt && f.ColorSpace == vkColorSpaceSRGBNonlinear {
				return f, nil
			}
		}

		return surfaceFormat{}, ErrNoFormat
	}

	return pickSurfaceFormat(formats[:count])
}

// createSwapchain builds a FIFO swapchain for the surface, sized to the
// requested frame (or the surface's fixed extent when it has one).
func (b *Backend) createSwapchain(w, h int) error {
	a := b.api
	b.destroySwapchain()

	var caps surfaceCapabilities

	if res := a.surfaceCapabilities(b.phys, b.surface, &caps); res != 0 {
		return fmt.Errorf("%w: surface capabilities %d", ErrNoPresent, res)
	}

	f := surfaceFormat{Format: b.targetFmt, ColorSpace: b.swapColor}

	extent := extent2D{frame.Uint32(max(w, 1)), frame.Uint32(max(h, 1))}
	if caps.CurrentExtent.Width != vkQueueFamilyIgnore {
		extent = caps.CurrentExtent
	} else {
		extent.Width = clampu(extent.Width, caps.MinImageExtent.Width, caps.MaxImageExtent.Width)
		extent.Height = clampu(extent.Height, caps.MinImageExtent.Height, caps.MaxImageExtent.Height)
	}

	if extent.Width == 0 || extent.Height == 0 {
		// a minimized window has no extent: drop frames until it returns
		b.swapW, b.swapH, b.swapReqW, b.swapReqH = 0, 0, 0, 0

		return nil
	}

	ci := b.swapchainInfo(caps, f, extent)
	if b.direct != nil {
		if caps.SupportedUsageFlags&vkImageUsageColorAttachment == 0 || caps.SupportedTransforms&1 == 0 {
			return ErrNoPresent
		}

		ci.ImageUsage = vkImageUsageColorAttachment
		ci.PreTransform = 1 // Android handles display rotation for an identity transform.
	}

	if b.immediate {
		ci.PresentMode = vkPresentModeImmediate
	}

	if res := a.createSwapchain(b.dev, &ci, nil, &b.swap); res != 0 || b.swap == 0 {
		return fmt.Errorf("%w: vkCreateSwapchainKHR %d", ErrNoPresent, res)
	}

	return b.openSwapchainImages(w, h, extent)
}

func (b *Backend) openSwapchainImages(w, h int, extent extent2D) error {
	a := b.api

	var n uint32

	if res := a.getSwapchainImages(b.dev, b.swap, &n, nil); res != 0 || n == 0 {
		return fmt.Errorf("%w: swapchain images %d", ErrNoPresent, res)
	}

	imgs := make([]uint64, n)
	if res := a.getSwapchainImages(b.dev, b.swap, &n, &imgs[0]); res != 0 {
		return fmt.Errorf("%w: swapchain images %d", ErrNoPresent, res)
	}

	if err := b.createSwapchainSemaphores(n); err != nil {
		return err
	}

	b.swapImages = imgs[:n]
	b.swapLayout = make([]uint32, n)
	b.swapW, b.swapH = int(extent.Width), int(extent.Height)
	b.swapReqW, b.swapReqH = w, h

	if b.direct != nil {
		return b.createAttachments()
	}

	return nil
}

func (b *Backend) createAttachments() error {
	b.direct.images = make([]swapAttachment, len(b.swapImages))

	for i, img := range b.swapImages {
		t := &b.direct.images[i]
		view := colorViewInfo(img, b.targetFmt)

		if res := b.api.createImageView(b.dev, &view, nil, &t.view); res != vkSuccess {
			return fmt.Errorf("%w: swapchain view %d", ErrNoPresent, res)
		}

		fb := framebufferCreateInfo{
			SType: stFramebufferCreateInfo, RenderPass: b.directPass,
			AttachmentCount: 1, PAttachments: &t.view,
			Width: frame.Uint32(b.swapW), Height: frame.Uint32(b.swapH), Layers: 1,
		}
		if res := b.api.createFramebuffer(b.dev, &fb, nil, &t.fb); res != vkSuccess {
			return fmt.Errorf("%w: swapchain framebuffer %d", ErrNoPresent, res)
		}
	}

	return nil
}

func (b *Backend) createSwapchainSemaphores(n uint32) error {
	a := b.api
	sem := semaphoreCreateInfo{SType: stSemaphoreCreateInfo}

	if res := a.createSemaphore(b.dev, &sem, nil, &b.acquireSem); res != 0 {
		return fmt.Errorf("%w: acquire semaphore %d", ErrNoPresent, res)
	}

	b.renderSems = make([]uint64, n)
	for i := range b.renderSems {
		if res := a.createSemaphore(b.dev, &sem, nil, &b.renderSems[i]); res != 0 {
			return fmt.Errorf("%w: render semaphore %d", ErrNoPresent, res)
		}
	}

	return nil
}

// destroySwapchain releases the images and per-image semaphores.
func (b *Backend) destroySwapchain() {
	a := b.api
	if a == nil {
		return
	}

	// the presentation engine may still hold semaphores or images
	if b.dev != 0 && a.deviceReady {
		a.deviceWaitIdle(b.dev)
	}

	if b.direct != nil {
		for _, t := range b.direct.images {
			if t.fb != 0 {
				a.destroyFramebuffer(b.dev, t.fb, nil)
			}

			if t.view != 0 {
				a.destroyImageView(b.dev, t.view, nil)
			}
		}

		b.direct.images = nil
		b.direct.index = -1
	}

	if b.swap != 0 && a.destroySwapchain != nil {
		a.destroySwapchain(b.dev, b.swap, nil)
	}

	for _, s := range b.renderSems {
		if s != 0 && a.destroySemaphore != nil {
			a.destroySemaphore(b.dev, s, nil)
		}
	}

	if b.acquireSem != 0 && a.destroySemaphore != nil {
		a.destroySemaphore(b.dev, b.acquireSem, nil)
	}

	b.swap = 0
	b.swapImages = nil
	b.swapLayout = nil
	b.renderSems = nil
	b.acquireSem = 0
	b.swapW, b.swapH, b.swapReqW, b.swapReqH = 0, 0, 0, 0
}

// acquireImage gets the next swapchain image, recreating on out-of-date.
func (b *Backend) acquireImage() (int, error) {
	for range 2 {
		var idx uint32

		res := b.api.acquireNextImage(b.dev, b.swap, uint64(fenceTimeout), b.acquireSem, 0, &idx)

		if res == vkErrorOutOfDate && b.direct == nil {
			// no image was acquired, so the semaphore stays unsignaled
			if err := b.createSwapchain(b.fw, b.fh); err != nil {
				return 0, err
			}

			continue
		}

		if res != vkSuccess && res != vkSuboptimal {
			return 0, fmt.Errorf("%w: vkAcquireNextImageKHR %d", ErrPresent, res)
		}

		// SUBOPTIMAL still hands back a usable image (and signals the
		// semaphore), so present it; the next size change rebuilds.
		if int(idx) >= len(b.swapImages) {
			return 0, ErrPresent
		}

		return int(idx), nil
	}

	return 0, fmt.Errorf("%w: no swapchain image", ErrPresent)
}

// swapBarrier transitions a swapchain image between present usage and the
// transfer copy.
func (b *Backend) swapBarrier(img uint64, from, to uint32) imageMemoryBarrier {
	src, dst := uint32(0), uint32(0)

	switch from {
	case vkImageLayoutTransferDst:
		src = vkAccessTransferWrite
	case vkImageLayoutPresentSrc:
		src = vkAccessMemoryRead
	}

	switch to {
	case vkImageLayoutTransferDst:
		dst = vkAccessTransferWrite
	case vkImageLayoutPresentSrc:
		dst = vkAccessMemoryRead
	}

	return imageMemoryBarrier{
		SType:         stImageMemoryBarrier,
		SrcAccessMask: src,
		DstAccessMask: dst,
		OldLayout:     from,
		NewLayout:     to,
		Image:         img,
		SubresourceRange: imageSubresourceRange{
			AspectMask: vkImageAspectColor, LevelCount: 1, LayerCount: 1,
		},
	}
}

// copyToSwapchain blits the offscreen frame into image idx and leaves it in
// the present layout. Equal sizes copy 1:1; a clamped extent scales.
func (b *Backend) copyToSwapchain(idx int) error {
	a := b.api
	if res := a.resetCommandBuffer(b.pcmd, 0); res != 0 {
		return fmt.Errorf("vulkan: reset present buffer: %d", res)
	}

	begin := commandBufferBeginInfo{SType: stCommandBufferBeginInfo, Flags: vkCommandBufferOneTime}
	if res := a.beginCommandBuffer(b.pcmd, &begin); res != 0 {
		return fmt.Errorf("vulkan: begin present buffer: %d", res)
	}

	img := b.swapImages[idx]
	barrier := b.swapBarrier(img, b.swapLayout[idx], vkImageLayoutTransferDst)
	a.cmdPipelineBarrier(b.pcmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands,
		0, 0, nil, 0, nil, 1, &barrier)

	b.recordSwapTransfer(img)

	barrier = b.swapBarrier(img, vkImageLayoutTransferDst, vkImageLayoutPresentSrc)
	a.cmdPipelineBarrier(b.pcmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands,
		0, 0, nil, 0, nil, 1, &barrier)

	if res := a.endCommandBuffer(b.pcmd); res != 0 {
		return fmt.Errorf("vulkan: end present buffer: %d", res)
	}

	b.swapLayout[idx] = vkImageLayoutPresentSrc

	return b.submitPresent(idx)
}

func (b *Backend) recordSwapTransfer(img uint64) {
	a := b.api
	sub := imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1}
	srcW, srcH := b.fw, b.fh
	dstW, dstH := b.swapW, b.swapH

	if srcW == dstW && srcH == dstH {
		region := imageCopy2{
			SType: stImageCopy2, SrcSubresource: sub, DstSubresource: sub,
			Extent: extent3D{frame.Uint32(srcW), frame.Uint32(srcH), 1},
		}
		ci := copyImageInfo2{
			SType:          stCopyImageInfo2,
			SrcImage:       b.image,
			SrcImageLayout: vkImageLayoutTransferSrc,
			DstImage:       img,
			DstImageLayout: vkImageLayoutTransferDst,
			RegionCount:    1,
			PRegions:       &region,
		}
		a.cmdCopyImage2(b.pcmd, &ci)
	} else {
		blit := imageBlit2{
			SType: stImageBlit2, SrcSubresource: sub,
			SrcOffsets:     [2]offset3D{{}, {X: frame.Int32(srcW), Y: frame.Int32(srcH), Z: 1}},
			DstSubresource: sub,
			DstOffsets:     [2]offset3D{{}, {X: frame.Int32(dstW), Y: frame.Int32(dstH), Z: 1}},
		}
		ci := blitImageInfo2{
			SType:          stBlitImageInfo2,
			SrcImage:       b.image,
			SrcImageLayout: vkImageLayoutTransferSrc,
			DstImage:       img,
			DstImageLayout: vkImageLayoutTransferDst,
			RegionCount:    1,
			PRegions:       &blit,
			Filter:         vkFilterLinear,
		}
		a.cmdBlitImage2(b.pcmd, &ci)
	}
}

func (b *Backend) submitPresent(idx int) error {
	a := b.api
	wait := b.acquireSem
	stage := uint32(vkPipelineStageTransfer)
	cmd := b.pcmd

	if b.direct != nil {
		stage = vkPipelineStageAllCommands
		cmd = b.cmd
	}

	sig := b.renderSems[idx]
	submit := submitInfo{
		SType:                stSubmitInfo,
		WaitSemaphoreCount:   1,
		PWaitSemaphores:      &wait,
		PWaitDstStageMask:    &stage,
		CommandBufferCount:   1,
		PCommandBuffers:      &cmd,
		SignalSemaphoreCount: 1,
		PSignalSemaphores:    &sig,
	}

	if res := a.queueSubmit(b.queue, 1, &submit, b.pfence); res != 0 {
		return fmt.Errorf("vulkan: present submit: %d", res)
	}

	b.waitFence(&b.pfence)

	return b.Err()
}

// presentImage queues image idx with its render-finished semaphore on the
// present family's queue.
func (b *Backend) presentImage(idx int) int32 {
	swap := b.swap
	sem := b.renderSems[idx]
	index := frame.Uint32(idx)
	pi := presentInfo{
		SType:              stPresentInfoKHR,
		WaitSemaphoreCount: 1,
		PWaitSemaphores:    &sem,
		SwapchainCount:     1,
		PSwapchains:        &swap,
		PImageIndices:      &index,
	}

	return b.api.queuePresent(b.presentQueue(), &pi)
}

func (b *Backend) swapchainInfo(caps surfaceCapabilities, f surfaceFormat, extent extent2D) swapchainCreateInfo {
	images := caps.MinImageCount + 1
	if caps.MaxImageCount > 0 && images > caps.MaxImageCount {
		images = caps.MaxImageCount
	}

	usage := uint32(vkImageUsageTransferDst)
	if caps.SupportedUsageFlags&vkImageUsageColorAttachment != 0 {
		usage |= vkImageUsageColorAttachment
	}

	alpha := uint32(vkCompositeAlphaOpaque)
	if caps.SupportedCompositeAlpha&vkCompositeAlphaOpaque == 0 {
		alpha = vkCompositeAlphaInherit
	}

	sharing := uint32(vkSharingModeExclusive)
	fams := [2]uint32{b.qfam, b.pfam}
	famCount := uint32(0)

	var famPtr *uint32

	if b.qfam != b.pfam {
		sharing = vkSharingModeConcurrent
		famCount = 2
		famPtr = &fams[0]
	}

	return swapchainCreateInfo{
		SType:                 stSwapchainCreateInfoKHR,
		Surface:               b.surface,
		MinImageCount:         images,
		ImageFormat:           f.Format,
		ImageColorSpace:       f.ColorSpace,
		ImageExtent:           extent,
		ImageArrayLayers:      1,
		ImageUsage:            usage,
		ImageSharingMode:      sharing,
		QueueFamilyIndexCount: famCount,
		PQueueFamilyIndices:   famPtr,
		PreTransform:          caps.CurrentTransform,
		CompositeAlpha:        alpha,
		PresentMode:           vkPresentModeFifo,
		Clipped:               1,
	}
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	tex, err := b.makeTexture(w, h, false, vkImageUsageColorAttachment)
	if err != nil {
		return nil, err
	}

	return &surface{b, tex}, nil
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

	img := colorImageInfo(w, h, vkFormatRGBA8UNorm, vkImageUsageSampled|vkImageUsageTransferDst|usage)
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

	view := colorViewInfo(t.image, vkFormatRGBA8UNorm)
	if res := a.createImageView(b.dev, &view, nil, &t.view); res != 0 {
		return nil, fmt.Errorf("vulkan: texture view: %d", res)
	}

	samp := b.samplers[0]
	if !nearest {
		samp = b.samplers[1]
	}

	if err := b.allocateTextureSet(t, samp); err != nil {
		return nil, err
	}

	return t, nil
}

func (b *Backend) allocateTextureSet(t *texture, sampler uint64) error {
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

	info := descriptorImageInfo{
		Sampler: sampler, ImageView: t.view, ImageLayout: vkImageLayoutShaderReadOnly,
	}
	write := writeDescriptorSet{
		SType:           stWriteDescriptorSet,
		DstSet:          t.set,
		DstBinding:      0,
		DescriptorCount: 1,
		DescriptorType:  vkDescriptorTypeCombinedImageSampler,
		PImageInfo:      &info,
	}
	b.api.updateDescSets(b.dev, 1, &write, 0, nil)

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

		if len(t.dirty) > math.MaxInt-total {
			b.err = errors.New("vulkan: staging size overflow")

			return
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

	staged := b.staging.bytes()
	for _, j := range jobs {
		copy(staged[j.off:], j.t.dirty)
	}

	for _, j := range jobs {
		b.recordTextureUpload(j.t, j.off)
	}
}

func (b *Backend) recordTextureUpload(t *texture, off int) {
	a := b.api
	barrier := b.imageBarrier(t.image, t.layout, vkImageLayoutTransferDst)
	a.cmdPipelineBarrier(b.cmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands,
		0, 0, nil, 0, nil, 1, &barrier)

	r := t.dirtyRect
	if r[2] <= 0 || r[3] <= 0 {
		r = [4]int{0, 0, t.w, t.h}
	}

	region := bufferImageCopy{
		SType:            stBufferImageCopy2,
		BufferOffset:     deviceSize(off),
		ImageSubresource: imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1},
		ImageOffset:      offset3D{X: frame.Int32(r[0]), Y: frame.Int32(r[1])},
		ImageExtent:      extent3D{frame.Uint32(r[2]), frame.Uint32(r[3]), 1},
	}
	copyInfo := copyBufferToImageInfo2{
		SType:          stCopyBufferToImageInfo2,
		SrcBuffer:      b.staging.handle,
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

// ensureStaging grows the mapped staging buffer to at least size bytes.
func (b *Backend) ensureStaging(size int) error {
	if size <= b.staging.size {
		return nil
	}

	b.freeBuffer(&b.staging)

	var err error

	b.staging, err = b.newMappedBuffer(size, vkBufferUsageTransferSrc)

	return err
}

// imageBarrier builds a layout transition with the coarse all-commands scope.
func (b *Backend) imageBarrier(handle uint64, from, to uint32) imageMemoryBarrier {
	return imageMemoryBarrier{
		SType:         stImageMemoryBarrier,
		SrcAccessMask: vkAccessMemoryWrite,
		DstAccessMask: vkAccessMemoryRead | vkAccessMemoryWrite,
		OldLayout:     from,
		NewLayout:     to,
		Image:         handle,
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
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex *gpu.Texture, flags int, ox, oy float32) {
	if b.closed || b.err != nil || len(vtx) == 0 || len(idx) < 3 {
		return
	}

	slot := frame.BlankTexture
	if tex != nil {
		slot = b.meshSlot(tex, flags)
		if slot < 0 {
			return
		}
	}

	b.batch.Mesh(vtx, idx, slot, ox, oy)
}

func (b *Backend) meshSlot(id *gpu.Texture, flags int) int {
	w, h, data, gen, err := frame.MeshTexture(id, b.maxTexDim)
	if err != nil {
		b.err = fmt.Errorf("vulkan: %w", err)

		return -1
	}

	nearest := flags&gpu.MeshNearest != 0
	k := frame.MeshKey{ID: weak.Make(id), Nearest: nearest}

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

	k := b.batch.TextKey(text, size)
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

// makeText rasterizes one string with text.Resources.PrepareText and uploads its mask.
func (b *Backend) makeText(k frame.TextKey) *textEntry {
	run, _ := b.batch.TextResources().PrepareText(k.Family, k.Flags, k.Size, k.Text)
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

	b.images.Each(func(k frame.ImageKey, e *entry) {
		if remap[e.slot] < 0 {
			b.images.Delete(k)

			return
		}

		e.slot = remap[e.slot]
	})
	b.texts.Each(func(_ frame.TextKey, e *textEntry) {
		if remap[e.slot] >= 0 {
			e.slot = remap[e.slot]
		}
	})
	b.meshes.Each(func(_ frame.MeshKey, e *entry) {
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

	volatile := img.Key == (gpu.PixmapKey{})
	nearest := flags&gpu.ImageNearest != 0
	k := frame.ImageKeyOf(img, nearest)

	// Keep uintptr cache keys from aliasing recycled storage before submission.
	if volatile {
		if len(img.PX) > 0 {
			b.volatilePixels = append(b.volatilePixels, &img.PX[0])
		} else if len(img.NV12) > 0 {
			b.volatilePixels = append(b.volatilePixels, &img.NV12[0])
		}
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

// bytesToString trims a fixed-size NUL-terminated buffer.
func bytesToString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}

	return string(b)
}

//go:build linux && !js

// The Vulkan presenter: instance, device, offscreen target and readback,
// plus an optional X11 surface/swapchain (Config.Display) that Present
// copies each finished frame into. Without a display it is headless.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"encoding/binary"
	"fmt"
	"slices"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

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
	lib                      uintptr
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

	surface   uint64
	swap      uint64
	immediate bool

	swapFmt    uint32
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
	readBuf   uint64
	readMem   uint64
	readPtr   unsafe.Pointer

	vbo      uint64
	vboMem   uint64
	vboPtr   unsafe.Pointer
	vboCap   int
	vboMin   int
	vboRetry time.Time

	staging    uint64
	stagingMem uint64
	stagingPtr unsafe.Pointer
	stagingCap int

	maxTexDim  int
	textures   []*texture
	pending    []retired
	slotsDirty bool
	images     *frame.Cache[imageKey, *entry]
	meshes     *frame.Cache[meshKey, *entry]
	blank      *texture

	texts     *frame.Cache[textKey, *textEntry]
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
		api: a, lib: lib,
		images:    frame.NewCache[imageKey, *entry](cfg.MaxTextures),
		meshes:    frame.NewCache[meshKey, *entry](cfg.MaxTextures),
		texts:     frame.NewCache[textKey, *textEntry](cfg.MaxTextures),
		textAvail: !cfg.NoText, atlasSize: cfg.AtlasSize, atlasBytes: cfg.AtlasBytes,
		targetFmt: vkFormatBGRA8UNorm, vboMin: cfg.VertexBytes,
	}
	b.onClose(func() { _ = purego.Dlclose(lib) })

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

// FrameSize returns the offscreen target size of the last frame.
func (b *Backend) FrameSize() (int, int) {
	return b.fw, b.fh
}

// Close releases every Vulkan object and turns the Sink into a no-op.
func (b *Backend) Close() {
	b.dispose()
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

	if props.APIVersion < vkVersion(1, 3) {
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

	for _, v := range slices.Backward(b.cleanup) {
		v()
	}

	b.cleanup = nil
	b.dev, b.inst, b.surface, b.lib = 0, 0, 0, 0
	b.textures = nil
	b.images = nil
	b.meshes = nil
	b.texts = nil
	b.sink = &gpu.FuncSink{}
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

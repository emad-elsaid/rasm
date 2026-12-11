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
	"math"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/webgl"
)

// vertexBytes is the shared interleaved stride: 8 float32 as
// webgl/batch.go lays it out.
const vertexBytes = 8 * 4

// pushBytes is the vertex shader's push constant: the viewport size.
const pushBytes = 8

// Subpass dependency constants for the single color attachment.
const (
	vkSubpassExternal            = 0xFFFFFFFF
	vkPipelineStageColorOutput   = 0x00000400
	vkPipelineStageTransfer      = 0x00001000
	vkAccessColorAttachmentWrite = 0x00000100
	vkAccessTransferRead         = 0x00000800
	vkDescriptorPoolFreeSet      = 0x0001
)

// Backend is the headless Vulkan presenter of a gpu.Sink stream.
type Backend struct {
	api  *api
	lib  uintptr
	info Info

	inst    uint64
	phys    uint64
	dev     uint64
	queue   uint64
	qfam    uint32
	pfam    uint32
	memProp physicalDeviceMemoryProperties

	cmdPool uint64
	cmd     uint64
	fence   uint64

	surface uint64
	swap    uint64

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

	renderPass uint64
	layout     uint64
	pipeline   uint64
	descLayout uint64
	descPool   uint64
	samplers   [2]uint64 // 0 nearest, 1 linear

	image     uint64
	imageMem  uint64
	imageView uint64
	fb        uint64
	readBuf   uint64
	readMem   uint64
	readPtr   unsafe.Pointer

	vbo    uint64
	vboMem uint64
	vboPtr unsafe.Pointer
	vboCap int
	vboMin int

	staging    uint64
	stagingMem uint64
	stagingPtr unsafe.Pointer
	stagingCap int

	maxTex     int
	maxTexDim  int
	textures   []*texture
	pending    []retired
	slotsDirty bool
	images     map[imageKey]int
	imageKeys  []imageKey
	meshes     map[meshKey]*meshEntry
	meshOrder  []meshKey
	blank      *texture

	texts     map[textKey]*textEntry
	textOrder []textKey
	textAvail bool

	atlas      *webgl.GlyphAtlas
	atlasPages []vkAtlasPage
	atlasGen   uint
	atlasSize  int

	batch webgl.Builder
	sink  gpu.Sink
	caps  gpu.Capabilities

	fw, fh int
	closed bool
	err    error

	debugMsg uint64
	debugCb  uintptr
}

// texture is one sampled image plus its descriptor set.
type texture struct {
	image     uint64
	mem       uint64
	view      uint64
	set       uint64
	w, h      int
	layout    uint32
	dirty     []byte
	dirtyRect [4]int // pending upload rect x, y, w, h; zero means full
}

// textKey identifies one cached glyph run.
type textKey struct {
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

// meshEntry is an uploaded mesh texture and the generation it came from.
type meshEntry struct {
	slot int
	gen  uint32
}

// vkAtlasPage is one uploaded glyph-atlas page and its generation.
type vkAtlasPage struct {
	tex  *texture
	slot int
	gen  uint32
}

// New creates a headless Vulkan backend with the default config.
func New() (*Backend, error) { return NewWithConfig(Config{}) }

// NewWithConfig creates the instance, device and pipeline, then probes the
// optional headless surface. The frame size comes from Sink.BeginFrame.
func NewWithConfig(cfg Config) (*Backend, error) {
	if cfg.MaxTextures <= 0 {
		cfg.MaxTextures = defaultMaxTextures
	}
	a, lib, err := loadVulkan()
	if err != nil {
		return nil, err
	}
	b := &Backend{api: a, lib: lib, maxTex: cfg.MaxTextures, images: map[imageKey]int{},
		meshes: map[meshKey]*meshEntry{}, texts: map[textKey]*textEntry{}, textAvail: !cfg.NoText,
		atlasSize: cfg.AtlasSize,
		targetFmt: vkFormatRGBA8UNorm, vboMin: cfg.VertexBytes}
	ok := false
	defer func() {
		if !ok {
			b.dispose()
		}
	}()

	ir, err := newInstance(a, cfg.Display != 0, cfg.Validation)
	if err != nil {
		return nil, err
	}
	inst := ir.inst
	b.inst = inst
	b.info.HeadlessSurface = ir.headless
	b.info.Validation = ir.validated
	if ir.debug {
		if err := b.startDebugMessenger(); err != nil {
			return nil, err
		}
	}

	if cfg.Display != 0 {
		surface, err := createXlibSurface(a, inst, cfg.Display, cfg.Window)
		if err != nil {
			return nil, err
		}
		b.surface = surface
		b.info.Surface = true
	}

	phys, qfam, pfam, props, err := pickDevice(a, inst, b.surface)
	if err != nil {
		return nil, err
	}
	b.phys, b.qfam, b.pfam = phys, qfam, pfam
	if props.APIVersion < vkVersion(1, 3) {
		return nil, fmt.Errorf("%w: device reports %d.%d", ErrNoVersion,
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
		return nil, err
	}
	if b.surface != 0 {
		// render into the surface's format so the present copy is a byte copy
		f, err := b.chooseFormat()
		if err != nil {
			return nil, err
		}
		b.targetFmt, b.swapColor = f.Format, f.ColorSpace
	}
	if err := b.init(); err != nil {
		return nil, err
	}
	if cfg.Width > 0 && cfg.Height > 0 {
		if err := b.resize(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
		if b.surface != 0 {
			if err := b.ensureSwapchain(cfg.Width, cfg.Height); err != nil {
				return nil, err
			}
		}
	}
	b.initSink()
	ok = true
	return b, nil
}

// newInstance creates the instance. wantSurface enables VK_KHR_surface and
// VK_KHR_xlib_surface, failing with ErrNoSurface when the loader lacks them.
// Without it the loader's VK_EXT_headless_surface is probed, but the frame
// path stays offscreen. validation enables VK_LAYER_KHRONOS_validation when
// it is installed, plus VK_EXT_debug_utils when present.
func newInstance(a *api, wantSurface, validation bool) (instanceResult, error) {
	var count uint32
	if res := a.enumInstExt(nil, &count, nil); res != 0 {
		return instanceResult{}, fmt.Errorf("%w: enumerate instance extensions: %d", ErrNoVulkan, res)
	}
	exts := make([]extensionProperties, count)
	if count > 0 {
		if res := a.enumInstExt(nil, &count, &exts[0]); res != 0 {
			return instanceResult{}, fmt.Errorf("%w: enumerate instance extensions: %d", ErrNoVulkan, res)
		}
	}
	has := map[string]bool{}
	for _, e := range exts {
		has[bytesToString(e.Name[:])] = true
	}
	hasHeadless := has["VK_EXT_headless_surface"]
	if wantSurface && (!has["VK_KHR_surface"] || !has["VK_KHR_xlib_surface"]) {
		return instanceResult{}, fmt.Errorf("%w: VK_KHR_surface/VK_KHR_xlib_surface", ErrNoSurface)
	}
	// The validation layer is optional: no layer, no noise.
	useValidation := validation && hasLayer(a, "VK_LAYER_KHRONOS_validation")
	useDebug := useValidation && has["VK_EXT_debug_utils"]

	appName, _ := syscall.BytePtrFromString("bui-go")
	engineName, _ := syscall.BytePtrFromString("bui-go vulkan")
	app := applicationInfo{
		SType:              stApplicationInfo,
		PApplicationName:   appName,
		ApplicationVersion: 1,
		PEngineName:        engineName,
		EngineVersion:      1,
		APIVersion:         vkVersion(1, 3),
	}
	ci := instanceCreateInfo{SType: stInstanceCreateInfo, PApplicationInfo: &app}

	var namePtr []*byte
	var names []unsafe.Pointer
	addExt := func(name string) {
		cs, _ := syscall.BytePtrFromString(name)
		namePtr = append(namePtr, cs)
		names = append(names, unsafe.Pointer(cs))
	}
	if wantSurface {
		addExt("VK_KHR_surface")
		addExt("VK_KHR_xlib_surface")
	} else if hasHeadless {
		addExt("VK_EXT_headless_surface")
	}
	if useDebug {
		addExt("VK_EXT_debug_utils")
	}
	if len(names) > 0 {
		ci.EnabledExtensionCount = uint32(len(names))
		ci.PPEnabledExtensionNames = &names[0]
	}
	var layerPtr []*byte
	var layerNames []unsafe.Pointer
	if useValidation {
		cs, _ := syscall.BytePtrFromString("VK_LAYER_KHRONOS_validation")
		layerPtr = append(layerPtr, cs)
		layerNames = append(layerNames, unsafe.Pointer(cs))
		ci.EnabledLayerCount = 1
		ci.PPEnabledLayerNames = &layerNames[0]
	}
	var inst uint64
	res := a.createInstance(&ci, nil, &inst)
	runtime.KeepAlive(namePtr)
	runtime.KeepAlive(names)
	runtime.KeepAlive(layerPtr)
	runtime.KeepAlive(layerNames)
	if res != 0 && hasHeadless && !wantSurface {
		// The loader lists the extension but the driver may refuse it.
		ci.EnabledExtensionCount = 0
		ci.PPEnabledExtensionNames = nil
		res = a.createInstance(&ci, nil, &inst)
		hasHeadless = false
	}
	if res != 0 {
		return instanceResult{}, fmt.Errorf("%w: vkCreateInstance %d", ErrNoInstance, res)
	}
	if err := a.bindInstance(inst); err != nil {
		a.destroyInstance(inst, nil)
		return instanceResult{}, err
	}
	r := instanceResult{inst: inst, validated: useValidation, debug: useDebug}
	if wantSurface {
		return r, nil
	}
	if hasHeadless && a.createHeadlessSurface != nil {
		hs := headlessSurfaceCreateInfoEXT{SType: stHeadlessSurfaceCreateInfoEXT}
		var surface uint64
		if res := a.createHeadlessSurface(inst, &hs, nil, &surface); res == 0 && surface != 0 {
			a.destroySurface(inst, surface, nil)
		} else {
			hasHeadless = false
		}
	} else {
		hasHeadless = false
	}
	r.headless = hasHeadless
	return r, nil
}

// instanceResult is what newInstance reports about the created instance.
type instanceResult struct {
	inst      uint64
	headless  bool
	validated bool
	debug     bool
}

// hasLayer reports whether the loader advertises an instance layer.
func hasLayer(a *api, name string) bool {
	if a.enumInstLayers == nil {
		return false
	}
	var count uint32
	if res := a.enumInstLayers(&count, nil); res != 0 || count == 0 {
		return false
	}
	layers := make([]layerProperties, count)
	if res := a.enumInstLayers(&count, &layers[0]); res != 0 {
		return false
	}
	for _, l := range layers[:count] {
		if bytesToString(l.LayerName[:]) == name {
			return true
		}
	}
	return false
}

// startDebugMessenger hooks validation output to stderr.
func (b *Backend) startDebugMessenger() error {
	a := b.api
	if a.createDebugMessenger == nil {
		return nil
	}
	b.debugCb = purego.NewCallback(debugCallback)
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
	return nil
}

// debugCallback prints one validation message; the info level stays quiet.
func debugCallback(severity, types uint32, data, _ unsafe.Pointer) uint32 {
	if data == nil {
		return 0
	}
	cd := (*debugCallbackData)(data)
	level := "warning"
	if severity&debugSeverityError != 0 {
		level = "error"
	}
	kind := "validation"
	if types&debugTypePerformance != 0 {
		kind = "performance"
	} else if types&debugTypeGeneral != 0 {
		kind = "general"
	}
	fmt.Fprintf(os.Stderr, "vulkan %s %s: %s\n", level, kind, cString(cd.PMessage))
	return 0
}

// cString reads a NUL-terminated C string.
func cString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
		if n >= 4096 {
			break
		}
	}
	return string(unsafe.Slice(p, n))
}

// createXlibSurface makes the window surface for an Xlib Display*.
func createXlibSurface(a *api, inst uint64, dpy, window uintptr) (uint64, error) {
	if a.createXlibSurface == nil {
		return 0, fmt.Errorf("%w: VK_KHR_xlib_surface", ErrNoSurface)
	}
	ci := xlibSurfaceCreateInfoKHR{
		SType: stXlibSurfaceCreateInfoKHR, Dpy: dpy, Window: window,
	}
	var surface uint64
	if res := a.createXlibSurface(inst, &ci, nil, &surface); res != 0 || surface == 0 {
		return 0, fmt.Errorf("%w: vkCreateXlibSurfaceKHR %d", ErrNoSurface, res)
	}
	return surface, nil
}

// vkVersion packs a Vulkan version.
func vkVersion(major, minor uint32) uint32 { return major<<22 | minor<<12 }

// pickDevice returns the first physical device with a graphics queue and,
// when a surface is attached, a queue family that can present to it.
func pickDevice(a *api, inst, surface uint64) (uint64, uint32, uint32, physicalDeviceProperties, error) {
	var count uint32
	if res := a.enumeratePhysicalDevices(inst, &count, nil); res != 0 {
		return 0, 0, 0, physicalDeviceProperties{}, fmt.Errorf("%w: enumerate devices: %d", ErrNoDevice, res)
	}
	if count == 0 {
		return 0, 0, 0, physicalDeviceProperties{}, ErrNoDevice
	}
	devices := make([]uint64, count)
	if res := a.enumeratePhysicalDevices(inst, &count, &devices[0]); res != 0 {
		return 0, 0, 0, physicalDeviceProperties{}, fmt.Errorf("%w: enumerate devices: %d", ErrNoDevice, res)
	}
	sawGraphics := false
	for _, phys := range devices[:count] {
		families := queueFamilies(a, phys)
		for i, f := range families {
			if f.QueueFlags&vkQueueGraphics == 0 || f.QueueCount == 0 {
				continue
			}
			sawGraphics = true
			pfam, ok := presentFamily(a, phys, surface, families)
			if !ok {
				continue
			}
			var props physicalDeviceProperties
			a.physicalDeviceProperties(phys, &props)
			return phys, uint32(i), pfam, props, nil
		}
	}
	if sawGraphics && surface != 0 {
		return 0, 0, 0, physicalDeviceProperties{}, ErrNoPresent
	}
	return 0, 0, 0, physicalDeviceProperties{}, ErrNoQueue
}

// presentFamily picks a queue family that can present to the surface; with
// no surface every family is "presentable" on paper.
func presentFamily(a *api, phys, surface uint64, families []queueFamilyProperties) (uint32, bool) {
	if surface == 0 {
		return 0, true
	}
	if a.surfaceSupport == nil {
		return 0, false
	}
	for i := range families {
		var supported uint32
		if res := a.surfaceSupport(phys, uint32(i), surface, &supported); res == 0 && supported != 0 {
			return uint32(i), true
		}
	}
	return 0, false
}

// queueFamilies returns a device's queue family properties.
func queueFamilies(a *api, phys uint64) []queueFamilyProperties {
	var count uint32
	a.queueFamilyProperties(phys, &count, nil)
	if count == 0 {
		return nil
	}
	families := make([]queueFamilyProperties, count)
	a.queueFamilyProperties(phys, &count, &families[0])
	return families[:count]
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
		QueueCreateInfoCount: uint32(len(qcis)),
		PQueueCreateInfos:    &qcis[0],
	}
	var extPtr []*byte
	var extNames []unsafe.Pointer
	if b.surface != 0 {
		for _, name := range []string{"VK_KHR_swapchain"} {
			cs, _ := syscall.BytePtrFromString(name)
			extPtr = append(extPtr, cs)
			extNames = append(extNames, unsafe.Pointer(cs))
		}
		ci.EnabledExtensionCount = uint32(len(extNames))
		ci.PPEnabledExtensionNames = &extNames[0]
	}
	if res := b.api.createDevice(b.phys, &ci, nil, &b.dev); res != 0 {
		return fmt.Errorf("vulkan: vkCreateDevice: %d", res)
	}
	runtime.KeepAlive(extPtr)
	runtime.KeepAlive(extNames)
	if err := b.api.bindDevice(b.dev); err != nil {
		return err
	}
	if b.surface != 0 && b.api.createSwapchain == nil {
		return fmt.Errorf("%w: VK_KHR_swapchain", ErrNoPresent)
	}
	b.api.getDeviceQueue(b.dev, b.qfam, 0, &b.queue)
	b.api.memoryProperties(b.phys, &b.memProp)
	return nil
}

// init builds the render pass, pipeline, descriptor layout and resources.
func (b *Backend) init() error {
	a := b.api
	if err := b.createRenderPass(); err != nil {
		return err
	}
	if err := b.createPipeline(); err != nil {
		return err
	}
	// every live texture owns a set; a frame that churns the caches allocates
	// one per new texture until the frame's fence frees the evicted ones.
	poolSets := uint32(b.maxTex*4 + 16)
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
	if res := a.createDescPool(b.dev, &pool, nil, &b.descPool); res != 0 {
		return fmt.Errorf("vulkan: descriptor pool: %d", res)
	}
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
	}

	cp := commandPoolCreateInfo{SType: stCommandPoolCreateInfo, Flags: vkCommandPoolReset, QueueFamilyIndex: b.qfam}
	if res := a.createCommandPool(b.dev, &cp, nil, &b.cmdPool); res != 0 {
		return fmt.Errorf("vulkan: command pool: %d", res)
	}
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
	if res := a.createFence(b.dev, &fence, nil, &b.pfence); res != 0 {
		return fmt.Errorf("vulkan: present fence: %d", res)
	}

	blank, err := b.newTexture(1, 1, true)
	if err != nil {
		return err
	}
	b.blank = blank
	b.markDirty(blank, []byte{255, 255, 255, 255})

	// preallocate the frame's vertex buffer; uploadVertices only grows it
	size := b.vboMin
	if size <= 0 {
		size = defaultVertexBytes
	}
	return b.createVertexBuffer(size)
}

// createRenderPass builds the single-attachment pass: clear on load, copy
// source on store.
func (b *Backend) createRenderPass() error {
	att := attachmentDescription{
		Format:        b.targetFmt,
		Samples:       vkSampleCount1,
		LoadOp:        vkAttachmentLoadClear,
		StoreOp:       vkAttachmentStoreStore,
		InitialLayout: vkImageLayoutUndefined,
		FinalLayout:   vkImageLayoutTransferSrc,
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
			DstStageMask:  vkPipelineStageAllCommands,
			SrcAccessMask: vkAccessMemoryWrite,
			DstAccessMask: vkAccessColorAttachmentWrite,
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
	if res := b.api.createRenderPass(b.dev, &ci, nil, &b.renderPass); res != 0 {
		return fmt.Errorf("vulkan: render pass: %d", res)
	}
	return nil
}

// createPipeline builds the vertex-colour pipeline with dynamic viewport and
// scissor and premultiplied alpha blending.
func (b *Backend) createPipeline() error {
	a := b.api
	binding := vertexInputBindingDescription{Binding: 0, Stride: vertexBytes, InputRate: 0}
	attrs := [3]vertexInputAttributeDescription{
		{Location: 0, Binding: 0, Format: 103, Offset: 0},
		{Location: 1, Binding: 0, Format: 109, Offset: 8},
		{Location: 2, Binding: 0, Format: 103, Offset: 24},
	}
	vin := pipelineVertexInputStateCreateInfo{
		SType:                           stPipelineVertexInputState,
		VertexBindingDescriptionCount:   1,
		PVertexBindingDescriptions:      &binding,
		VertexAttributeDescriptionCount: 3,
		PVertexAttributeDescriptions:    &attrs[0],
	}
	ia := pipelineInputAssemblyStateCreateInfo{
		SType: stPipelineInputAssemblyState, Topology: vkPrimitiveTriangleList,
	}
	vp := pipelineViewportStateCreateInfo{
		SType: stPipelineViewportState, ViewportCount: 1, ScissorCount: 1,
	}
	rs := pipelineRasterizationStateCreateInfo{
		SType:       stPipelineRasterizationState,
		PolygonMode: vkPolygonModeFill,
		CullMode:    vkCullModeNone,
		FrontFace:   vkFrontFaceCCW,
		LineWidth:   1,
	}
	ms := pipelineMultisampleStateCreateInfo{
		SType: stPipelineMultisampleState, RasterizationSamples: vkSampleCount1,
	}
	blend := pipelineColorBlendAttachmentState{
		BlendEnable:         1,
		SrcColorBlendFactor: vkBlendFactorOne,
		DstColorBlendFactor: vkBlendFactorOneMinusSrcAlpha,
		ColorBlendOp:        vkBlendOpAdd,
		SrcAlphaBlendFactor: vkBlendFactorOne,
		DstAlphaBlendFactor: vkBlendFactorOneMinusSrcAlpha,
		AlphaBlendOp:        vkBlendOpAdd,
		ColorWriteMask:      vkColorComponentRGBA,
	}
	cb := pipelineColorBlendStateCreateInfo{
		SType: stPipelineColorBlendState, AttachmentCount: 1, PAttachments: &blend,
	}
	dyn := [2]uint32{vkDynamicViewport, vkDynamicScissor}
	ds := pipelineDynamicStateCreateInfo{
		SType: stPipelineDynamicState, DynamicStateCount: 2, PDynamicStates: &dyn[0],
	}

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
	gi := graphicsPipelineCreateInfo{
		SType:               stGraphicsPipelineCreateInfo,
		StageCount:          2,
		PStages:             &stages[0],
		PVertexInputState:   &vin,
		PInputAssemblyState: &ia,
		PViewportState:      &vp,
		PRasterizationState: &rs,
		PMultisampleState:   &ms,
		PColorBlendState:    &cb,
		PDynamicState:       &ds,
		Layout:              b.layout,
		RenderPass:          b.renderPass,
	}
	if res := a.createGraphicsPipeline(b.dev, 0, 1, &gi, nil, &b.pipeline); res != 0 {
		return fmt.Errorf("vulkan: graphics pipeline: %d", res)
	}
	return nil
}

// shaderModule uploads one SPIR-V blob.
func (b *Backend) shaderModule(code []byte) (uint64, error) {
	ci := shaderModuleCreateInfo{
		SType:    stShaderModuleCreateInfo,
		CodeSize: uintptr(len(code)),
		PCode:    (*uint32)(unsafe.Pointer(unsafe.SliceData(code))),
	}
	var mod uint64
	if res := b.api.createShaderModule(b.dev, &ci, nil, &mod); res != 0 {
		return 0, fmt.Errorf("vulkan: shader module: %d", res)
	}
	return mod, nil
}

// initSink wires the Sink callbacks. Text is the software glyph atlas
// uploaded as a texture, exactly as the GL backend does it.
func (b *Backend) initSink() {
	b.sink = gpu.Sink{
		BeginFrame: b.beginFrame,
		Scissor:    b.batch.Scissor,
		ClearRect:  b.batch.Clear,
		Triangles:  b.batch.Triangles,
		Lines:      b.batch.Lines,
		Points:     b.batch.Points,
		Font:       b.batch.SetFont,
		Image:      b.drawImage,
		Mesh:       b.drawMesh,
		EndFrame:   b.endFrame,
	}
	if b.textAvail {
		b.sink.Text = b.drawText
		size := b.atlasSize
		if size <= 0 {
			size = webgl.DefaultAtlasSize
		}
		b.atlas = webgl.NewGlyphAtlas(min(size, b.maxTexDim))
		b.atlasGen = gpu.TextGeneration()
	}
	b.caps = gpu.Capabilities{
		Text: b.textAvail, Images: true, Lines: true, Points: true, Triangles: true,
	}
}

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (b *Backend) Sink() *gpu.Sink { return &b.sink }

// Capabilities reports the callbacks this backend consumes.
func (b *Backend) Capabilities() gpu.Capabilities { return b.caps }

// Info returns the device identity of the live instance.
func (b *Backend) Info() Info { return b.info }

// FrameSize returns the offscreen target size of the last frame.
func (b *Backend) FrameSize() (int, int) { return b.fw, b.fh }

var _ gpu.Backend = (*Backend)(nil)
var _ gpu.Presenter = (*Backend)(nil)

// beginFrame sizes the target and starts the frame builder.
func (b *Backend) beginFrame(w, h int) {
	if b.closed || w <= 0 || h <= 0 {
		return
	}
	b.batch.Begin(w, h)
	if err := b.resize(w, h); err != nil {
		b.err = err
		return
	}
	if b.slotsDirty {
		b.compactTextures()
	}
}

// endFrame records the uploads, the render pass and the readback copy, then
// submits and waits.
func (b *Backend) endFrame() {
	if b.closed || b.err != nil {
		return
	}
	data, draws := b.batch.Data(), b.batch.Draws()
	if err := b.uploadVertices(data); err != nil {
		b.err = err
		return
	}
	if res := b.api.resetCommandBuffer(b.cmd, 0); res != 0 {
		b.err = fmt.Errorf("vulkan: reset command buffer: %d", res)
		return
	}
	begin := commandBufferBeginInfo{SType: stCommandBufferBeginInfo, Flags: vkCommandBufferOneTime}
	if res := b.api.beginCommandBuffer(b.cmd, &begin); res != 0 {
		b.err = fmt.Errorf("vulkan: begin command buffer: %d", res)
		return
	}
	b.recordUploads()
	if b.err != nil {
		return
	}
	if b.atlas != nil { // NoText leaves no atlas to clear
		for _, p := range b.atlas.Pages {
			p.ClearDirty()
		}
	}

	clear := clearValue{Color: clearColorValue{Float32: [4]float32{0, 0, 0, 0}}}
	rp := renderPassBeginInfo{
		SType:           stRenderPassBeginInfo,
		RenderPass:      b.renderPass,
		Framebuffer:     b.fb,
		RenderArea:      rect2D{Extent: extent2D{uint32(b.fw), uint32(b.fh)}},
		ClearValueCount: 1,
		PClearValues:    &clear,
	}
	b.api.cmdBeginRenderPass(b.cmd, &rp, 0)
	b.api.cmdBindPipeline(b.cmd, vkPipelineBindPointGraphics, b.pipeline)
	vp := viewport{Width: float32(b.fw), Height: float32(b.fh), MaxDepth: 1}
	b.api.cmdSetViewport(b.cmd, 0, 1, &vp)
	if len(data) > 0 && len(draws) > 0 {
		off := uint64(0)
		b.api.cmdBindVertexBuffers(b.cmd, 0, 1, &b.vbo, &off)
		size := [2]float32{float32(b.fw), float32(b.fh)}
		b.api.cmdPushConstants(b.cmd, b.layout, vkShaderStageVertex, 0, pushBytes,
			unsafe.Pointer(&size[0]))
	}
	full := rect2D{Extent: extent2D{uint32(b.fw), uint32(b.fh)}}
	b.api.cmdSetScissor(b.cmd, 0, 1, &full)
	// Draws are grouped by (texture, scissor): a bind or scissor only when
	// the state actually changes, and contiguous ranges merge into one draw.
	curScissor := [4]int{}
	bindKey := -2
	runFirst, runCount, runKey := 0, 0, -2
	flush := func() {
		if runCount > 0 {
			b.api.cmdDraw(b.cmd, uint32(runCount), 1, uint32(runFirst), 0)
			runFirst, runCount, runKey = 0, 0, -2
		}
	}
	for _, d := range draws {
		if d.Kind == webgl.DrawClear {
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
		tex, key := b.blank, -1
		if d.Texture >= 0 && d.Texture < len(b.textures) {
			if t := b.textures[d.Texture]; t != nil {
				tex, key = t, d.Texture
			}
		}
		if key != bindKey {
			flush()
			b.api.cmdBindDescriptorSets(b.cmd, vkPipelineBindPointGraphics, b.layout,
				0, 1, &tex.set, 0, nil)
			bindKey = key
		}
		if runCount > 0 && key == runKey && d.First == runFirst+runCount {
			runCount += d.Count
			continue
		}
		flush()
		runFirst, runCount, runKey = d.First, d.Count, key
	}
	flush()
	b.api.cmdEndRenderPass(b.cmd)

	region := bufferImageCopy{
		SType:            stBufferImageCopy2,
		ImageSubresource: imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1},
		ImageExtent:      extent3D{uint32(b.fw), uint32(b.fh), 1},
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
	if res := b.api.waitForFences(b.dev, 1, &b.fence, 1, ^uint64(0)); res != 0 {
		b.err = fmt.Errorf("vulkan: wait for fence: %d", res)
		return
	}
	b.api.resetFences(b.dev, 1, &b.fence)
	for _, r := range b.pending {
		if r.slot >= 0 && r.slot < len(b.textures) && b.textures[r.slot] == r.tex {
			b.textures[r.slot] = nil
		}
		b.destroyTexture(r.tex)
	}
	b.pending = b.pending[:0]
}

// setScissor applies a draw's clip; w/h <= 0 is the whole target.
func (b *Backend) setScissor(s [4]int) {
	r := rect2D{Extent: extent2D{uint32(b.fw), uint32(b.fh)}}
	if s[2] > 0 && s[3] > 0 {
		r = rect2D{
			Offset: offset2D{X: int32(s[0]), Y: int32(s[1])},
			Extent: extent2D{uint32(s[2]), uint32(s[3])},
		}
	}
	b.api.cmdSetScissor(b.cmd, 0, 1, &r)
}

// recordClear records one replace-style rectangle clear.
func (b *Backend) recordClear(d webgl.Draw) {
	att := clearAttachment{
		AspectMask: vkImageAspectColor,
		ClearValue: clearValue{Color: clearColorValue{
			Float32: [4]float32{d.Color[0], d.Color[1], d.Color[2], d.Color[3]},
		}},
	}
	rect := clearRect{
		Rect: rect2D{
			Offset: offset2D{X: int32(d.Scissor[0]), Y: int32(d.Scissor[1])},
			Extent: extent2D{uint32(d.Scissor[2]), uint32(d.Scissor[3])},
		},
		LayerCount: 1,
	}
	b.api.cmdClearAttachments(b.cmd, 1, &att, 1, &rect)
}

// resize recreates the target image, view, framebuffer and readback buffer.
func (b *Backend) resize(w, h int) error {
	if b.image != 0 && b.fw == w && b.fh == h {
		return nil
	}
	b.destroyTarget()
	a := b.api
	img := imageCreateInfo{
		SType:         stImageCreateInfo,
		ImageType:     vkImageType2D,
		Format:        b.targetFmt,
		Extent:        extent3D{uint32(w), uint32(h), 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vkSampleCount1,
		Tiling:        vkImageTilingOptimal,
		Usage:         vkImageUsageColorAttachment | vkImageUsageTransferSrc,
		SharingMode:   vkSharingModeExclusive,
		InitialLayout: vkImageLayoutUndefined,
	}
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
	view := imageViewCreateInfo{
		SType:    stImageViewCreateInfo,
		Image:    b.image,
		ViewType: vkImageViewType2D,
		Format:   b.targetFmt,
		SubresourceRange: imageSubresourceRange{
			AspectMask: vkImageAspectColor, LevelCount: 1, LayerCount: 1,
		},
	}
	if res := a.createImageView(b.dev, &view, nil, &b.imageView); res != 0 {
		return fmt.Errorf("vulkan: target view: %d", res)
	}
	fb := framebufferCreateInfo{
		SType:           stFramebufferCreateInfo,
		RenderPass:      b.renderPass,
		AttachmentCount: 1,
		PAttachments:    &b.imageView,
		Width:           uint32(w),
		Height:          uint32(h),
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

// createReadback allocates and maps the host-visible copy destination.
func (b *Backend) createReadback(w, h int) error {
	a := b.api
	buf := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        uint64(w * h * 4),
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

// uploadVertices copies the frame's vertices into the mapped buffer,
// reallocating it when the frame outgrows it.
func (b *Backend) uploadVertices(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if len(data) > b.vboCap {
		if err := b.createVertexBuffer(len(data)); err != nil {
			return err
		}
	}
	copy(unsafe.Slice((*byte)(b.vboPtr), b.vboCap), data)
	return nil
}

// createVertexBuffer replaces the mapped vertex buffer with a bigger one.
func (b *Backend) createVertexBuffer(size int) error {
	a := b.api
	if b.vbo != 0 {
		a.destroyBuffer(b.dev, b.vbo, nil)
		b.vbo = 0
	}
	if b.vboMem != 0 {
		if b.vboPtr != nil {
			a.unmapMemory(b.dev, b.vboMem)
			b.vboPtr = nil
		}
		a.freeMemory(b.dev, b.vboMem, nil)
		b.vboMem = 0
	}
	buf := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        uint64(size),
		Usage:       vkBufferUsageVertex,
		SharingMode: vkSharingModeExclusive,
	}
	if res := a.createBuffer(b.dev, &buf, nil, &b.vbo); res != 0 {
		return fmt.Errorf("vulkan: vertex buffer: %d", res)
	}
	var req memoryRequirements
	a.bufferMemoryReqs(b.dev, b.vbo, &req)
	idx, err := b.memoryType(req.MemoryTypeBits,
		vkMemoryPropertyHostVisible|vkMemoryPropertyHostCoherent)
	if err != nil {
		return err
	}
	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &b.vboMem); res != 0 {
		return fmt.Errorf("vulkan: vertex memory: %d", res)
	}
	if res := a.bindBufferMemory(b.dev, b.vbo, b.vboMem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind vertex memory: %d", res)
	}
	if res := a.mapMemory(b.dev, b.vboMem, 0, ^uint64(0), 0, &b.vboPtr); res != 0 {
		return fmt.Errorf("vulkan: map vertex memory: %d", res)
	}
	b.vboCap = int(req.Size)
	return nil
}

// memoryType picks a memory type with all required property flags.
func (b *Backend) memoryType(bits, props uint32) (uint32, error) {
	for i := 0; i < int(b.memProp.MemoryTypeCount); i++ {
		t := b.memProp.MemoryTypes[i]
		if bits&(1<<uint(i)) != 0 && t.PropertyFlags&props == props {
			return uint32(i), nil
		}
	}
	return 0, ErrNoMemory
}

// newTexture creates a sampled image, its view and descriptor set.
func (b *Backend) newTexture(w, h int, nearest bool) (*texture, error) {
	a := b.api
	t := &texture{w: w, h: h, layout: vkImageLayoutUndefined}
	img := imageCreateInfo{
		SType:         stImageCreateInfo,
		ImageType:     vkImageType2D,
		Format:        vkFormatRGBA8UNorm,
		Extent:        extent3D{uint32(w), uint32(h), 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vkSampleCount1,
		Tiling:        vkImageTilingOptimal,
		Usage:         vkImageUsageSampled | vkImageUsageTransferDst,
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
		a.destroyImage(b.dev, t.image, nil)
		return nil, err
	}
	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &t.mem); res != 0 {
		a.destroyImage(b.dev, t.image, nil)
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
	layout := b.descLayout
	ds := descriptorSetAllocateInfo{
		SType:              stDescriptorSetAllocateInfo,
		DescriptorPool:     b.descPool,
		DescriptorSetCount: 1,
		PSetLayouts:        &layout,
	}
	if res := a.allocateDescSets(b.dev, &ds, &t.set); res != 0 {
		b.destroyTexture(t)
		return nil, fmt.Errorf("vulkan: descriptor set: %d", res)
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

// destroyTexture releases a cached texture; its slot can be reused.
func (b *Backend) destroyTexture(t *texture) {
	a := b.api
	if t.set != 0 {
		a.freeDescSets(b.dev, b.descPool, 1, &t.set)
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

// markDirty queues rows for upload at the next EndFrame.
func (b *Backend) markDirty(t *texture, data []byte) {
	if len(data) < t.w*t.h*4 {
		return
	}
	t.dirty = append(t.dirty[:0], data...)
	t.dirtyRect = [4]int{}
}

// markDirtyRect queues one tightly packed rectangle for upload.
func (b *Backend) markDirtyRect(t *texture, x, y, w, h int, pix []byte, pitch int) {
	if w <= 0 || h <= 0 || pitch < w*4 || len(pix) < (y+h)*pitch ||
		x < 0 || y < 0 || x+w > t.w || y+h > t.h {
		return
	}
	t.dirty = t.dirty[:0]
	for row := 0; row < h; row++ {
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
		t.dirty = t.dirty[:0]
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
	alpha float32, flags int) {
	if b.closed || b.err != nil || img == nil || img.W <= 0 || img.H <= 0 ||
		!(alpha > 0) || w == 0 || h == 0 {
		return
	}
	slot := b.imageSlot(img, flags)
	if slot < 0 {
		return
	}
	c := [4]float32{1, 1, 1, alpha}
	b.batch.TexturedQuad([4]float32{x, y, w, h}, imageUV(img.W, img.H, src), c, slot)
}

// drawMesh draws an indexed mesh, uploading its gpu texture on first use
// and on every update generation.
func (b *Backend) drawMesh(vtx []gpu.MeshVertex, idx []uint32, tex int, flags int, ox, oy float32) {
	if b.closed || b.err != nil || len(vtx) == 0 || len(idx) < 3 {
		return
	}
	slot := webgl.BlankTexture
	if tex != 0 {
		if s := b.meshSlot(tex, flags); s >= 0 {
			slot = s
		}
	}
	b.batch.Mesh(vtx, idx, slot, ox, oy)
}

func (b *Backend) meshSlot(id, flags int) int {
	w, h, data, gen, ok := gpu.TextureData(id)
	if !ok || w <= 0 || h <= 0 || w > b.maxTexDim || h > b.maxTexDim {
		return -1
	}
	nearest := flags&gpu.MeshNearest != 0
	k := meshKey{id: id, nearest: nearest}
	if e := b.meshes[k]; e != nil {
		if t := b.textures[e.slot]; t != nil && e.gen != gen {
			b.markDirty(t, webgl.PremultiplyRGBA(data))
			e.gen = gen
		}
		return e.slot
	}
	t, err := b.newTexture(w, h, nearest)
	if err != nil {
		b.err = err
		return -1
	}
	b.markDirty(t, webgl.PremultiplyRGBA(data))
	e := &meshEntry{slot: b.addTexture(t), gen: gen}
	b.meshes[k] = e
	b.meshOrder = append(b.meshOrder, k)
	if len(b.meshOrder) > b.maxTex {
		b.evictMesh()
	}
	return e.slot
}

func (b *Backend) evictMesh() {
	if len(b.meshOrder) == 0 {
		return
	}
	k := b.meshOrder[0]
	b.meshOrder = b.meshOrder[1:]
	if e := b.meshes[k]; e != nil {
		delete(b.meshes, k)
		b.retire(e.slot)
	}
}

// drawText draws a string from the per-glyph atlas, falling back to one
// whole-run mask texture when a glyph cannot be packed or the run cannot be
// split (underline).
func (b *Backend) drawText(x, y float32, text string, size float32, rgba [4]float32) {
	if b.closed || b.err != nil || text == "" || !(rgba[3] > 0) || !(size > 0) || !b.textAvail {
		return
	}
	if b.drawGlyphs(x, y, text, size, rgba) {
		return
	}
	k := textKey{family: b.batch.FontFamily(), flags: b.batch.FontFlags(), size: size, text: text}
	e := b.texts[k]
	if e == nil {
		e = b.makeText(k)
		if e == nil {
			return
		}
	}
	// snap like the software pen so nearest sampling maps texels 1:1.
	qx := float32(math.Floor(float64(x)+0.5)) - float32(e.ox)
	qy := float32(math.Floor(float64(y)+0.5)) - float32(e.oy)
	b.batch.TexturedQuad(
		[4]float32{qx, qy, float32(e.w), float32(e.h)},
		[4]float32{0, 0, 1, 1}, rgba, e.slot)
}

// drawGlyphs draws one quad per glyph from the atlas; false means fall back.
func (b *Backend) drawGlyphs(x, y float32, text string, size float32, rgba [4]float32) bool {
	if b.atlas == nil {
		return false
	}
	if gen := gpu.TextGeneration(); gen != b.atlasGen {
		b.resetAtlas()
		b.atlasGen = gen
	}
	family, flags := b.batch.FontFamily(), b.batch.FontFlags()
	run, _ := gpu.PrepareText(family, flags, size, text)
	if run == nil {
		return false
	}
	glyphs := run.Glyphs()
	if len(glyphs) == 0 {
		return false
	}
	entries := make([]webgl.AtlasEntry, len(glyphs))
	for i, g := range glyphs {
		k := webgl.GlyphKey{Family: family, Flags: flags, Size: size, R: g.R, Phase: g.Phase}
		e, ok := b.atlas.Lookup(k)
		if !ok {
			e, ok = b.atlas.Add(k, g.Mask, g.W, g.H)
			if !ok {
				return false
			}
		}
		entries[i] = e
	}
	slots := make([]int, len(b.atlas.Pages))
	for i, p := range b.atlas.Pages {
		slot := b.ensureAtlasPage(i, p)
		if slot < 0 {
			return false
		}
		slots[i] = slot
	}
	ox, oy := run.Origin()
	qx := float32(math.Floor(float64(x)+0.5)) - float32(ox)
	qy := float32(math.Floor(float64(y)+0.5)) - float32(oy)
	for i, g := range glyphs {
		b.batch.TexturedQuad(
			[4]float32{qx + float32(g.X), qy + float32(g.Y), float32(g.W), float32(g.H)},
			b.atlas.UV(entries[i]), rgba, slots[entries[i].Page])
	}
	return true
}

func (b *Backend) ensureAtlasPage(i int, p *webgl.AtlasPage) int {
	for len(b.atlasPages) <= i {
		b.atlasPages = append(b.atlasPages, vkAtlasPage{slot: -1})
	}
	e := &b.atlasPages[i]
	if e.tex == nil {
		t, err := b.newTexture(p.W, p.H, true)
		if err != nil {
			b.err = err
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
	mask, w, h, ox, oy, ok := run.Mask()
	if !ok || w <= 0 || h <= 0 || w > b.maxTexDim || h > b.maxTexDim {
		return nil
	}
	data := make([]byte, w*h*4)
	for i, cov := range mask {
		data[4*i+0] = cov
		data[4*i+1] = cov
		data[4*i+2] = cov
		data[4*i+3] = cov
	}
	tex, err := b.newTexture(w, h, true)
	if err != nil {
		b.err = err
		return nil
	}
	b.markDirty(tex, data)
	e := &textEntry{slot: b.addTexture(tex), w: w, h: h, ox: ox, oy: oy}
	b.texts[k] = e
	b.textOrder = append(b.textOrder, k)
	if len(b.textOrder) > b.maxTex {
		b.evictText()
	}
	return e
}

// evictText drops the oldest glyph run after the frame that may reference it.
func (b *Backend) evictText() {
	if len(b.textOrder) == 0 {
		return
	}
	k := b.textOrder[0]
	b.textOrder = b.textOrder[1:]
	e := b.texts[k]
	if e == nil {
		return
	}
	delete(b.texts, k)
	b.retire(e.slot)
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
	for k, slot := range b.images {
		if remap[slot] < 0 {
			delete(b.images, k)
			continue
		}
		b.images[k] = remap[slot]
	}
	for _, e := range b.texts {
		if remap[e.slot] >= 0 {
			e.slot = remap[e.slot]
		}
	}
	for _, e := range b.meshes {
		if remap[e.slot] >= 0 {
			e.slot = remap[e.slot]
		}
	}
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
	volatile := img.Key == 0
	nearest := flags&gpu.ImageNearest != 0
	k := imageKey{w: img.W, h: img.H, format: img.Format, nearest: nearest}
	if volatile {
		k.ptr = pixmapPtr(img)
	} else {
		k.key = img.Key
	}
	if i, ok := b.images[k]; ok {
		t := b.textures[i]
		if t != nil && volatile {
			if data := pixmapRGBA(img); data != nil {
				b.markDirty(t, data)
			}
		}
		return i
	}
	data := pixmapRGBA(img)
	if data == nil {
		return -1
	}
	t, err := b.newTexture(img.W, img.H, nearest)
	if err != nil {
		b.err = err
		return -1
	}
	b.markDirty(t, data)
	slot := b.addTexture(t)
	b.images[k] = slot
	b.imageKeys = append(b.imageKeys, k)
	if len(b.imageKeys) > b.maxTex {
		b.evictImage()
	}
	return slot
}

// addTexture records a texture and returns its draw slot. Retired slots are
// compacted at the next beginFrame, never reused within a frame.
func (b *Backend) addTexture(t *texture) int {
	b.textures = append(b.textures, t)
	return len(b.textures) - 1
}

// evictImage drops the oldest cached pixmap after the frame that may still
// reference it has finished.
func (b *Backend) evictImage() {
	if len(b.imageKeys) == 0 {
		return
	}
	k := b.imageKeys[0]
	b.imageKeys = b.imageKeys[1:]
	i, ok := b.images[k]
	if !ok {
		return
	}
	delete(b.images, k)
	b.retire(i)
}

// pixmapRGBA converts a pixmap to premultiplied RGBA8 rows for upload,
// converting NV12 on the CPU exactly as drawing does.
func pixmapRGBA(img *gpu.Pixmap) []byte {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return nil
	}
	n := img.W * img.H
	if img.Format == gpu.PixmapARGB {
		if len(img.PX) < n {
			return nil
		}
	} else if len(img.NV12) < n*3/2 {
		return nil
	}
	words := make([]uint32, n)
	gpu.PixmapRead(img, 0, img.H, words)
	out := make([]byte, n*4)
	for i, v := range words {
		out[4*i+0] = byte(v >> 16)
		out[4*i+1] = byte(v >> 8)
		out[4*i+2] = byte(v)
		out[4*i+3] = byte(v >> 24)
	}
	return out
}

// pixmapPtr is the pixel slice identity for an uncached pixmap.
func pixmapPtr(img *gpu.Pixmap) uintptr {
	if len(img.PX) > 0 {
		return uintptr(unsafe.Pointer(unsafe.SliceData(img.PX)))
	}
	if len(img.NV12) > 0 {
		return uintptr(unsafe.Pointer(unsafe.SliceData(img.NV12)))
	}
	return 0
}

// imageUV maps a source pixel rect of a w x h pixmap to normalized texture
// coordinates; a nil or empty rect is the whole image.
func imageUV(w, h int, src *[4]float32) [4]float32 {
	whole := [4]float32{0, 0, 1, 1}
	if w <= 0 || h <= 0 || src == nil {
		return whole
	}
	sx := min(max(src[0], 0), float32(w))
	sy := min(max(src[1], 0), float32(h))
	sw := min(max(src[2], 0), float32(w)-sx)
	sh := min(max(src[3], 0), float32(h)-sy)
	if sw <= 0 || sh <= 0 {
		return whole
	}
	return [4]float32{
		sx / float32(w), sy / float32(h),
		(sx + sw) / float32(w), (sy + sh) / float32(h),
	}
}

// SurfaceAttached reports whether a window surface was created by the
// constructor (Config.Display).
func (b *Backend) SurfaceAttached() bool { return b.surface != 0 && !b.closed }

// ensureSwapchain recreates the swapchain when the frame size changes.
func (b *Backend) ensureSwapchain(w, h int) error {
	if b.surface == 0 {
		return ErrNoWindowSurface
	}
	if b.swap != 0 && b.swapReqW == w && b.swapReqH == h {
		return nil
	}
	return b.createSwapchain(w, h)
}

// chooseFormat picks the surface format the render target uses too. BGRA8 is
// the first choice because surface implementations must support it, so the
// present copy stays a byte copy; RGBA8 is the fallback.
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
	var rgba, bgra *surfaceFormat
	for i := range formats[:count] {
		f := &formats[i]
		if f.ColorSpace != vkColorSpaceSRGBNonlinear {
			continue
		}
		switch f.Format {
		case vkFormatRGBA8UNorm:
			if rgba == nil {
				rgba = f
			}
		case vkFormatBGRA8UNorm:
			if bgra == nil {
				bgra = f
			}
		}
	}
	if bgra != nil {
		return *bgra, nil
	}
	if rgba != nil {
		return *rgba, nil
	}
	return formats[0], nil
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

	extent := extent2D{uint32(max(w, 1)), uint32(max(h, 1))}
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
	ci := swapchainCreateInfo{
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
	if res := a.createSwapchain(b.dev, &ci, nil, &b.swap); res != 0 || b.swap == 0 {
		return fmt.Errorf("%w: vkCreateSwapchainKHR %d", ErrNoPresent, res)
	}
	var n uint32
	if res := a.getSwapchainImages(b.dev, b.swap, &n, nil); res != 0 || n == 0 {
		return fmt.Errorf("%w: swapchain images %d", ErrNoPresent, res)
	}
	imgs := make([]uint64, n)
	if res := a.getSwapchainImages(b.dev, b.swap, &n, &imgs[0]); res != 0 {
		return fmt.Errorf("%w: swapchain images %d", ErrNoPresent, res)
	}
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
	b.swapImages = imgs[:n]
	b.swapLayout = make([]uint32, n)
	b.swapFmt = f.Format
	b.swapW, b.swapH = int(extent.Width), int(extent.Height)
	b.swapReqW, b.swapReqH = w, h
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

// Present copies the last offscreen frame into a swapchain image and queues
// it. A failed acquire/present drops the swapchain; the next frame rebuilds
// it, and the host falls back to software on a hard error.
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

// acquireImage gets the next swapchain image, recreating on out-of-date.
func (b *Backend) acquireImage() (int, error) {
	for attempt := 0; attempt < 2; attempt++ {
		var idx uint32
		res := b.api.acquireNextImage(b.dev, b.swap, ^uint64(0), b.acquireSem, 0, &idx)
		if res == vkErrorOutOfDate {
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

	sub := imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1}
	srcW, srcH := b.fw, b.fh
	dstW, dstH := b.swapW, b.swapH
	if srcW == dstW && srcH == dstH {
		region := imageCopy2{
			SType: stImageCopy2, SrcSubresource: sub, DstSubresource: sub,
			Extent: extent3D{uint32(srcW), uint32(srcH), 1},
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
			SrcOffsets:     [2]offset3D{{}, {X: int32(srcW), Y: int32(srcH), Z: 1}},
			DstSubresource: sub,
			DstOffsets:     [2]offset3D{{}, {X: int32(dstW), Y: int32(dstH), Z: 1}},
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

	barrier = b.swapBarrier(img, vkImageLayoutTransferDst, vkImageLayoutPresentSrc)
	a.cmdPipelineBarrier(b.pcmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands,
		0, 0, nil, 0, nil, 1, &barrier)
	if res := a.endCommandBuffer(b.pcmd); res != 0 {
		return fmt.Errorf("vulkan: end present buffer: %d", res)
	}
	b.swapLayout[idx] = vkImageLayoutPresentSrc

	wait := b.acquireSem
	stage := uint32(vkPipelineStageTransfer)
	cmd := b.pcmd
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
	if res := a.waitForFences(b.dev, 1, &b.pfence, 1, ^uint64(0)); res != 0 {
		return fmt.Errorf("vulkan: present fence: %d", res)
	}
	a.resetFences(b.dev, 1, &b.pfence)
	return nil
}

// presentImage queues image idx with its render-finished semaphore.
func (b *Backend) presentImage(idx int) int32 {
	swap := b.swap
	sem := b.renderSems[idx]
	index := uint32(idx)
	pi := presentInfo{
		SType:              stPresentInfoKHR,
		WaitSemaphoreCount: 1,
		PWaitSemaphores:    &sem,
		SwapchainCount:     1,
		PSwapchains:        &swap,
		PImageIndices:      &index,
	}
	return b.api.queuePresent(b.queue, &pi)
}

// clampu clamps v into [lo, hi].
func clampu(v, lo, hi uint32) uint32 {
	if v < lo {
		return lo
	}
	if hi != 0 && v > hi {
		return hi
	}
	return v
}

// ReadFrame copies the last frame into dst as top-down 0x00RRGGBB words,// matching Raster.Pixels in its default opaque mode.
func (b *Backend) ReadFrame(dst []uint32) error {
	if b.fw <= 0 || b.fh <= 0 {
		return ErrNoFrame
	}
	if len(dst) < b.fw*b.fh {
		return ErrShortBuffer
	}
	if b.err != nil {
		return b.err
	}
	raw := unsafe.Slice((*uint32)(b.readPtr), b.fw*b.fh)
	if b.targetFmt == vkFormatBGRA8UNorm {
		// BGRA8 bytes pack as 0xAARRGGBB, the frame's own layout.
		for i, v := range raw {
			dst[i] = v & 0xFFFFFF
		}
		return nil
	}
	for i, v := range raw {
		// RGBA8 bytes pack as 0xAABBGGRR; frames are 0xAARRGGBB.
		dst[i] = v&0xFF<<16 | v&0xFF00 | v>>16&0xFF
	}
	return nil
}

// Close releases every Vulkan object and turns the Sink into a no-op.
func (b *Backend) Close() { b.dispose() }

// dispose frees the device and instance; safe to call twice.
func (b *Backend) dispose() {
	if b.closed {
		return
	}
	b.closed = true
	a := b.api
	if a == nil {
		return
	}
	if b.dev != 0 && a.deviceReady {
		a.deviceWaitIdle(b.dev)
	}
	if !a.deviceReady {
		if b.dev != 0 && a.destroyDevice != nil {
			a.destroyDevice(b.dev, nil)
			b.dev = 0
		}
		if b.debugMsg != 0 && a.destroyDebugMessenger != nil {
			a.destroyDebugMessenger(b.inst, b.debugMsg, nil)
			b.debugMsg = 0
		}
		if b.inst != 0 && a.instanceReady {
			if b.surface != 0 && a.destroySurface != nil {
				a.destroySurface(b.inst, b.surface, nil)
				b.surface = 0
			}
			a.destroyInstance(b.inst, nil)
		}
		if b.lib != 0 {
			purego.Dlclose(b.lib)
			b.lib = 0
		}
		return
	}
	b.destroySwapchain()
	for _, t := range b.textures {
		if t != nil {
			b.destroyTexture(t)
		}
	}
	if b.blank != nil {
		b.destroyTexture(b.blank)
	}
	if b.debugMsg != 0 && a.destroyDebugMessenger != nil {
		a.destroyDebugMessenger(b.inst, b.debugMsg, nil)
		b.debugMsg = 0
	}
	b.destroyTarget()
	if b.vbo != 0 {
		a.destroyBuffer(b.dev, b.vbo, nil)
	}
	if b.vboMem != 0 {
		if b.vboPtr != nil {
			a.unmapMemory(b.dev, b.vboMem)
		}
		a.freeMemory(b.dev, b.vboMem, nil)
	}
	if b.staging != 0 {
		a.destroyBuffer(b.dev, b.staging, nil)
	}
	if b.stagingMem != 0 {
		if b.stagingPtr != nil {
			a.unmapMemory(b.dev, b.stagingMem)
		}
		a.freeMemory(b.dev, b.stagingMem, nil)
	}
	if b.fence != 0 {
		a.destroyFence(b.dev, b.fence, nil)
	}
	if b.pfence != 0 {
		a.destroyFence(b.dev, b.pfence, nil)
	}
	if b.cmdPool != 0 {
		a.destroyCommandPool(b.dev, b.cmdPool, nil)
	}
	if b.pipeline != 0 {
		a.destroyPipeline(b.dev, b.pipeline, nil)
	}
	if b.layout != 0 {
		a.destroyPipelineLayout(b.dev, b.layout, nil)
	}
	if b.descPool != 0 {
		a.destroyDescPool(b.dev, b.descPool, nil)
	}
	if b.descLayout != 0 {
		a.destroyDescSetLayout(b.dev, b.descLayout, nil)
	}
	for _, s := range b.samplers {
		if s != 0 {
			a.destroySampler(b.dev, s, nil)
		}
	}
	if b.renderPass != 0 {
		a.destroyRenderPass(b.dev, b.renderPass, nil)
	}
	if b.dev != 0 {
		a.destroyDevice(b.dev, nil)
		b.dev = 0
	}
	if b.surface != 0 && b.inst != 0 && a.destroySurface != nil {
		a.destroySurface(b.inst, b.surface, nil)
		b.surface = 0
	}
	if b.inst != 0 {
		a.destroyInstance(b.inst, nil)
		b.inst = 0
	}
	if b.lib != 0 {
		purego.Dlclose(b.lib)
		b.lib = 0
	}
	b.textures = nil
	b.images = nil
	b.meshes = nil
	b.texts = nil
	b.sink = gpu.Sink{}
}

// destroyTarget frees the offscreen image, view, framebuffer and readback.
func (b *Backend) destroyTarget() {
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

// bytesToString trims a fixed C string buffer.
func bytesToString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

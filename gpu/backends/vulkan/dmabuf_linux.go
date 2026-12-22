//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Linux dmabuf export: render targets whose memory is exported as dmabuf
// file descriptors, so a Wayland host can hand a finished frame to the
// compositor without a CPU readback.

package vulkan

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// DRM fourcc codes of the little-endian BGRA byte order the target renders.
const (
	DRMFormatARGB8888 = 0x34325241
	DRMFormatXRGB8888 = 0x34325258
)

// DmabufFormat is a DRM fourcc and the modifiers the device can render into AND export.
type DmabufFormat struct {
	Fourcc    uint32
	Modifiers []uint64
}

// DmabufPlane describes one plane; the caller must close its duplicate FD.
type DmabufPlane struct {
	FD             int
	Offset, Stride uint32
}

// DmabufImage describes one exported render target.
type DmabufImage struct {
	Width, Height int
	Fourcc        uint32
	Modifier      uint64
	Planes        []DmabufPlane
}

const drmFormatModifier = "VK_EXT_image_drm_format_modifier"

const (
	stFormatProperties2                 = 1000059002
	stPhysicalDeviceProperties2         = 1000059001
	stPhysicalDeviceDrmProperties       = 1000353000
	stImageFormatProperties2            = 1000059003
	stPhysicalDeviceImageFormatInfo2    = 1000059004
	stPhysicalDeviceExternalImageFormat = 1000071000
	stExternalImageFormatProperties     = 1000071001
	stExternalMemoryImageCreateInfo     = 1000072001
	stExportMemoryAllocateInfo          = 1000072002
	stMemoryDedicatedAllocateInfo       = 1000127001
	stImportMemoryFdInfoKHR             = 1000074000
	stMemoryGetFdInfoKHR                = 1000074002
	stDrmModifierPropertiesList         = 1000158000
	stPhysicalDeviceImageDrmModifier    = 1000158002
	stImageDrmModifierListCreateInfo    = 1000158003
	stImageDrmModifierExplicitCreate    = 1000158004
	stImageDrmModifierProperties        = 1000158005

	vkImageTilingDrmModifier   = 1000158000
	vkHandleTypeDmabuf         = 0x200
	vkExternalFeatureExport    = 0x2
	vkFormatFeatureColorAttach = 0x80
	vkFormatFeatureTransferSrc = 0x4000
	vkMemoryPlane0Aspect       = 0x80
)

// dmabufImageUsage is the image usage of an exported target: rendered into
// by the frame, and read back by ReadDmabufImage (a transfer source).
const dmabufImageUsage = vkImageUsageColorAttachment | vkImageUsageTransferSrc

type formatProperties2 struct {
	SType                                                       uint32
	PNext                                                       unsafe.Pointer
	LinearTilingFeatures, OptimalTilingFeatures, BufferFeatures uint32
}

type drmFormatModifierPropertiesList struct {
	SType uint32
	PNext unsafe.Pointer
	Count uint32
	Props *drmFormatModifierProperties
}

type drmFormatModifierProperties struct {
	Modifier       uint64
	PlaneCount     uint32
	TilingFeatures uint32
}

type physicalDeviceImageFormatInfo2 struct {
	SType  uint32
	PNext  unsafe.Pointer
	Format uint32
	Type   uint32
	Tiling uint32
	Usage  uint32
	Flags  uint32
}

type physicalDeviceExternalImageFormatInfo struct {
	SType      uint32
	PNext      unsafe.Pointer
	HandleType uint32
}

type physicalDeviceImageDrmModifierInfo struct {
	SType            uint32
	PNext            unsafe.Pointer
	Modifier         uint64
	SharingMode      uint32
	QueueFamilyCount uint32
	QueueFamilies    *uint32
}

type imageFormatProperties2 struct {
	SType          uint32
	PNext          unsafe.Pointer
	MaxExtent      extent3D
	MaxMipLevels   uint32
	MaxArrayLayers uint32
	SampleCounts   uint32
	MaxResourceSz  uint64
}

type externalImageFormatProperties struct {
	SType                                                          uint32
	PNext                                                          unsafe.Pointer
	Features, ExportFromImportedHandleTypes, CompatibleHandleTypes uint32
}

type imageDrmModifierListCreateInfo struct {
	SType     uint32
	PNext     unsafe.Pointer
	Count     uint32
	Modifiers *uint64
}

type imageDrmModifierExplicitCreateInfo struct {
	SType       uint32
	PNext       unsafe.Pointer
	Modifier    uint64
	PlaneCount  uint32
	PlaneLayout *subresourceLayout
}

type externalMemoryImageCreateInfo struct {
	SType       uint32
	PNext       unsafe.Pointer
	HandleTypes uint32
}

type memoryDedicatedAllocateInfo struct {
	SType  uint32
	PNext  unsafe.Pointer
	Image  uint64
	Buffer uint64
}

type importMemoryFdInfoKHR struct {
	SType      uint32
	PNext      unsafe.Pointer
	HandleType uint32
	Fd         int32
}

type memoryGetFdInfoKHR struct {
	SType      uint32
	PNext      unsafe.Pointer
	Memory     uint64
	HandleType uint32
}

type imageDrmFormatModifierPropertiesEXT struct {
	SType    uint32
	PNext    unsafe.Pointer
	Modifier uint64
}

type imageSubresource struct {
	AspectMask, MipLevel, ArrayLayer uint32
}

type subresourceLayout struct {
	Offset, Size, RowPitch, ArrayPitch, DepthPitch uint64
}

type physicalDeviceProperties2 struct {
	SType uint32
	PNext unsafe.Pointer
	Props physicalDeviceProperties
}

type physicalDeviceDrmProperties struct {
	SType                      uint32
	PNext                      unsafe.Pointer
	HasPrimary, HasRender      uint32
	PrimaryMajor, PrimaryMinor int64
	RenderMajor, RenderMinor   int64
}

type dmabufTarget struct {
	retained             bool
	image, mem, view, fb uint64
	w, h                 int
}

type dmabufState struct {
	loadPass uint64
	pass     uint64
	hooked   bool
	probed   bool
	formats  []DmabufFormat
	planes   map[uint64]uint32
	targets  []*dmabufTarget
	sel      int // selected target index + 1; 0 means the readback target
	last     int // target of the last submitted frame, using the same encoding
}

// deviceExtensions lists the device extensions to enable: swapchain for a
// surface, and the dmabuf set when the device has all of it.
func (b *Backend) deviceExtensions() []string {
	var names []string

	if b.surface != 0 {
		names = append(names, "VK_KHR_swapchain")
	}

	a := b.api
	if a.enumDeviceExt == nil || b.targetFmt != vkFormatBGRA8UNorm {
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

	a := b.api
	list := drmFormatModifierPropertiesList{SType: stDrmModifierPropertiesList}
	fp := formatProperties2{SType: stFormatProperties2, PNext: unsafe.Pointer(&list)}
	a.formatProps2(b.phys, vkFormatBGRA8UNorm, &fp)

	if list.Count == 0 {
		return
	}

	props := make([]drmFormatModifierProperties, list.Count)

	list.Props = &props[0]

	a.formatProps2(b.phys, vkFormatBGRA8UNorm, &fp)

	b.dma.planes = map[uint64]uint32{}

	var mods []uint64

	for _, p := range props[:list.Count] {
		// export and readback both need their format features on this tiling
		if p.TilingFeatures&vkFormatFeatureColorAttach == 0 ||
			p.TilingFeatures&vkFormatFeatureTransferSrc == 0 ||
			!b.modifierExportable(p.Modifier) {
			continue
		}

		mods = append(mods, p.Modifier)
		b.dma.planes[p.Modifier] = p.PlaneCount
	}

	if len(mods) == 0 {
		return
	}

	for _, fc := range []uint32{DRMFormatARGB8888, DRMFormatXRGB8888} {
		b.dma.formats = append(b.dma.formats, DmabufFormat{Fourcc: fc, Modifiers: slices.Clone(mods)})
	}
}

// modifierExportable checks a modifier renders and exports as dmabuf.
func (b *Backend) modifierExportable(mod uint64) bool {
	ext := physicalDeviceExternalImageFormatInfo{
		SType:      stPhysicalDeviceExternalImageFormat,
		HandleType: vkHandleTypeDmabuf,
	}
	drm := physicalDeviceImageDrmModifierInfo{
		SType: stPhysicalDeviceImageDrmModifier, PNext: unsafe.Pointer(&ext), Modifier: mod,
		SharingMode: vkSharingModeExclusive,
	}
	info := physicalDeviceImageFormatInfo2{
		SType: stPhysicalDeviceImageFormatInfo2, PNext: unsafe.Pointer(&drm),
		Format: vkFormatBGRA8UNorm, Type: vkImageType2D, Tiling: vkImageTilingDrmModifier,
		Usage: dmabufImageUsage,
	}
	eprops := externalImageFormatProperties{SType: stExternalImageFormatProperties}
	out := imageFormatProperties2{SType: stImageFormatProperties2, PNext: unsafe.Pointer(&eprops)}

	if b.api.imageFormatProps2(b.phys, &info, &out) != 0 {
		return false
	}

	return eprops.Features&vkExternalFeatureExport != 0
}

// DrmDevices returns the dev_t of the device's DRM primary and render nodes
// (0 when absent); ok is false when the driver cannot report them.
func (b *Backend) DrmDevices() (primary, render uint64, ok bool) {
	if b.closed || b.api.physicalProps2 == nil || !b.hasDeviceExt("VK_EXT_physical_device_drm") {
		return 0, 0, false
	}

	drm := physicalDeviceDrmProperties{SType: stPhysicalDeviceDrmProperties}
	p := physicalDeviceProperties2{SType: stPhysicalDeviceProperties2, PNext: unsafe.Pointer(&drm)}
	b.api.physicalProps2(b.phys, &p)

	if drm.HasPrimary != 0 {
		primary = mkdev(drm.PrimaryMajor, drm.PrimaryMinor)
	}

	if drm.HasRender != 0 {
		render = mkdev(drm.RenderMajor, drm.RenderMinor)
	}

	return primary, render, primary != 0 || render != 0
}

func mkdev(major, minor int64) uint64 {
	if major < 0 || major > math.MaxUint32 || minor < 0 || minor > math.MaxUint32 {
		return 0
	}

	return unix.Mkdev(uint32(major), uint32(minor))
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

// DmabufFormats lists the formats and modifiers the device can render into
// and export; nil when the device or driver cannot do it.
func (b *Backend) DmabufFormats() []DmabufFormat {
	b.probeDmabuf()

	out := make([]DmabufFormat, len(b.dma.formats))
	for i, f := range b.dma.formats {
		out[i] = DmabufFormat{Fourcc: f.Fourcc, Modifiers: slices.Clone(f.Modifiers)}
	}

	if len(out) == 0 {
		return nil
	}

	return out
}

// NewDmabufImages creates n exportable render targets of one format. The
// driver picks a modifier from the intersection of modifiers and what it
// supports. Any previous set is freed first.
func (b *Backend) NewDmabufImages(w, h, n int, fourcc uint32, modifiers []uint64) ([]DmabufImage, error) {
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

	var out []DmabufImage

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

func closePlanes(p []DmabufPlane) {
	for _, pl := range p {
		_ = syscall.Close(pl.FD)
	}
}

// dmabufImageInfo builds the exported target's image create info. Usage
// includes TRANSFER_SRC because ReadDmabufImage copies the image out; the
// driver validates that against the modifier's format features.
func dmabufImageInfo(w, h int, ext *externalMemoryImageCreateInfo) imageCreateInfo {
	return imageCreateInfo{
		SType: stImageCreateInfo, PNext: unsafe.Pointer(ext), ImageType: vkImageType2D,
		Format: vkFormatBGRA8UNorm, Extent: extent3D{frame.Uint32(w), frame.Uint32(h), 1}, MipLevels: 1,
		ArrayLayers: 1, Samples: vkSampleCount1, Tiling: vkImageTilingDrmModifier,
		Usage: dmabufImageUsage, SharingMode: vkSharingModeExclusive,
	}
}

func (b *Backend) newDmabufImage(w, h int, fourcc uint32, mods []uint64) (t *dmabufTarget, out DmabufImage, err error) {
	a := b.api

	t = &dmabufTarget{w: w, h: h}

	defer func() {
		if err != nil {
			b.destroyDmabufTarget(t)
		}
	}()

	if err := b.allocateDmabufImage(t, mods); err != nil {
		return t, out, err
	}

	modifier, nplanes, err := b.dmabufModifier(t.image)
	if err != nil {
		return t, out, err
	}

	gfd := memoryGetFdInfoKHR{SType: stMemoryGetFdInfoKHR, Memory: t.mem, HandleType: vkHandleTypeDmabuf}

	var fd int32

	if res := a.getMemoryFd(b.dev, &gfd, &fd); res != 0 {
		return t, out, fmt.Errorf("vulkan: export dmabuf: %d", res)
	}

	defer func() { _ = syscall.Close(int(fd)) }()

	out = DmabufImage{Width: w, Height: h, Fourcc: fourcc, Modifier: modifier}

	for i := range nplanes {
		var sl subresourceLayout

		a.getImageSubresourceLayout(b.dev, t.image, &imageSubresource{AspectMask: vkMemoryPlane0Aspect << i}, &sl)

		if sl.Offset > math.MaxUint32 || sl.RowPitch > math.MaxUint32 {
			closePlanes(out.Planes)

			return t, DmabufImage{}, errors.New("vulkan: dmabuf plane layout exceeds 32 bits")
		}

		dup, derr := syscall.Dup(int(fd))
		if derr != nil {
			closePlanes(out.Planes)

			return t, DmabufImage{}, fmt.Errorf("vulkan: dup dmabuf fd: %w", derr)
		}

		out.Planes = append(out.Planes, DmabufPlane{FD: dup, Offset: uint32(sl.Offset), Stride: uint32(sl.RowPitch)})
	}

	if err := b.createDmabufFramebuffer(t); err != nil {
		closePlanes(out.Planes)

		return t, DmabufImage{}, err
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
	list := imageDrmModifierListCreateInfo{
		SType: stImageDrmModifierListCreateInfo, Count: frame.Uint32(len(mods)), Modifiers: &mods[0],
	}
	ext := externalMemoryImageCreateInfo{
		SType: stExternalMemoryImageCreateInfo, PNext: unsafe.Pointer(&list), HandleTypes: vkHandleTypeDmabuf,
	}
	ci := dmabufImageInfo(t.w, t.h, &ext)

	if res := b.api.createImage(b.dev, &ci, nil, &t.image); res != 0 {
		return fmt.Errorf("vulkan: dmabuf image: %d", res)
	}

	return b.bindDmabufMemory(t)
}

func (b *Backend) dmabufModifier(image uint64) (uint64, uint32, error) {
	a := b.api

	var mp imageDrmFormatModifierPropertiesEXT

	mp.SType = stImageDrmModifierProperties

	if res := a.getImageModifierProps(b.dev, image, &mp); res != 0 {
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

// clearSizeErr drops a sticky size mismatch so the backend is usable again.
func (b *Backend) clearSizeErr() {
	if errors.Is(b.err, ErrDmabufSize) {
		b.err = nil
	}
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

	a := b.api
	bi := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        deviceSize(n) * 4,
		Usage:       vkBufferUsageTransferDst,
		SharingMode: vkSharingModeExclusive,
	}

	var buf, mem uint64

	if res := a.createBuffer(b.dev, &bi, nil, &buf); res != 0 {
		return fmt.Errorf("vulkan: create buffer: %d", res)
	}

	defer a.destroyBuffer(b.dev, buf, nil)

	var req memoryRequirements

	a.bufferMemoryReqs(b.dev, buf, &req)

	idx, err := b.memoryType(req.MemoryTypeBits, vkMemoryPropertyHostVisible|vkMemoryPropertyHostCoherent)
	if err != nil {
		return err
	}

	alloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: req.Size, MemoryTypeIndex: idx}
	if res := a.allocateMemory(b.dev, &alloc, nil, &mem); res != 0 {
		return fmt.Errorf("vulkan: allocate memory: %d", res)
	}

	defer a.freeMemory(b.dev, mem, nil)

	var ptr unsafe.Pointer

	if a.bindBufferMemory(b.dev, buf, mem, 0) != 0 || a.mapMemory(b.dev, mem, 0, ^uint64(0), 0, &ptr) != 0 {
		return errors.New("vulkan: map readback buffer")
	}

	defer a.unmapMemory(b.dev, mem)

	if err := b.copyDmabuf(t, buf); err != nil {
		return err
	}

	copy(dst, unsafe.Slice((*uint32)(ptr), n))

	return nil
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

	ded := memoryDedicatedAllocateInfo{SType: stMemoryDedicatedAllocateInfo, Image: t.image}
	exp := externalMemoryImageCreateInfo{
		SType: stExportMemoryAllocateInfo, PNext: unsafe.Pointer(&ded), HandleTypes: vkHandleTypeDmabuf,
	}
	alloc := memoryAllocateInfo{
		SType: stMemoryAllocateInfo, PNext: unsafe.Pointer(&exp), AllocationSize: req.Size, MemoryTypeIndex: idx,
	}

	if res := a.allocateMemory(b.dev, &alloc, nil, &t.mem); res != 0 {
		return fmt.Errorf("vulkan: dmabuf memory: %d", res)
	}

	if res := a.bindImageMemory(b.dev, t.image, t.mem, 0); res != 0 {
		return fmt.Errorf("vulkan: bind dmabuf memory: %d", res)
	}

	return nil
}

func (b *Backend) copyDmabuf(t *dmabufTarget, buf uint64) error {
	a := b.api
	if a.resetCommandBuffer(b.cmd, 0) != 0 {
		return errors.New("vulkan: reset command buffer")
	}

	begin := commandBufferBeginInfo{SType: stCommandBufferBeginInfo, Flags: vkCommandBufferOneTime}
	if a.beginCommandBuffer(b.cmd, &begin) != 0 {
		return errors.New("vulkan: begin command buffer")
	}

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

	if a.endCommandBuffer(b.cmd) != 0 {
		return errors.New("vulkan: end command buffer")
	}

	cmd := b.cmd
	si := submitInfo{SType: stSubmitInfo, CommandBufferCount: 1, PCommandBuffers: &cmd}

	if a.queueSubmit(b.queue, 1, &si, b.fence) != 0 ||
		a.waitForFences(b.dev, 1, &b.fence, 1, uint64(fenceTimeout)) != 0 {
		return errors.New("vulkan: submit readback")
	}

	a.resetFences(b.dev, 1, &b.fence)

	return nil
}

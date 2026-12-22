//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Linux dmabuf export: render targets whose memory is exported as dmabuf
// file descriptors, so a Wayland host can hand a finished frame to the
// compositor without a CPU readback.

package vulkan

import (
	"math"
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

func mkdev(major, minor int64) uint64 {
	if major < 0 || major > math.MaxUint32 || minor < 0 || minor > math.MaxUint32 {
		return 0
	}

	return unix.Mkdev(uint32(major), uint32(minor))
}

func closePlanes(p []DmabufPlane) {
	for _, pl := range p {
		_ = syscall.Close(pl.FD)
	}
}

// dmabufImageInfo builds the exported target's image create info. Usage
// includes TRANSFER_SRC because ReadDmabufImage copies the image out; the
// driver validates that against the modifier's format features.
func dmabufImageInfo(w, h int, mods []uint64) imageCreateInfo {
	list := imageDrmModifierListCreateInfo{
		SType: stImageDrmModifierListCreateInfo, Count: frame.Uint32(len(mods)), Modifiers: unsafe.SliceData(mods),
	}
	ext := externalMemoryImageCreateInfo{
		SType: stExternalMemoryImageCreateInfo, PNext: unsafe.Pointer(&list), HandleTypes: vkHandleTypeDmabuf,
	}

	return imageCreateInfo{
		SType: stImageCreateInfo, PNext: unsafe.Pointer(&ext), ImageType: vkImageType2D,
		Format: vkFormatBGRA8UNorm, Extent: extent3D{frame.Uint32(w), frame.Uint32(h), 1}, MipLevels: 1,
		ArrayLayers: 1, Samples: vkSampleCount1, Tiling: vkImageTilingDrmModifier,
		Usage: dmabufImageUsage, SharingMode: vkSharingModeExclusive,
	}
}

func dmabufMemoryInfo(image, size uint64, idx uint32) memoryAllocateInfo {
	ded := memoryDedicatedAllocateInfo{SType: stMemoryDedicatedAllocateInfo, Image: image}
	exp := externalMemoryImageCreateInfo{
		SType: stExportMemoryAllocateInfo, PNext: unsafe.Pointer(&ded), HandleTypes: vkHandleTypeDmabuf,
	}

	return memoryAllocateInfo{
		SType: stMemoryAllocateInfo, PNext: unsafe.Pointer(&exp), AllocationSize: size, MemoryTypeIndex: idx,
	}
}

func drmProperties(a *api, phys uint64) physicalDeviceDrmProperties {
	drm := physicalDeviceDrmProperties{SType: stPhysicalDeviceDrmProperties}
	p := physicalDeviceProperties2{SType: stPhysicalDeviceProperties2, PNext: unsafe.Pointer(&drm)}
	a.physicalProps2(phys, &p)

	return drm
}

func drmModifiers(a *api, phys uint64) []drmFormatModifierProperties {
	list := drmFormatModifierPropertiesList{SType: stDrmModifierPropertiesList}
	fp := formatProperties2{SType: stFormatProperties2, PNext: unsafe.Pointer(&list)}
	a.formatProps2(phys, vkFormatBGRA8UNorm, &fp)

	if list.Count == 0 {
		return nil
	}

	props := make([]drmFormatModifierProperties, list.Count)

	list.Props = &props[0]

	a.formatProps2(phys, vkFormatBGRA8UNorm, &fp)

	return props[:list.Count]
}

// modifierExportable checks a modifier renders and exports as dmabuf.
func modifierExportable(a *api, phys, mod uint64) bool {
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

	if a.imageFormatProps2(phys, &info, &out) != 0 {
		return false
	}

	return eprops.Features&vkExternalFeatureExport != 0
}

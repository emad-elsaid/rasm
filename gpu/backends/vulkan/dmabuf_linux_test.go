//go:build linux && !js && live

// SPDX-License-Identifier: GPL-3.0-or-later

// Dmabuf export tests: render into exported images and verify the pixels
// through mmap (linear) or an independent import into a second Vulkan image.

package vulkan

import (
	"encoding/binary"
	"slices"
	"syscall"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/parity"
)

const modLinear = 0

func dmabufBackend(tb testing.TB) *Backend {
	tb.Helper()

	b, err := New()
	if err != nil {
		tb.Fatalf("no Vulkan device: %v", err)
	}

	tb.Cleanup(b.Close)

	if b.DmabufFormats() == nil {
		tb.Fatal("device lacks dmabuf export")
	}

	return b
}

func hasMod(f gpu.DmabufFormat, m uint64) bool {
	return slices.Contains(f.Modifiers, m)
}

func readbackScene(t *testing.T, b *Backend) []uint32 {
	t.Helper()
	require.NoError(t, b.UseDmabufImage(-1))
	require.NoError(t, parity.Scene(b.Sink()))

	w, h := b.FrameSize()
	px := make([]uint32, w*h)
	require.NoError(t, b.ReadFrame(px))

	return px
}

// importRead imports plane fds into a second image and reads it back.
func importRead(t *testing.T, b *Backend, img gpu.DmabufImage) []uint32 {
	t.Helper()

	a := b.api

	image := importImage(t, b, img)
	defer a.destroyImage(b.dev, image, nil)

	mem := importMemory(t, b, img, image)

	defer a.freeMemory(b.dev, mem, nil)

	require.Zero(t, a.bindImageMemory(b.dev, image, mem, 0))

	n := img.Width * img.Height * 4
	bi := bufferCreateInfo{
		SType:       stBufferCreateInfo,
		Size:        deviceSize(n),
		Usage:       vkBufferUsageTransferDst,
		SharingMode: vkSharingModeExclusive,
	}

	var buf, bmem uint64

	require.Zero(t, a.createBuffer(b.dev, &bi, nil, &buf))

	defer a.destroyBuffer(b.dev, buf, nil)

	var breq memoryRequirements

	a.bufferMemoryReqs(b.dev, buf, &breq)

	bidx, err := b.memoryType(breq.MemoryTypeBits, vkMemoryPropertyHostVisible|vkMemoryPropertyHostCoherent)
	require.NoError(t, err)

	balloc := memoryAllocateInfo{SType: stMemoryAllocateInfo, AllocationSize: breq.Size, MemoryTypeIndex: bidx}
	require.Zero(t, a.allocateMemory(b.dev, &balloc, nil, &bmem))

	defer a.freeMemory(b.dev, bmem, nil)

	require.Zero(t, a.bindBufferMemory(b.dev, buf, bmem, 0))

	var ptr unsafe.Pointer

	require.Zero(t, a.mapMemory(b.dev, bmem, 0, ^uint64(0), 0, &ptr))

	defer a.unmapMemory(b.dev, bmem)

	copyImportedImage(t, b, img, image, buf)

	out := make([]uint32, img.Width*img.Height)
	copy(out, unsafe.Slice((*uint32)(ptr), len(out)))

	return out
}

func mmapRead(t *testing.T, img gpu.DmabufImage) []uint32 {
	t.Helper()

	p := img.Planes[0]
	size := int(p.Offset) + int(p.Stride)*img.Height

	data, err := syscall.Mmap(p.FD, 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		t.Fatalf("dmabuf mmap: %v", err)
	}

	defer func() { _ = syscall.Munmap(data) }()

	out := make([]uint32, img.Width*img.Height)
	for y := range img.Height {
		row := data[int(p.Offset)+y*int(p.Stride):]
		for x := range img.Width {
			out[y*img.Width+x] = binary.NativeEndian.Uint32(row[x*4:])
		}
	}

	return out
}

func freePlanes(imgs []gpu.DmabufImage) {
	for _, i := range imgs {
		closePlanes(i.Planes)
	}
}

func TestBackend_DmabufFormats(t *testing.T) {
	b := dmabufBackend(t)

	got := map[uint32]int{}
	for _, f := range b.DmabufFormats() {
		got[f.Fourcc] = len(f.Modifiers)
		t.Logf("fourcc %#x modifiers %#x", f.Fourcc, f.Modifiers)
	}

	require.Positive(t, got[DRMFormatARGB8888])
	require.Positive(t, got[DRMFormatXRGB8888])
}

func TestBackend_ReadDmabufImage(t *testing.T) {
	b := dmabufBackend(t)
	f := b.DmabufFormats()[0]
	lists := map[string][]uint64{"driver": f.Modifiers}

	if hasMod(f, modLinear) {
		lists["linear"] = []uint64{modLinear}
	}

	for name, mods := range lists {
		t.Run(name, func(t *testing.T) {
			imgs, err := b.NewDmabufImages(parity.Width, parity.Height, 2, DRMFormatARGB8888, mods)
			require.NoError(t, err)

			defer freePlanes(imgs)
			defer b.FreeDmabufImages()

			want := readbackScene(t, b)

			for round := range 4 {
				i := round % 2
				require.NoError(t, b.UseDmabufImage(i))
				require.NoError(t, parity.Scene(b.Sink()))
				require.ErrorIs(t, b.ReadFrame(want), ErrDmabufFrame)
				require.NoError(t, b.UseDmabufImage(-1))

				px, ok := b.sample(12, 10)
				require.True(t, ok)
				require.Equal(t, want[10*parity.Width+12], px)

				img := imgs[i]
				t.Logf(
					"image %d modifier %#x planes %d stride %d",
					i,
					img.Modifier,
					len(img.Planes),
					img.Planes[0].Stride,
				)

				// no extra waits: the frame is complete when EndFrame returns
				got := importRead(t, b, img)
				require.Equal(t, want, got, "imported dmabuf content")

				own := make([]uint32, len(want))
				require.NoError(t, b.ReadDmabufImage(i, own))
				require.Equal(t, want, own, "ReadDmabufImage content")

				if img.Modifier == modLinear {
					require.Equal(t, want, mmapRead(t, img), "mmap content")
				}

				// a following readback frame still works
				require.Equal(t, want, readbackScene(t, b))
			}
		})
	}
}

func TestBackend_NewDmabufImages(t *testing.T) {
	b := dmabufBackend(t)
	f := b.DmabufFormats()[0]
	imgs, err := b.NewDmabufImages(parity.Width, parity.Height, 1, DRMFormatXRGB8888, f.Modifiers)
	require.NoError(t, err)
	require.Equal(t, uint32(DRMFormatXRGB8888), imgs[0].Fourcc)

	want := readbackScene(t, b)

	freePlanes(imgs)
	require.NoError(t, b.UseDmabufImage(0))
	require.NoError(t, parity.Scene(b.Sink()))

	b.FreeDmabufImages()
	b.FreeDmabufImages()
	require.Error(t, b.UseDmabufImage(0))
	require.Equal(t, want, readbackScene(t, b))

	_, err = b.NewDmabufImages(parity.Width, parity.Height, 1, 0x1234, f.Modifiers)
	require.Error(t, err)

	_, err = b.NewDmabufImages(parity.Width, parity.Height, 1, DRMFormatARGB8888, []uint64{0xdeadbeef})
	require.Error(t, err)
	require.Equal(t, want, readbackScene(t, b))

	imgs, err = b.NewDmabufImages(32, 32, 1, DRMFormatARGB8888, f.Modifiers)
	require.NoError(t, err)

	defer freePlanes(imgs)

	require.NoError(t, b.UseDmabufImage(0))
	require.ErrorIs(t, parity.Scene(b.Sink()), gpu.ErrDmabufSize)
	require.ErrorIs(t, b.ReadFrame(want), gpu.ErrDmabufSize, "size mismatch surfaces as a frame error")
	require.Equal(t, want, readbackScene(t, b), "size error clears on returning to readback")
	require.NoError(t, b.UseDmabufImage(0))
	require.ErrorIs(t, parity.Scene(b.Sink()), gpu.ErrDmabufSize)
	require.ErrorIs(t, b.ReadFrame(want), gpu.ErrDmabufSize)
	b.FreeDmabufImages()
	require.Equal(t, want, readbackScene(t, b), "size error clears on free")
}

func TestBackend_UseDmabufImage(t *testing.T) {
	b := dmabufBackend(t)
	imgs, err := b.NewDmabufImages(parity.Width, parity.Height, 2, DRMFormatARGB8888, b.DmabufFormats()[0].Modifiers)
	require.NoError(t, err)

	defer freePlanes(imgs)

	want := readbackScene(t, b)
	require.Error(t, b.UseDmabufImage(-2))
	require.Error(t, b.UseDmabufImage(len(imgs)))

	for i := range imgs {
		require.NoError(t, b.UseDmabufImage(i))
		require.NoError(t, parity.Scene(b.Sink()))
		require.ErrorIs(t, b.ReadFrame(want), ErrDmabufFrame)
	}

	require.Equal(t, want, readbackScene(t, b))
}

func TestBackend_DrmDevices(t *testing.T) {
	b := dmabufBackend(t)
	primary, render, ok := b.DrmDevices()

	if !ok {
		t.Fatal("driver lacks VK_EXT_physical_device_drm")
	}

	t.Logf("primary %#x render %#x", primary, render)
	require.True(t, primary != 0 || render != 0)

	for _, dev := range []uint64{primary, render} {
		if dev == 0 {
			continue
		}

		require.NotZero(t, unix.Major(dev))
	}
}

func importImage(t *testing.T, b *Backend, img gpu.DmabufImage) uint64 {
	t.Helper()

	a := b.api

	layouts := make([]subresourceLayout, len(img.Planes))
	for i, p := range img.Planes {
		layouts[i] = subresourceLayout{Offset: uint64(p.Offset), RowPitch: uint64(p.Stride)}
	}

	explicit := imageDrmModifierExplicitCreateInfo{
		SType: stImageDrmModifierExplicitCreate, Modifier: img.Modifier,
		PlaneCount: frame.Uint32(len(layouts)), PlaneLayout: &layouts[0],
	}
	ext := externalMemoryImageCreateInfo{
		SType: stExternalMemoryImageCreateInfo, PNext: unsafe.Pointer(&explicit), HandleTypes: vkHandleTypeDmabuf,
	}
	ci := imageCreateInfo{
		SType:       stImageCreateInfo,
		PNext:       unsafe.Pointer(&ext),
		ImageType:   vkImageType2D,
		Format:      vkFormatBGRA8UNorm,
		Extent:      extent3D{frame.Uint32(img.Width), frame.Uint32(img.Height), 1},
		MipLevels:   1,
		ArrayLayers: 1,
		Samples:     vkSampleCount1,
		Tiling:      vkImageTilingDrmModifier,
		Usage:       vkImageUsageTransferSrc,
		SharingMode: vkSharingModeExclusive,
	}

	var image uint64

	if res := a.createImage(b.dev, &ci, nil, &image); res != 0 {
		t.Fatalf("import image unsupported for modifier %#x: %d", img.Modifier, res)
	}

	return image
}

func importMemory(t *testing.T, b *Backend, img gpu.DmabufImage, image uint64) uint64 {
	t.Helper()

	a := b.api

	var req memoryRequirements

	a.imageMemoryReqs(b.dev, image, &req)

	idx, err := b.memoryType(req.MemoryTypeBits, 0)
	require.NoError(t, err)

	fd, err := syscall.Dup(img.Planes[0].FD)
	require.NoError(t, err)

	imp := importMemoryFdInfoKHR{SType: stImportMemoryFdInfoKHR, HandleType: vkHandleTypeDmabuf, Fd: frame.Int32(fd)}
	ded := memoryDedicatedAllocateInfo{SType: stMemoryDedicatedAllocateInfo, PNext: unsafe.Pointer(&imp), Image: image}
	alloc := memoryAllocateInfo{
		SType:           stMemoryAllocateInfo,
		PNext:           unsafe.Pointer(&ded),
		AllocationSize:  req.Size,
		MemoryTypeIndex: idx,
	}

	var mem uint64

	if res := a.allocateMemory(b.dev, &alloc, nil, &mem); res != 0 {
		_ = syscall.Close(fd)

		t.Fatalf("import memory: %d", res)
	}

	return mem
}

func copyImportedImage(t *testing.T, b *Backend, img gpu.DmabufImage, image, buf uint64) {
	t.Helper()

	a := b.api
	require.Zero(t, a.resetCommandBuffer(b.cmd, 0))

	begin := commandBufferBeginInfo{SType: stCommandBufferBeginInfo, Flags: vkCommandBufferOneTime}
	require.Zero(t, a.beginCommandBuffer(b.cmd, &begin))

	bar := b.imageBarrier(image, vkImageLayoutGeneral, vkImageLayoutTransferSrc)

	bar.SrcQueueFamilyIndex, bar.DstQueueFamilyIndex = 0xFFFFFFFF, 0xFFFFFFFF
	a.cmdPipelineBarrier(b.cmd, vkPipelineStageAllCommands, vkPipelineStageAllCommands, 0, 0, nil, 0, nil, 1, &bar)

	region := bufferImageCopy{
		SType:            stBufferImageCopy2,
		ImageSubresource: imageSubresourceLayers{AspectMask: vkImageAspectColor, LayerCount: 1},
		ImageExtent:      extent3D{frame.Uint32(img.Width), frame.Uint32(img.Height), 1},
	}
	cp := copyImageToBufferInfo2{
		SType: stCopyImageToBufferInfo2, SrcImage: image, SrcImageLayout: vkImageLayoutTransferSrc,
		DstBuffer: buf, RegionCount: 1, PRegions: &region,
	}
	a.cmdCopyImageToBuffer2(b.cmd, &cp)
	require.Zero(t, a.endCommandBuffer(b.cmd))

	cmd := b.cmd
	si := submitInfo{SType: stSubmitInfo, CommandBufferCount: 1, PCommandBuffers: &cmd}
	require.Zero(t, a.queueSubmit(b.queue, 1, &si, b.fence))
	require.Zero(t, a.waitForFences(b.dev, 1, &b.fence, 1, uint64(fenceTimeout)))
	a.resetFences(b.dev, 1, &b.fence)
}

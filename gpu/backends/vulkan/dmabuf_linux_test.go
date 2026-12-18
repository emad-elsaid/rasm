//go:build linux && !js

// Dmabuf export tests: render into exported images and verify the pixels
// through mmap (linear) or an independent import into a second Vulkan image.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"github.com/emad-elsaid/bui-go/gpu"
)

const modLinear = 0

func dmabufBackend(t testing.TB) *Backend {
	t.Helper()
	b, err := New()
	if err != nil {
		t.Skipf("no Vulkan device: %v", err)
	}
	t.Cleanup(b.Close)
	if b.DmabufFormats() == nil {
		t.Skip("device lacks dmabuf export")
	}

	return b
}

func hasMod(f DmabufFormat, m uint64) bool {
	return slices.Contains(f.Modifiers, m)
}

func readbackScene(t *testing.T, b *Backend, scene func(gpu.Sink)) []uint32 {
	t.Helper()
	require.NoError(t, b.UseDmabufImage(-1))
	scene(b.Sink())
	w, h := b.FrameSize()
	px := make([]uint32, w*h)
	require.NoError(t, b.ReadFrame(px))

	return px
}

// importRead imports plane fds into a second image and reads it back.
func importRead(t *testing.T, b *Backend, img DmabufImage) []uint32 {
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
		Size:        uint64(n),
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

func mmapRead(t *testing.T, img DmabufImage) []uint32 {
	t.Helper()
	p := img.Planes[0]
	size := int(p.Offset) + int(p.Stride)*img.Height
	data, err := syscall.Mmap(p.FD, 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		t.Skipf("dmabuf mmap: %v", err)
	}
	defer func() { _ = syscall.Munmap(data) }()

	out := make([]uint32, img.Width*img.Height)
	for y := range img.Height {
		row := data[int(p.Offset)+y*int(p.Stride):]
		for x := range img.Width {
			out[y*img.Width+x] = *(*uint32)(unsafe.Pointer(&row[x*4]))
		}
	}

	return out
}

func freePlanes(imgs []DmabufImage) {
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
			imgs, err := b.NewDmabufImages(parityW, parityH, 2, DRMFormatARGB8888, mods)
			require.NoError(t, err)
			defer freePlanes(imgs)
			defer b.FreeDmabufImages()
			want := readbackScene(t, b, parityScene)

			for round := range 4 {
				i := round % 2
				require.NoError(t, b.UseDmabufImage(i))
				parityScene(b.Sink())
				require.ErrorIs(t, b.ReadFrame(want), ErrDmabufFrame)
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
				require.Equal(t, want, readbackScene(t, b, parityScene))
			}
		})
	}
}

func TestBackend_NewDmabufImages(t *testing.T) {
	b := dmabufBackend(t)
	f := b.DmabufFormats()[0]
	imgs, err := b.NewDmabufImages(parityW, parityH, 1, DRMFormatXRGB8888, f.Modifiers)
	require.NoError(t, err)

	want := readbackScene(t, b, parityScene)
	freePlanes(imgs)
	require.NoError(t, b.UseDmabufImage(0))
	parityScene(b.Sink())

	b.FreeDmabufImages()
	b.FreeDmabufImages()
	require.Error(t, b.UseDmabufImage(0))
	require.Equal(t, want, readbackScene(t, b, parityScene))

	_, err = b.NewDmabufImages(parityW, parityH, 1, 0x1234, f.Modifiers)
	require.Error(t, err)
	_, err = b.NewDmabufImages(parityW, parityH, 1, DRMFormatARGB8888, []uint64{0xdeadbeef})
	require.Error(t, err)
	require.Equal(t, want, readbackScene(t, b, parityScene))

	imgs, err = b.NewDmabufImages(32, 32, 1, DRMFormatARGB8888, f.Modifiers)
	require.NoError(t, err)
	defer freePlanes(imgs)
	require.NoError(t, b.UseDmabufImage(0))
	parityScene(b.Sink())
	require.ErrorIs(t, b.ReadFrame(want), ErrDmabufSize, "size mismatch surfaces as a frame error")
	require.Equal(t, want, readbackScene(t, b, parityScene), "size error clears on returning to readback")
	require.NoError(t, b.UseDmabufImage(0))
	parityScene(b.Sink())
	require.ErrorIs(t, b.ReadFrame(want), ErrDmabufSize)
	b.FreeDmabufImages()
	require.Equal(t, want, readbackScene(t, b, parityScene), "size error clears on free")
}

func bigScene(s gpu.Sink) {
	s.BeginFrame(1920, 1080)
	s.ClearRect(0, 0, 1920, 1080, [4]float32{0.1, 0.1, 0.1, 1})
	c := [4]float32{0.2, 0.5, 0.9, 1}

	for i := range 200 {
		x, y := float32(i%20*90), float32(i/20*100)
		s.Triangles([][2]float32{{x, y}, {x + 80, y}, {x, y + 90}}, [][4]float32{c, c, c})
	}
	s.Text(20, 40, "The quick brown fox jumps over the lazy dog", 18, [4]float32{1, 1, 1, 1})
	s.EndFrame()
}

func BenchmarkReadbackFrame(bn *testing.B) {
	b := dmabufBackend(bn)
	px := make([]uint32, 1920*1080)
	bigScene(b.Sink())
	bn.ResetTimer()

	for range bn.N {
		bigScene(b.Sink())
		_ = b.ReadFrame(px)
	}
}

func BenchmarkDmabufFrame(bn *testing.B) {
	b := dmabufBackend(bn)
	imgs, err := b.NewDmabufImages(1920, 1080, 2, DRMFormatARGB8888, b.DmabufFormats()[0].Modifiers)
	if err != nil {
		bn.Fatal(err)
	}
	defer freePlanes(imgs)
	bn.ResetTimer()

	for i := range bn.N {
		_ = b.UseDmabufImage(i % 2)
		bigScene(b.Sink())
	}
}

func TestBackend_UseDmabufImage(t *testing.T) {
	b := dmabufBackend(t)
	imgs, err := b.NewDmabufImages(1920, 1080, 2, DRMFormatARGB8888, b.DmabufFormats()[0].Modifiers)
	require.NoError(t, err)
	defer freePlanes(imgs)
	px := make([]uint32, 1920*1080)
	avg := func(f func(i int)) time.Duration {
		f(0)
		start := time.Now()

		for i := range 30 {
			f(i)
		}

		return time.Since(start) / 30
	}
	dma := avg(func(i int) {
		_ = b.UseDmabufImage(i % 2)
		bigScene(b.Sink())
	})
	_ = b.UseDmabufImage(-1)
	rb := avg(func(int) {
		bigScene(b.Sink())
		_ = b.ReadFrame(px)
	})
	t.Logf("1080p per frame: dmabuf %v, readback %v", dma, rb)
}

func TestBackend_DrmDevices(t *testing.T) {
	b := dmabufBackend(t)
	primary, render, ok := b.DrmDevices()
	if !ok {
		t.Skip("driver lacks VK_EXT_physical_device_drm")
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

func importImage(t *testing.T, b *Backend, img DmabufImage) uint64 {
	t.Helper()
	a := b.api

	layouts := make([]subresourceLayout, len(img.Planes))
	for i, p := range img.Planes {
		layouts[i] = subresourceLayout{Offset: uint64(p.Offset), RowPitch: uint64(p.Stride)}
	}
	explicit := imageDrmModifierExplicitCreateInfo{
		SType: stImageDrmModifierExplicitCreate, Modifier: img.Modifier,
		PlaneCount: uint32(len(layouts)), PlaneLayout: &layouts[0],
	}
	ext := externalMemoryImageCreateInfo{
		SType: stExternalMemoryImageCreateInfo, PNext: unsafe.Pointer(&explicit), HandleTypes: vkHandleTypeDmabuf,
	}
	ci := imageCreateInfo{
		SType: stImageCreateInfo, PNext: unsafe.Pointer(&ext), ImageType: vkImageType2D,
		Format: vkFormatBGRA8UNorm, Extent: extent3D{uint32(img.Width), uint32(img.Height), 1}, MipLevels: 1,
		ArrayLayers: 1, Samples: vkSampleCount1, Tiling: vkImageTilingDrmModifier,
		Usage: vkImageUsageTransferSrc, SharingMode: vkSharingModeExclusive,
	}
	var image uint64
	if res := a.createImage(b.dev, &ci, nil, &image); res != 0 {
		t.Skipf("import image unsupported for modifier %#x: %d", img.Modifier, res)
	}

	return image
}

func importMemory(t *testing.T, b *Backend, img DmabufImage, image uint64) uint64 {
	t.Helper()
	a := b.api
	var req memoryRequirements
	a.imageMemoryReqs(b.dev, image, &req)
	idx, err := b.memoryType(req.MemoryTypeBits, 0)
	require.NoError(t, err)

	fd, err := syscall.Dup(img.Planes[0].FD)
	require.NoError(t, err)
	imp := importMemoryFdInfoKHR{SType: stImportMemoryFdInfoKHR, HandleType: vkHandleTypeDmabuf, Fd: int32(fd)}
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

func copyImportedImage(t *testing.T, b *Backend, img DmabufImage, image, buf uint64) {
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
		ImageExtent:      extent3D{uint32(img.Width), uint32(img.Height), 1},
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

func TestDmabufImageInfo(t *testing.T) {
	ci := dmabufImageInfo(4, 4, nil)
	require.NotZero(t, ci.Usage&vkImageUsageTransferSrc, "ReadDmabufImage copies the image out")
	require.NotZero(t, ci.Usage&vkImageUsageColorAttachment)
}

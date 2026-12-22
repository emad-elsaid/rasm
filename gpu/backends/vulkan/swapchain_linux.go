//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// The optional X11 surface: swapchain, acquire, copy and present.

package vulkan

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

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

	return pickSurfaceFormat(formats[:count])
}

// pickSurfaceFormat chooses the first supported layout: BGRA8 is preferred
// because surface implementations must support it and the present copy then
// stays a byte copy, RGBA8 is the second choice. sRGB and non-8-bit formats
// are rejected: ReadFrame cannot unpack them.
func pickSurfaceFormat(formats []surfaceFormat) (surfaceFormat, error) {
	var rgba, bgra *surfaceFormat

	for i := range formats {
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

	return surfaceFormat{}, fmt.Errorf("%w: no RGBA8/BGRA8 UNORM surface format", ErrNoPresent)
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
	if b.immediate {
		ci.PresentMode = vkPresentModeImmediate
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

	if err := b.createSwapchainSemaphores(n); err != nil {
		return err
	}

	b.swapImages = imgs[:n]
	b.swapLayout = make([]uint32, n)
	b.swapFmt = f.Format
	b.swapW, b.swapH = int(extent.Width), int(extent.Height)
	b.swapReqW, b.swapReqH = w, h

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

	if b.dmaTarget() != nil {
		return ErrDmabufFrame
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
	for range 2 {
		var idx uint32

		res := b.api.acquireNextImage(b.dev, b.swap, uint64(fenceTimeout), b.acquireSem, 0, &idx)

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

	if res := a.waitForFences(b.dev, 1, &b.pfence, 1, uint64(fenceTimeout)); res != 0 {
		return fmt.Errorf("vulkan: present fence: %d", res)
	}

	a.resetFences(b.dev, 1, &b.pfence)

	return nil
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

//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Window presentation via X11 copies or direct Android color attachments.

package vulkan

import (
	"fmt"
)

type directSwap struct {
	window uintptr
	origin offset2D
	index  int
	images []swapAttachment
}

type swapAttachment struct {
	view, fb uint64
}

func androidSurface(a *api, inst uint64, window uintptr) (uint64, error) {
	queries := a.surfaceSupport != nil && a.surfaceCapabilities != nil && a.surfaceFormats != nil
	if !queries || a.createAndroidSurface == nil || a.destroySurface == nil {
		return 0, ErrNoSurface
	}

	ci := androidSurfaceCreateInfoKHR{SType: stAndroidSurfaceCreateInfoKHR, Window: window}

	var surface uint64

	if res := a.createAndroidSurface(inst, &ci, nil, &surface); res != vkSuccess || surface == 0 {
		return 0, fmt.Errorf("%w: vkCreateAndroidSurfaceKHR %d", ErrNoSurface, res)
	}

	return surface, nil
}

func canPresent(a *api) bool {
	return a.createSwapchain != nil && a.destroySwapchain != nil && a.getSwapchainImages != nil &&
		a.acquireNextImage != nil && a.queuePresent != nil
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

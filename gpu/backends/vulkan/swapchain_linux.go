//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// The optional X11 surface: swapchain, acquire, copy and present.

package vulkan

import (
	"fmt"
)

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

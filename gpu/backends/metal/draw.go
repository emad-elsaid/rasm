// SPDX-License-Identifier: GPL-3.0-or-later

// Package metal renders the toolkit primitive stream with Metal on macOS.
package metal

import "github.com/emad-elsaid/rasm/gpu/backends/internal/frame"

type scissor struct{ X, Y, Width, Height int }

func clip(draw frame.Draw, width, height int) (scissor, bool) {
	x, y, w, h := draw.Scissor[0], draw.Scissor[1], draw.Scissor[2], draw.Scissor[3]
	if w <= 0 || h <= 0 {
		return scissor{Width: width, Height: height}, width > 0 && height > 0
	}

	if x >= width || y >= height || x <= -w || y <= -h {
		return scissor{}, false
	}

	if x < 0 {
		w += x

		x = 0
	}

	if y < 0 {
		h += y

		y = 0
	}

	return scissor{x, y, min(width-x, w), min(height-y, h)}, true
}

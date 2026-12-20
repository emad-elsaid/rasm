// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import "github.com/emad-elsaid/bui-go/kit"

// Track sets a fixed header label and a relative height in row units (default one).
type Track struct {
	Label  string
	Height int
}

// Opt configures the visible tracks, time ruler and user gestures.
type Opt struct {
	kit.Opt
	Rows      int // Visible tracks, default 1.
	Tracks    []Track
	Step      float64 // Positive values snap ruler ticks, scrubbing, range endpoints and edits.
	Editable  bool
	NoOverlap bool // Reject edits that overlap other intervals on the same track.
	Format    func(float64) string
	OnSelect  func(int) // Primary selection, or -1 when cleared.
	OnSeek    func(float64)
	OnRange   func(start, end float64)
	OnEdit    func([]Event) // Committed snapshot in original event order.
}

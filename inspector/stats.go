// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"time"

	"github.com/emad-elsaid/rasm"
)

// Stats describes one render pass; elapsed time ends at raster submission.
type Stats struct {
	Elapsed, Layout, Paint, Submit time.Duration
	Layouts, Draws, Pixels         int
	Regions                        []rasm.Rect
}

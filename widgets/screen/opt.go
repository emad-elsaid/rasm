// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/area"
)

// Opt configures the initial layout and screen event handlers.
type Opt struct {
	rasm.Opt
	Axis        int     // AxisV (left/right) or AxisH (top/bottom)
	Factor      float32 // 0.5 when zero
	Saved       string  // a saved arrangement; the host refills editors
	ResizeOnly  bool    // allow only edge dragging
	Transparent bool    // the host draws the regions' contents
	OnArea      func(area *area.Area, index, kind int)
	OnWindow    func(area *area.Area) // called when an area is dragged out of the window
	OnChange    func(layout string)
}

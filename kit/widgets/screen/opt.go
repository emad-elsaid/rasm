// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
)

// Opt configures the initial layout and screen event handlers.
type Opt struct {
	kit.Opt
	Axis        int     // AxisV (left/right) or AxisH (top/bottom)
	Factor      float32 // 0.5 when zero
	Saved       string  // a saved arrangement; the host refills editors
	ResizeOnly  bool    // only the edges drag (upstream ops="resize")
	Transparent bool    // the host draws the regions' contents
	OnArea      func(area *area.Area, index, kind int)
	OnWindow    func(area *area.Area) // upstream's on_window: dragged out of the window
	OnChange    func(layout string)
}

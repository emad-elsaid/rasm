// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
)

// Opt configures scene rendering, device cleanup and optional interaction callbacks.
type Opt struct {
	rasm.Opt
	Tooltip  rasm.Widget
	Render   gpu.RenderFunc
	Close    func(gpu.Device) // Detach scene resources and retire them via Device.Retire.
	Fallback func(*rasm.Renderer, image.Rectangle, error)

	OnFrame   func()
	OnPress   func(*input.Event) int
	OnMove    func(*input.Event) int
	OnRelease func(*input.Event) int
	OnWheel   func(*input.Event) int
	OnKey     func(*input.Event) int
}

// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Opt configures scene rendering, device cleanup and optional interaction callbacks.
type Opt struct {
	rasm.Opt
	Render   gpu.RenderFunc
	Close    func(gpu.Device) // Detach scene resources and retire them via Device.Retire.
	Fallback func(*rasm.Renderer, image.Rectangle, error)

	OnFrame   func()
	OnPress   func(*rasm.InputEvent) int
	OnMove    func(*rasm.InputEvent) int
	OnRelease func(*rasm.InputEvent) int
	OnWheel   func(*rasm.InputEvent) int
	OnKey     func(*rasm.InputEvent) int
}

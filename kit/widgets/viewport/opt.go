// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures scene rendering, device cleanup and optional interaction callbacks.
type Opt struct {
	kit.Opt
	Render   gpu.RenderFunc
	Close    func(gpu.Device) // Detach scene resources and retire them via Device.Retire.
	Fallback func(*kit.Renderer, kit.Rect, error)

	OnFrame   func()
	OnPress   func(*kit.InputEvent) int
	OnMove    func(*kit.InputEvent) int
	OnRelease func(*kit.InputEvent) int
	OnWheel   func(*kit.InputEvent) int
	OnKey     func(*kit.InputEvent) int
}

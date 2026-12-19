// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "github.com/emad-elsaid/bui-go/gpu"

// Device returns the current frame's borrowed GPU device or nil during software rendering and measurement.
func (rd *Renderer) Device() gpu.Device {
	return rd.R.Device()
}

// DrawTarget composites a retained GPU image in widget draw order with the current clip.
func (rd *Renderer) DrawTarget(rect Rect, target gpu.Target) error {
	return rd.DrawTargetAlpha(rect, target, 1)
}

// DrawTargetAlpha draws a target with opacity in [0,1] without changing its pixels.
func (rd *Renderer) DrawTargetAlpha(rect Rect, target gpu.Target, alpha float32) error {
	return rd.R.DrawTarget(float32(rect.Xmin), float32(rect.Ymin), float32(rect.W()), float32(rect.H()), target, alpha)
}

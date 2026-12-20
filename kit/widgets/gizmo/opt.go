// SPDX-License-Identifier: GPL-3.0-or-later

package gizmo

import "github.com/emad-elsaid/bui-go/kit"

// Mode selects the handles shown around the pivot.
type Mode uint8

// Transform tools use world axes; Bounds resizes around the opposite side.
const (
	Translate Mode = iota
	Rotate
	Scale
	Bounds
)

// Transform stores axis offsets, angles in radians and positive scale factors.
type Transform struct {
	Translation, Rotation, Scale [3]float64
}

// Opt configures the projection and the active tool.
type Opt struct {
	kit.Opt
	Mode     Mode
	Axes     [3]complex128 // screen pixels per unit, real right and imaginary down
	Size     [3]float64    // unscaled box dimensions in model units
	Snap     float64       // drag step in model units, radians or scale factors
	OnChange func(Transform)
}

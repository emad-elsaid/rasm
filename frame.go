// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Geometry managers.
const (
	GeomNone = iota
	GeomPack
	GeomGrid
	GeomPlace
)

// Anchors.
const (
	AnchorN = 1
	AnchorS = 2
	AnchorW = 4
	AnchorE = 8
)

// Image fit modes.
const (
	FitFill = iota
	FitContain
	FitCover
	FitNone
	FitScaleDown
)

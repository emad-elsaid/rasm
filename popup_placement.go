// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// PopupPlacement positions a popup at a point, beside a menu row or by default below its owner.
type PopupPlacement struct {
	AtX, AtY     int
	SideX, SideY int
	SideXL       int
	FitWindow    bool // The popup handles overflow within a smaller viewport.
	CaptureKeys  bool // Route keys to the top popup while retaining editor focus.
}

// Reset marks every placement field unset.
func (pl *PopupPlacement) Reset() {
	pl.AtX, pl.AtY = PlaceNone, PlaceNone
	pl.SideX, pl.SideY, pl.SideXL = PlaceNone, PlaceNone, PlaceNone
}

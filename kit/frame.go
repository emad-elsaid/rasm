// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Geometry managers (BK_GEOM_*).
const (
	GeomNone = iota
	GeomPack
	GeomGrid
	GeomPlace
)

// Anchors (BK_ANCHOR_*).
const (
	AnchorN = 1
	AnchorS = 2
	AnchorW = 4
	AnchorE = 8
)

// SetGeometry replaces frame layout settings, preserving any screen region on the child.
func (n *Base) SetGeometry(g Geom) {
	g.Rowspan = max(1, g.Rowspan)
	g.Columnspan = max(1, g.Columnspan)
	if n.Geom != nil {
		if g.Region == nil {
			g.Region = n.Geom.Region
		}
		if *n.Geom == g {
			return
		}
	}
	n.Geom = &g
	n.Relayout()
}

// Image fit modes (BK_FIT_*).
const (
	FitFill = iota
	FitContain
	FitCover
	FitNone
	FitScaleDown
)

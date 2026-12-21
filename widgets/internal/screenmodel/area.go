// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
)

const (
	areaGrid        = 1
	areaMinX        = 29
	headerPaddingY  = 6
	headerYUnscaled = 20 + headerPaddingY
	uBorderWidth    = 2
)

// Unscaled screen metrics.
const (
	iconDefaultHeightToolbar = 32
	uiToolbarColumn          = 1.25 * iconDefaultHeightToolbar
	uiToolbarMargin          = 0.5 * iconDefaultHeightToolbar
	uiToolbarWidth           = uiToolbarMargin + uiToolbarColumn
	uiSidebarPanelWidth      = 280
	uiNavigationRegionWidth  = 160
	uiPanelCategoryMinWidth  = 26
	uiPanelCategoryMinSnap   = 90
)

// Region types in layout order.
const (
	RgnHeader = iota
	RgnToolHeader
	RgnFooter
	RgnAssetShelf
	RgnChannels
	RgnNavBar
	RgnTools
	RgnUI
	RgnExecute
	RgnHUD
	RgnWindow
	RgnNum
)

// Region alignments.
const (
	RgnAlignNone   = 0
	RgnAlignTop    = 1
	RgnAlignBottom = 2
	RgnAlignLeft   = 3
	RgnAlignRight  = 4
	RgnAlignFloat  = 7
)

// Region flags.
const (
	RgnFlagHidden       = 1 << 0
	RgnFlagTooSmall     = 1 << 1
	RgnFlagNoUserResize = 1 << 4
	RgnFlagSizeClampX   = 1 << 5
	RgnFlagSizeClampY   = 1 << 6
)

// Region holds the geometry and visibility of an area's child.
type Region = rasm.Region

// regionTypeDef defines the layout rules for a region type.
type regionTypeDef struct {
	Name         string // the "region" property value
	Alignment    int    // default side
	AlignMask    int    // sides it may take (1 << RgnAlign*)
	PrefSizeX    int
	PrefSizeY    int
	Overlap      bool // allows overlap with the main view
	CategoryTabs bool // displays category tabs
	FixedHeight  bool // headers and footers: their height is the header size
	SnapSize     func(region *Region, size, axis int) int
}

func toolsSnapSize(region *Region, size, axis int) int {
	if axis != 0 {
		return size
	}

	column, margin := float32(uiToolbarColumn), float32(uiToolbarMargin)
	snapUnits := [3]float32{column + margin, 2*column + margin, 2.7*column + margin}
	bestDiff, bestSize := 1<<30, size

	if float32(size) <= snapUnits[2] {
		for i := range 3 {
			testSize := int(snapUnits[i])
			testDiff := rasm.AbsInt(testSize - size)

			if testDiff < bestDiff {
				bestSize = testSize
				bestDiff = testDiff
			}
		}
	}

	return bestSize
}

func panelSnapSize(region *Region, size, axis int) int {
	// Narrow panels snap to the width of the category tabs.
	if axis == 0 && size < uiPanelCategoryMinSnap {
		return uiPanelCategoryMinWidth
	}

	return size
}

const (
	sidesTB = (1 << RgnAlignTop) | (1 << RgnAlignBottom)
	sidesLR = (1 << RgnAlignLeft) | (1 << RgnAlignRight)
)

// shared: all areas resolve region names and IDs through the same definitions.
var gRegionTypes = [RgnNum]regionTypeDef{
	RgnHeader: {
		Name: "header", Alignment: RgnAlignTop, AlignMask: sidesTB, PrefSizeY: headerYUnscaled,
		FixedHeight: true,
	},
	RgnToolHeader: {
		Name: "tool_header", Alignment: RgnAlignTop, AlignMask: sidesTB, PrefSizeY: headerYUnscaled,
		Overlap: true, FixedHeight: true,
	},
	RgnFooter: {
		Name: "footer", Alignment: RgnAlignBottom, AlignMask: sidesTB, PrefSizeY: headerYUnscaled,
		Overlap: true, FixedHeight: true,
	},
	// Reserve one preview row plus shelf padding.
	RgnAssetShelf: {
		Name: "asset_shelf", Alignment: RgnAlignBottom, AlignMask: sidesTB, PrefSizeY: 120,
		Overlap: true,
	},
	RgnChannels: {Name: "channels", Alignment: RgnAlignLeft, AlignMask: sidesLR, PrefSizeX: 200},
	RgnNavBar: {
		Name: "nav_bar", Alignment: RgnAlignLeft, AlignMask: sidesLR,
		PrefSizeX: uiNavigationRegionWidth,
	},
	RgnTools: {
		Name: "toolbar", Alignment: RgnAlignLeft, AlignMask: sidesLR, PrefSizeX: uiToolbarWidth,
		Overlap: true, SnapSize: toolsSnapSize,
	},
	RgnUI: {
		Name: "sidebar", Alignment: RgnAlignRight, AlignMask: sidesLR, PrefSizeX: uiSidebarPanelWidth,
		Overlap: true, CategoryTabs: true, SnapSize: panelSnapSize,
	},
	RgnExecute: {
		Name: "execute", Alignment: RgnAlignBottom, AlignMask: sidesTB, PrefSizeY: headerYUnscaled,
		FixedHeight: true,
	},
	RgnHUD: {
		Name: "hud", Alignment: RgnAlignFloat, AlignMask: 1 << RgnAlignFloat,
		Overlap: true,
	},
	RgnWindow: {Name: "window", Alignment: RgnAlignNone, AlignMask: 1 << RgnAlignNone},
}

func regionTypeInfo(typ int) *regionTypeDef {
	return &gRegionTypes[rasm.ClampI(typ, 0, RgnNum-1)]
}

func regionTypeFromName(name string) int {
	for i := range RgnNum {
		if gRegionTypes[i].Name == name {
			return i
		}
	}

	return -1
}

func regionIsHeaderAny(typ int) bool {
	return typ == RgnHeader || typ == RgnToolHeader || typ == RgnFooter
}

func regionImplicitType(n *rasm.Base) int {
	if rasm.Is[*areaheader.Areaheader](n) {
		return RgnHeader
	}

	if rasm.Is[*sidebar.Sidebar](n) {
		return RgnUI
	}

	return RgnWindow
}

func regionWanted(n *rasm.Base) bool {
	if rgnOf(n) != nil {
		return rgnOf(n).Type != RgnWindow
	}

	return regionImplicitType(n) != RgnWindow
}

func regionEnsure(n *rasm.Base) *Region {
	if r := rgnOf(n); r != nil {
		return r
	}

	r := &Region{Type: regionImplicitType(n)}

	r.Alignment = regionTypeInfo(r.Type).Alignment

	if n.Geom == nil {
		n.Geom = &rasm.Geom{Rowspan: 1, Columnspan: 1}
	}

	n.Geom.Region = r

	return r
}

// regionOf returns nil unless the node is a region child of an area.
func regionOf(n *rasm.Base) *Region {
	if n.Parent == nil || AreaOf(n.Parent) == nil {
		return nil
	}

	r := rgnOf(n)
	if r == nil && regionImplicitType(n) != RgnWindow {
		r = regionEnsure(n)
	}

	if r != nil && r.Type != RgnWindow {
		return r
	}

	return nil
}

func (area *Area) region(typ int) *rasm.Base {
	for _, c := range area.Kids {
		r := regionOf(c)
		if r != nil {
			if r.Type == typ {
				return c
			}
		} else if typ == RgnWindow {
			return c
		}
	}

	return nil
}

// space returns the bounds of the screen or standalone area.
func (area *Area) space() rasm.Rect {
	if screen := area.screen(); screen != nil {
		return rasm.NodeRect(screen)
	}

	return rasm.NodeRect(area)
}

func spaceFromWindow(space rasm.Rect, wx, wy int) (x, y int) {
	return wx - space.Xmin, space.H() - 1 - (wy - space.Ymin)
}

// spaceToWindow converts a y-up screen rectangle to window coordinates.
func spaceToWindow(space rasm.Rect, r *rasm.Rect) rasm.Rect {
	return rasm.Rect{
		Xmin: space.Xmin + r.Xmin,
		Ymin: space.Ymin + (space.H() - 1 - r.Ymax),
		Xmax: space.Xmin + r.Xmax + 1,
		Ymax: space.Ymin + (space.H() - 1 - r.Ymin) + 1,
	}
}

func regionIsHidden(region *Region) bool {
	return region.Flag&RgnFlagHidden != 0
}

// Overlapping regions float above the remaining space instead of consuming it.
func rctConsumeX(remainder *rasm.Rect, region *Region, fromRight bool) {
	if region.Overlap {
		return
	}

	if fromRight {
		remainder.Xmax = region.WinRct.Xmin - 1
	} else {
		remainder.Xmin = region.WinRct.Xmax + 1
	}
}

// dir specifies the dimension to check, not the split edge.
func rctFits(rect *rasm.Rect, dirAxis int, size int) int {
	if dirAxis == AxisH {
		return rect.SizeX() + 1 - size
	}

	return rect.SizeY() + 1 - size
}

// orderedRegions returns regions in layout order with the main view last.
func (area *Area) orderedRegions(limit int) []*rasm.Base {
	out := make([]*rasm.Base, 0, limit)
	for typ := 0; typ < RgnNum && len(out) < limit; typ++ {
		for _, c := range area.Kids {
			if len(out) >= limit {
				break
			}

			r := regionOf(c)
			if r != nil {
				if r.Type == typ {
					out = append(out, c)

					break // one region of each type
				}
			} else if typ == RgnWindow {
				out = append(out, c)

				break
			}
		}
	}

	return out
}

// regionOverlapFix checks for earlier overlapping regions on the same side.
func (area *Area) regionOverlapFix(regions []*rasm.Base, index int) {
	region := rgnOf(regions[index])
	align1 := 0
	iter := index - 1
	align := region.Alignment

	for ; iter >= 0; iter-- {
		ri := regionOf(regions[iter])
		if ri == nil || regionIsHidden(ri) || !ri.Overlap || ri.Alignment == RgnAlignFloat {
			continue
		}

		align1 = ri.Alignment
		if _, ok := ri.WinRct.Isect(region.WinRct); ok {
			if align1 != align {
				region.Flag |= RgnFlagTooSmall // left overlapping right or vice-versa

				return
			}

			break // our previous region on the same side
		}
	}

	if iter >= 0 {
		ri := rgnOf(regions[iter])

		switch align1 {
		case RgnAlignLeft:
			if region.WinRct.Xmax+ri.WinX > area.winX-rasm.RendererOf(area).Unit() {
				region.Flag |= RgnFlagTooSmall

				return
			}

			region.WinRct.Translate(ri.WinX, 0)
		case RgnAlignRight:
			if region.WinRct.Xmin-ri.WinX < rasm.RendererOf(area).Unit() {
				region.Flag |= RgnFlagTooSmall

				return
			}

			region.WinRct.Translate(-ri.WinX, 0)
		}
	}

	checkOverlapAfterShift(regions, index, region, align)
}

func checkOverlapAfterShift(regions []*rasm.Base, index int, region *Region, align int) {
	for iter := index - 1; iter >= 0; iter-- {
		ri := regionOf(regions[iter])
		if ri == nil || regionIsHidden(ri) || !ri.Overlap || ri.Alignment == RgnAlignFloat {
			continue
		}

		if ri.Alignment != align {
			if _, ok := ri.WinRct.Isect(region.WinRct); ok {
				region.Flag |= RgnFlagTooSmall

				return
			}
		}
	}
}

func regionPreferredSize(rd *rasm.Renderer, node *rasm.Base, region *Region, info *regionTypeDef) (int, int) {
	alignment := region.Alignment
	naturalW, naturalH := 0, 0

	if alignment == RgnAlignFloat {
		naturalW, naturalH = rasm.Natural(node, rd) // the HUD sizes itself to its panel
	}

	var prefSizeX int

	switch {
	case alignment == RgnAlignFloat:
		prefSizeX = naturalW
	case region.SizeX > 1:
		prefSizeX = int(rd.Scale() * (float32(region.SizeX) + 0.5))
	default:
		prefSizeX = int(rd.Scale() * float32(info.PrefSizeX))
	}

	var prefSizeY int

	switch {
	case info.FixedHeight:
		prefSizeY = screenHeadersize(rd)
	case alignment == RgnAlignFloat:
		prefSizeY = naturalH
	case region.SizeY > 1:
		prefSizeY = int(rd.Scale() * (float32(region.SizeY) + 0.5))
	default:
		prefSizeY = int(rd.Scale() * float32(info.PrefSizeY))
	}

	return prefSizeX, prefSizeY
}

func regionFloatRect(rd *rasm.Renderer, region *Region, overlapRemainder *rasm.Rect, prefSizeX, prefSizeY int) {
	// Aligns to the lower left of the area (only the HUD floats).
	margin := *overlapRemainder
	margin.Resize(max(0, overlapRemainder.SizeX()-rd.Unit()/2),
		max(0, overlapRemainder.SizeY()-rd.Unit()/2))

	region.WinRct.Xmin = margin.Xmin + region.OffsetX
	region.WinRct.Ymin = margin.Ymin + region.OffsetY
	region.WinRct.Xmax = region.WinRct.Xmin + prefSizeX - 1
	region.WinRct.Ymax = region.WinRct.Ymin + prefSizeY - 1
	region.WinRct, _ = region.WinRct.Isect(margin)

	if region.WinRct.SizeX() != prefSizeX-1 {
		region.Flag |= RgnFlagSizeClampX
	}

	if region.WinRct.SizeY() != prefSizeY-1 {
		region.Flag |= RgnFlagSizeClampY
	}

	test := rasm.Rect{
		Xmin: region.WinRct.Xmin, Xmax: region.WinRct.Xmin + rd.Unit(),
		Ymin: region.WinRct.Ymin, Ymax: region.WinRct.Ymin + rd.Unit(),
	}

	test, _ = test.Isect(margin)

	if test.SizeX() < rd.Unit() || test.SizeY() < rd.Unit() {
		region.Flag |= RgnFlagTooSmall
	}
}

func regionVerticalRect(rd *rasm.Renderer, region *Region, winrct *rasm.Rect, prefSizeY int) {
	if prefSizeY == 0 || rctFits(winrct, AxisV, prefSizeY) < int(rd.Px())*-2 {
		region.Flag |= RgnFlagTooSmall

		return
	}

	fac := rctFits(winrct, AxisV, prefSizeY)
	if fac < 0 {
		prefSizeY += fac
	}

	region.WinRct = *winrct
	if region.Alignment == RgnAlignTop {
		region.WinRct.Ymin = region.WinRct.Ymax - prefSizeY + 1
		winrct.Ymax = region.WinRct.Ymin - 1
	} else {
		region.WinRct.Ymax = region.WinRct.Ymin + prefSizeY - 1
		winrct.Ymin = region.WinRct.Ymax + 1
	}

	winrct.Sanitize()
}

func regionHorizontalRect(rd *rasm.Renderer, region *Region, info *regionTypeDef, winrct *rasm.Rect, prefSizeX int) {
	alignment := region.Alignment

	width := winrct.SizeX() + 1
	switch {
	case prefSizeX == 0:
		region.Flag |= RgnFlagTooSmall
	case width < prefSizeX:
		minimum := int(rd.Scale() * float32(uiToolbarWidth))
		if info.CategoryTabs {
			minimum = int(rd.Scale() * float32(uiPanelCategoryMinSnap))
		}

		switch {
		case width > minimum:
			region.WinRct = *winrct // adjust width to fit
			rctConsumeX(winrct, region, alignment == RgnAlignRight)
			winrct.Sanitize()
		case info.CategoryTabs:
			// Too narrow for content so show only the category tabs.
			catMin := int(float32(uiPanelCategoryMinWidth) * rd.Scale())

			region.WinRct = *winrct

			if alignment == RgnAlignRight {
				region.WinRct.Xmin = region.WinRct.Xmax - catMin + 1
			} else {
				region.WinRct.Xmax = region.WinRct.Xmin + catMin - 1
			}

			rctConsumeX(winrct, region, alignment == RgnAlignRight)
			winrct.Sanitize()
		default:
			region.Flag |= RgnFlagTooSmall
		}
	default:
		fac := rctFits(winrct, AxisH, prefSizeX)
		if fac < 0 {
			prefSizeX += fac
		}

		region.WinRct = *winrct
		if alignment == RgnAlignRight {
			region.WinRct.Xmin = region.WinRct.Xmax - prefSizeX + 1
			winrct.Xmax = region.WinRct.Xmin - 1
		} else {
			region.WinRct.Xmax = region.WinRct.Xmin + prefSizeX - 1
			winrct.Xmin = region.WinRct.Xmax + 1
		}

		winrct.Sanitize()
	}
}

func regionStoreSize(rd *rasm.Renderer, region *Region, isHidden bool) {
	region.WinX = region.WinRct.SizeX() + 1
	region.WinY = region.WinRct.SizeY() + 1

	if region.WinY <= uBorderWidth && !isHidden {
		region.Flag |= RgnFlagTooSmall // don't draw when just a couple pixels tall
	}

	// If the region opened normally, store this for hide/reveal usage.
	if region.WinX > 1 {
		region.SizeX = int((float32(region.WinX) + 0.5) / rd.Scale())
	}

	if region.WinY > 1 {
		region.SizeY = int((float32(region.WinY) + 0.5) / rd.Scale())
	}
}

func takeMainRect(remainder *rasm.Rect) rasm.Rect {
	main := *remainder
	if rctFits(remainder, AxisV, 1) < 0 || rctFits(remainder, AxisH, 1) < 0 {
		main.Xmax = main.Xmin
		main.Ymax = main.Ymin
	}

	*remainder = rasm.Rect{}

	return main
}

// regionRectCalc allocates space for one region, leaving the remainder for the main view.
func (area *Area) regionRectCalc(rd *rasm.Renderer, regions []*rasm.Base, index int, remainder,
	overlapRemainder *rasm.Rect,
) (rasm.Rect, bool) {
	node := regions[index]
	region := regionOf(node)

	if region == nil {
		return takeMainRect(remainder), true
	}

	info := regionTypeInfo(region.Type)
	alignment := region.Alignment
	isHidden := regionIsHidden(region)

	region.Overlap = info.Overlap && !region.OverlapOff
	region.WinRct = rasm.Rect{}

	region.Flag &^= RgnFlagTooSmall | RgnFlagSizeClampX | RgnFlagSizeClampY

	prefSizeX, prefSizeY := regionPreferredSize(rd, node, region, info)
	winrct := remainder

	if region.Overlap {
		winrct = overlapRemainder
	}

	switch {
	case isHidden: // Hidden regions still need an action zone.
	case alignment == RgnAlignFloat:
		regionFloatRect(rd, region, overlapRemainder, prefSizeX, prefSizeY)
	case rctFits(remainder, AxisV, 1) < 0 || rctFits(remainder, AxisH, 1) < 0:
		region.Flag |= RgnFlagTooSmall
	case alignment == RgnAlignTop || alignment == RgnAlignBottom:
		regionVerticalRect(rd, region, winrct, prefSizeY)
	case alignment == RgnAlignLeft || alignment == RgnAlignRight:
		regionHorizontalRect(rd, region, info, winrct, prefSizeX)
	}

	regionStoreSize(rd, region, isHidden)

	// exception for multiple overlapping regions on same spot
	if region.Overlap && alignment != RgnAlignFloat {
		area.regionOverlapFix(regions, index)
	}

	// Set WinRct for action-zones: an edge line where the region would be.
	if isHidden || region.Flag&RgnFlagTooSmall != 0 {
		regionActionEdge(region, winrct, alignment)
	}

	// After a non-overlapping region, fit overlays within the remaining space.
	if !region.Overlap {
		*overlapRemainder = *remainder
	}

	region.Visible = region.Flag&(RgnFlagHidden|RgnFlagTooSmall) == 0

	return rasm.Rect{}, false
}

func (area *Area) calcTotalRect(screen *Screen, windowRect *rasm.Rect) {
	if screen == nil { // a lone area: the whole node, no border
		area.totrct = rasm.Rect{Xmin: 0, Xmax: area.W - 1, Ymin: 0, Ymax: area.H - 1}
	} else {
		screen.setAreaRect(area, windowRect)
	}

	area.winX = area.totrct.SizeX() + 1
	area.winY = area.totrct.SizeY() + 1
}

func (area *Area) azoneAdd(typ int) *aZone {
	area.azones = append(area.azones, aZone{Type: typ})

	return &area.azones[len(area.azones)-1]
}

func (area *Area) initActionZones(screen *Screen) {
	area.azones = area.azones[:0]

	if screen == nil || screen.state != ScreenNormal ||
		screen.resizeOnly {
		return
	}

	// The left zone spans the header height; shorter right zones avoid scrollbars.
	t := area.totrct
	px := int(rasm.RendererOf(area).Px())
	hs := screenHeadersize(rasm.RendererOf(area))
	spotLeft := uiHeaderOffset(rasm.RendererOf(screen))
	spotRight := 8 * rasm.RendererOf(area).Scale()
	spotH := 0.6 * float32(rasm.RendererOf(area).Unit())
	coords := [4][4]float32{
		{float32(t.Xmin - px), float32(t.Ymin - px), float32(t.Xmin) + spotLeft, float32(t.Ymin + hs)},
		{float32(t.Xmax) - spotRight, float32(t.Ymin - px), float32(t.Xmax + px), float32(t.Ymin) + spotH},
		{float32(t.Xmin - px), float32(t.Ymax - hs), float32(t.Xmin) + spotLeft, float32(t.Ymax + px)},
		{float32(t.Xmax) - spotRight, float32(t.Ymax) - spotH, float32(t.Xmax + px), float32(t.Ymax + px)},
	}

	for i := range 4 {
		az := area.azoneAdd(azoneArea)

		az.Rect = rasm.NewRct(int(coords[i][0]), int(coords[i][2]), int(coords[i][1]), int(coords[i][3]))
	}
}

func (area *Area) fullscreenAzoneInit(region *Region) {
	az := area.azoneAdd(azoneFullscreen)
	fade := int(6.5 * float32(rasm.RendererOf(area).Unit()))

	az.Rect = rasm.NewRct(region.WinRct.Xmax-fade, region.WinRct.Xmax,
		region.WinRct.Ymax-fade, region.WinRct.Ymax)
}

func (area *Area) regionAzoneEdge(az *aZone, region *Region) {
	// Narrow regions like headers need a smaller hit-space.
	isNarrow := regionIsHeaderAny(region.Type)
	padOut := int(3 * rasm.RendererOf(area).Scale())

	if isNarrow {
		padOut = int(2 * rasm.RendererOf(area).Scale())
	}

	padIn := int(4 * rasm.RendererOf(area).Scale())
	if isNarrow {
		padIn = int(1 * rasm.RendererOf(area).Scale())
	}

	w := &region.WinRct

	switch az.Edge {
	case aeTopToBottomRight:
		az.Rect = rasm.NewRct(w.Xmin, w.Xmax, w.Ymax-padIn, w.Ymax+padOut)
	case aeBottomToTopLeft:
		az.Rect = rasm.NewRct(w.Xmin, w.Xmax, w.Ymin-padIn, w.Ymin+padOut)
	case aeLeftToTopRight:
		az.Rect = rasm.NewRct(w.Xmin-padOut, w.Xmin+padIn, w.Ymin, w.Ymax)
	case aeRightToTopLeft:
		az.Rect = rasm.NewRct(w.Xmax-padIn, w.Xmax+padOut, w.Ymin, w.Ymax)
	}
}

// regionAzoneTabPlus gives a zero-sized region an edge tab.
func (area *Area) regionAzoneTabPlus(az *aZone, region *Region) {
	edgeOffset := float32(1)
	tabSizeX := 1 * float32(rasm.RendererOf(area).Unit())
	tabSizeY := 0.5 * float32(rasm.RendererOf(area).Unit())
	w := &region.WinRct
	px := int(rasm.RendererOf(area).Px())

	switch az.Edge {
	case aeTopToBottomRight:
		add := 0
		if w.Ymax == area.totrct.Ymin {
			add = 1
		}

		az.Rect = rasm.NewRct(
			int(float32(w.Xmax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Xmax)-edgeOffset*tabSizeX),
			w.Ymax-px, int(float32(w.Ymax-add)+tabSizeY))
	case aeBottomToTopLeft:
		az.Rect = rasm.NewRct(
			int(float32(w.Xmax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Xmax)-edgeOffset*tabSizeX),
			int(float32(w.Ymin)-tabSizeY), w.Ymin+px)
	case aeLeftToTopRight:
		az.Rect = rasm.NewRct(int(float32(w.Xmin)-tabSizeY), w.Xmin+px,
			int(float32(w.Ymax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Ymax)-edgeOffset*tabSizeX))
	case aeRightToTopLeft:
		az.Rect = rasm.NewRct(w.Xmax-px, int(float32(w.Xmax)+tabSizeY),
			int(float32(w.Ymax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Ymax)-edgeOffset*tabSizeX))
	}
}

func (area *Area) regionAzoneEdgePoll(region *Region, isFullscreen bool) bool {
	if area.winY < int(float32(screenHeadersize(rasm.RendererOf(area)))*1.5) {
		return false
	}

	isHidden := region.Flag&(RgnFlagHidden|RgnFlagTooSmall) != 0
	if isHidden && isFullscreen {
		return false
	}

	if !isHidden && (region.Type == RgnHeader || region.Type == RgnToolHeader) {
		return false
	}

	return true
}

func (area *Area) addRegionZones(screen *Screen, node *rasm.Base, region *Region) {
	isFullscreen := screen != nil && screen.state == ScreenFull

	if region.Type == RgnToolHeader || region.Alignment == RgnAlignFloat {
		return
	}

	var edge int

	switch region.Alignment {
	case RgnAlignTop:
		edge = aeBottomToTopLeft
	case RgnAlignBottom:
		edge = aeTopToBottomRight
	case RgnAlignRight:
		edge = aeLeftToTopRight
	case RgnAlignLeft:
		edge = aeRightToTopLeft
	default:
		return
	}

	if !area.regionAzoneEdgePoll(region, isFullscreen) {
		return
	}

	az := area.azoneAdd(azoneRegion)

	az.Region = node
	az.Edge = edge

	if region.Flag&(RgnFlagHidden|RgnFlagTooSmall) != 0 {
		area.regionAzoneTabPlus(az, region)
	} else {
		area.regionAzoneEdge(az, region)
	}
}

func (area *Area) actionZoneAt(x, y int) *aZone {
	for i := range area.azones {
		az := &area.azones[i]
		if az.Rect.IsectPt(x, y) {
			if az.Type == azoneFullscreen {
				// Only the corner icon accepts clicks.
				click := rasm.NewRct(az.Rect.Xmax-rasm.RendererOf(area).Unit(), az.Rect.Xmax,
					az.Rect.Ymax-rasm.RendererOf(area).Unit(), az.Rect.Ymax)
				if !click.IsectPt(x, y) {
					continue
				}
			}

			return az
		}
	}

	return nil
}

func (area *Area) updateRegionSizes(rd *rasm.Renderer, screen *Screen, windowRect *rasm.Rect) {
	area.calcTotalRect(screen, windowRect)

	regions := area.orderedRegions(RgnNum)
	rect := area.totrct
	overlapRect := rect

	main := rect
	for i := range regions {
		if r, ok := area.regionRectCalc(rd, regions, i, &rect, &overlapRect); ok {
			main = r
		}
	}

	area.initActionZones(screen)

	// Hidden regions take no space, the main view takes the remainder and unrelated children stay hidden.
	space := area.space()

	for _, c := range area.Kids {
		placed := slices.Contains(regions, c)
		region := regionOf(c)

		if !placed {
			rasm.Arrange(c, area.X, area.Y, 0, 0, rd)

			continue
		}

		if region != nil {
			r := spaceToWindow(space, &region.WinRct)
			if region.Visible {
				rasm.Arrange(c, r.Xmin, r.Ymin, r.W(), r.H(), rd)
			} else {
				rasm.Arrange(c, r.Xmin, r.Ymin, 0, 0, rd)
			}

			area.addRegionZones(screen, c, region)
		} else {
			r := spaceToWindow(space, &main)
			rasm.Arrange(c, r.Xmin, r.Ymin, max(0, r.W()), max(0, r.H()), rd)
		}
	}

	if screen != nil && screen.state == ScreenFull && len(regions) > 0 {
		// the exit icon in the main region's top-right corner
		corner := Region{WinRct: main}
		area.fullscreenAzoneInit(&corner)
	}
}

func (area *Area) maxRegionSize(scaleNode *rasm.Base, edge int) int {
	scaleRegion := rgnOf(scaleNode)
	dist := area.totrct.SizeY()

	if edge == aeRightToTopLeft || edge == aeLeftToTopRight {
		dist = area.totrct.SizeX()
	}

	// Subtract the width of regions on the opposite side.
	for _, c := range area.Kids {
		region := regionOf(c)
		if region == nil || c == scaleNode || !region.Visible {
			continue
		}

		switch scaleRegion.Alignment {
		case RgnAlignLeft:
			if region.Alignment == RgnAlignRight {
				dist -= region.WinX
			}
		case RgnAlignRight:
			if region.Alignment == RgnAlignLeft {
				dist -= region.WinX
			}
		case RgnAlignTop:
			if region.Alignment == RgnAlignBottom || regionIsHeaderAny(region.Type) {
				dist -= region.WinY
			}
		case RgnAlignBottom:
			if region.Alignment == RgnAlignTop || regionIsHeaderAny(region.Type) {
				dist -= region.WinY
			}
		}
	}

	dist = int(float32(dist) / rasm.RendererOf(area).Scale())
	if scaleRegion.MaxSize > 0 {
		dist = min(dist, scaleRegion.MaxSize)
	}

	return dist
}

// regionChanged lays out the area before sending resize and change events.
func (area *Area) regionChanged(regionNode *rasm.Base) {
	region := rgnOf(regionNode)

	rasm.Relayout(area)
	rasm.Invalidate(area)

	size := region.SizeY
	if region.Alignment == RgnAlignLeft || region.Alignment == RgnAlignRight {
		size = region.SizeX
	}

	screen := area.screen() // first: a resize handler may close the area

	rasm.Emit(regionNode, rasm.EvResize, nil, float64(size), boolFloat(regionIsHidden(region)))

	if screen != nil {
		rasm.Emit(screen, rasm.EvChange, nil, 0, 0)
	}
}

func boolFloat(v bool) float64 {
	if v {
		return 1
	}

	return 0
}

func (area *Area) regionToggleHidden(regionNode *rasm.Base) {
	region := rgnOf(regionNode)

	region.Flag ^= RgnFlagHidden

	area.regionChanged(regionNode)
}

func (area *Area) regionFlip(regionNode *rasm.Base) {
	region := rgnOf(regionNode)
	switch region.Alignment {
	case RgnAlignTop:
		region.Alignment = RgnAlignBottom
	case RgnAlignBottom:
		region.Alignment = RgnAlignTop
	case RgnAlignLeft:
		region.Alignment = RgnAlignRight
	case RgnAlignRight:
		region.Alignment = RgnAlignLeft
	}

	area.regionChanged(regionNode)
}

func rgnOf(n *rasm.Base) *Region {
	if n == nil || n.Geom == nil {
		return nil
	}

	return n.Geom.Region
}

func regionActionEdge(region *Region, winrct *rasm.Rect, alignment int) {
	region.WinRct = *winrct

	switch alignment {
	case RgnAlignTop:
		region.WinRct.Ymin = region.WinRct.Ymax
	case RgnAlignBottom:
		region.WinRct.Ymax = region.WinRct.Ymin
	case RgnAlignRight:
		region.WinRct.Xmin = region.WinRct.Xmax
	case RgnAlignLeft:
		region.WinRct.Xmax = region.WinRct.Xmin
	default:
		region.WinRct.Xmax = region.WinRct.Xmin
	}

	region.WinRct.Sanitize()
}

func (screen *Screen) setAreaRect(area *Area, windowRect *rasm.Rect) {
	// Padding around each area, except at window edges.
	px := int(max(float32(uBorderWidth)*rasm.RendererOf(area).Scale(), rasm.RendererOf(area).Scale()))
	// Padding at window edges. Cannot be less than border width.
	pxEdge := int(min(rasm.RendererOf(area).Scale()*2, float32(uBorderWidth)*rasm.RendererOf(area).Scale()))

	area.totrct.Xmin = area.v1.x
	area.totrct.Xmax = area.v4.x
	area.totrct.Ymin = area.v1.y
	area.totrct.Ymax = area.v2.y

	if screen.state != ScreenFull && len(screen.Kids) > 1 && screen.state == ScreenNormal {
		area.padAreaRect(windowRect, px, pxEdge)
	} else if area.full != 0 { // the temporary screen of one area
		area.totrct = rasm.Rect{
			Xmin: windowRect.Xmin, Xmax: windowRect.Xmax - 1,
			Ymin: windowRect.Ymin, Ymax: windowRect.Ymax - 1,
		}
	}
}

func (area *Area) padAreaRect(windowRect *rasm.Rect, px, pxEdge int) {
	if area.totrct.Xmin > windowRect.Xmin {
		area.totrct.Xmin += px
	} else {
		area.totrct.Xmin += pxEdge
	}

	if area.totrct.Xmax < windowRect.Xmax-1 {
		area.totrct.Xmax -= px
	} else {
		area.totrct.Xmax -= pxEdge
	}

	if area.totrct.Ymin > windowRect.Ymin {
		area.totrct.Ymin += px
	} else {
		area.totrct.Ymin += pxEdge
	}

	if area.totrct.Ymax < windowRect.Ymax-1 {
		area.totrct.Ymax -= px
	} else {
		area.totrct.Ymax -= pxEdge
	}
}

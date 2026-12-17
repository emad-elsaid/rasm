// Areas: region layout, action zones, hiding and flipping regions.
// Faithful port of upstream kit/intern/screen/area.c (area.cc).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
)

// UI constants of the screen module (screen_intern.h / DNA_screen_types.h).
const (
	areaGrid        = 1
	areaMinX        = 29
	headerPaddingY  = 6
	headerYUnscaled = 20 + headerPaddingY
	uBorderWidth    = 2
)

// Screen-scoped metric constants, unscaled (screen_intern.h).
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

// Region types (eRegion_Type), in the order regions lay out.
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

// Region alignments (eRegion_Type's ARegion.alignment).
const (
	RgnAlignNone   = 0
	RgnAlignTop    = 1
	RgnAlignBottom = 2
	RgnAlignLeft   = 3
	RgnAlignRight  = 4
	RgnAlignFloat  = 7
)

// Region flags (RGN_FLAG_*).
const (
	RgnFlagHidden       = 1 << 0
	RgnFlagTooSmall     = 1 << 1
	RgnFlagNoUserResize = 1 << 4
	RgnFlagSizeClampX   = 1 << 5
	RgnFlagSizeClampY   = 1 << 6
)

// Region is BKRegion: the region state of an area's child node.
// Faithful port of the struct in screen/screen_intern.h.
type Region struct {
	Type             int // eRegionType
	Alignment        int
	Flag             int
	FlagFullscreen   int
	SizeX, SizeY     int // unscaled; 1 or less: the type's preferred size
	MaxSize          int // unscaled; 0: none
	Overlap          bool
	OverlapOff       bool // the "overlap" property turned it off
	Visible          bool
	WinRct           kit.Rect
	WinX, WinY       int
	OffsetX, OffsetY int    // floating regions: moved by the user
	Key              string // toggle hotkey ("n", "t", "ctrl+]"), "" none
}

// regionTypeDef is RegionTypeInfo: what each region type gives here.
type regionTypeDef struct {
	Name         string // the "region" property value
	Alignment    int    // default side
	AlignMask    int    // sides it may take (1 << RgnAlign*)
	PrefSizeX    int
	PrefSizeY    int
	Overlap      bool // ED_region_is_overlap (USER_REGION_OVERLAP on)
	CategoryTabs bool // BKE_regiontype_uses_category_tabs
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
			testDiff := kit.AbsInt(testSize - size)
			if testDiff < bestDiff {
				bestSize = testSize
				bestDiff = testDiff
			}
		}
	}

	return bestSize
}

func panelSnapSize(region *Region, size, axis int) int {
	// ED_region_generic_panel_region_snap_size: only the category tabs when narrow
	if axis == 0 && size < uiPanelCategoryMinSnap {
		return uiPanelCategoryMinWidth
	}

	return size
}

const (
	sidesTB = (1 << RgnAlignTop) | (1 << RgnAlignBottom)
	sidesLR = (1 << RgnAlignLeft) | (1 << RgnAlignRight)
)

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
	// asset::shelf::region_prefsizey: a row of previews and the shelf's padding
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
	return &gRegionTypes[kit.ClampI(typ, 0, RgnNum-1)]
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

// regionImplicitType is region_implicit_type: the region type a kit
// class has without saying.
func regionImplicitType(n *kit.Node) int {
	if kit.Is[*Areaheader](n) {
		return RgnHeader
	}
	if kit.Is[*Sidebar](n) {
		return RgnUI
	}

	return RgnWindow
}

func regionWanted(n *kit.Node) bool {
	if rgnOf(n) != nil {
		return rgnOf(n).Type != RgnWindow
	}

	return regionImplicitType(n) != RgnWindow
}

func regionEnsure(n *kit.Node) *Region {
	if rgnOf(n) == nil {
		r := &Region{Type: regionImplicitType(n)}
		r.Alignment = regionTypeInfo(r.Type).Alignment
		n.Rgn = r
	}

	return rgnOf(n)
}

// regionOf is region_of: nil when the node is not a region child of an area.
func regionOf(n *kit.Node) *Region {
	if n.Parent == nil || !kit.Is[*Area](n.Parent) {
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

func areaRegionFind(areaNode *kit.Node, typ int) *kit.Node {
	for _, c := range areaNode.Kids {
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

// areaSpace is area_space: the screen, or the lone area.
func areaSpace(areaNode *kit.Node) *kit.Node {
	if areaNode.Parent != nil && kit.Is[*Screen](areaNode.Parent) {
		return areaNode.Parent
	}

	return areaNode
}

func spaceFromWindow(space *kit.Node, wx, wy int) (x, y int) {
	return wx - space.X, space.H - 1 - (wy - space.Y)
}

// spaceToWindow is space_to_window: a y-up screen rect to a window rect.
func spaceToWindow(space *kit.Node, r *kit.Rect) kit.Rect {
	return kit.Rect{
		Xmin: space.X + r.Xmin,
		Ymin: space.Y + (space.H - 1 - r.Ymax),
		Xmax: space.X + r.Xmax + 1,
		Ymax: space.Y + (space.H - 1 - r.Ymin) + 1,
	}
}

func regionIsHidden(region *Region) bool {
	return region.Flag&RgnFlagHidden != 0
}

// rctConsumeX is rct_consume_x: a side region that was narrowed to fit
// takes its share of the remainder (one that overlaps floats over it).
func rctConsumeX(remainder *kit.Rect, region *Region, fromRight bool) {
	if region.Overlap {
		return
	}
	if fromRight {
		remainder.Xmax = region.WinRct.Xmin - 1
	} else {
		remainder.Xmin = region.WinRct.Xmax + 1
	}
}

// rctFits is rct_fits: dir is the direction to check, not the split edge.
func rctFits(rect *kit.Rect, dirAxis int, size int) int {
	if dirAxis == AxisH {
		return rect.SizeX() + 1 - size
	}

	return rect.SizeY() + 1 - size
}

// areaRegionsOrdered is area_regions_ordered: the area's regions in
// layout order (regionbase), the main region last.
func areaRegionsOrdered(areaNode *kit.Node, limit int) []*kit.Node {
	out := make([]*kit.Node, 0, limit)
	for typ := 0; typ < RgnNum && len(out) < limit; typ++ {
		for _, c := range areaNode.Kids {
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

// regionOverlapFix is region_overlap_fix: an overlapping region checks
// whether one was defined before it on the same place.
func regionOverlapFix(area *areaData, regions []*kit.Node, index int) {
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
			if region.WinRct.Xmax+ri.WinX > area.WinX-kit.RendererOf(area.node).Unit() {
				region.Flag |= RgnFlagTooSmall

				return
			}
			region.WinRct.Translate(ri.WinX, 0)
		case RgnAlignRight:
			if region.WinRct.Xmin-ri.WinX < kit.RendererOf(area.node).Unit() {
				region.Flag |= RgnFlagTooSmall

				return
			}
			region.WinRct.Translate(-ri.WinX, 0)
		}
	}

	checkOverlapAfterShift(regions, index, region, align)
}

func checkOverlapAfterShift(regions []*kit.Node, index int, region *Region, align int) {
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

func regionPreferredSize(rd *kit.Renderer, node *kit.Node, region *Region, info *regionTypeDef) (int, int) {
	alignment := region.Alignment
	naturalW, naturalH := 0, 0
	if alignment == RgnAlignFloat {
		naturalW, naturalH = kit.Natural(node, rd) // the HUD sizes itself to its panel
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

func regionFloatRect(rd *kit.Renderer, region *Region, overlapRemainder *kit.Rect, prefSizeX, prefSizeY int) {
	// Aligns to the lower left of the area (only the HUD floats).
	margin := *overlapRemainder
	margin.Resize(max(0, overlapRemainder.SizeX()-rd.Unit()/2),
		max(0, overlapRemainder.SizeY()-rd.Unit()/2))
	region.WinRct.Xmin = margin.Xmin + region.OffsetX
	region.WinRct.Ymin = margin.Ymin + region.OffsetY
	region.WinRct.Xmax = region.WinRct.Xmin + prefSizeX - 1
	region.WinRct.Ymax = region.WinRct.Ymin + prefSizeY - 1
	// BLI_rcti_isect zeroes the destination on a miss (aliased here)
	region.WinRct, _ = region.WinRct.Isect(margin)
	if region.WinRct.SizeX() != prefSizeX-1 {
		region.Flag |= RgnFlagSizeClampX
	}
	if region.WinRct.SizeY() != prefSizeY-1 {
		region.Flag |= RgnFlagSizeClampY
	}
	test := kit.Rect{
		Xmin: region.WinRct.Xmin, Xmax: region.WinRct.Xmin + rd.Unit(),
		Ymin: region.WinRct.Ymin, Ymax: region.WinRct.Ymin + rd.Unit(),
	}
	test, _ = test.Isect(margin) // zeroed on a miss, as the C
	if test.SizeX() < rd.Unit() || test.SizeY() < rd.Unit() {
		region.Flag |= RgnFlagTooSmall
	}
}

func regionVerticalRect(rd *kit.Renderer, region *Region, winrct *kit.Rect, prefSizeY int) {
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

func regionHorizontalRect(rd *kit.Renderer, region *Region, info *regionTypeDef, winrct *kit.Rect, prefSizeX int) {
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

func regionStoreSize(rd *kit.Renderer, region *Region, isHidden bool) {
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

// regionRectCalc is region_rect_recursive's body: one region's rect off
// the remainder; the main region takes what is left.
func regionRectCalc(rd *kit.Renderer, area *areaData, regions []*kit.Node, index int, remainder,
	overlapRemainder *kit.Rect,
) (kit.Rect, bool) {
	node := regions[index]
	region := regionOf(node)
	if region == nil {
		main := *remainder
		if rctFits(remainder, AxisV, 1) < 0 || rctFits(remainder, AxisH, 1) < 0 {
			main = kit.Rect{
				Xmin: remainder.Xmin, Xmax: remainder.Xmin,
				Ymin: remainder.Ymin, Ymax: remainder.Ymin,
			}
		}
		*remainder = kit.Rect{}

		return main, true
	}
	info := regionTypeInfo(region.Type)
	alignment := region.Alignment
	isHidden := regionIsHidden(region)

	region.Overlap = info.Overlap && !region.OverlapOff
	region.WinRct = kit.Rect{}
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
		regionOverlapFix(area, regions, index)
	}

	// Set WinRct for action-zones: an edge line where the region would be.
	if isHidden || region.Flag&RgnFlagTooSmall != 0 {
		regionActionEdge(region, winrct, alignment)
	}
	// After a non-overlapping region, the following overlapping regions
	// fit within the remaining space again.
	if !region.Overlap {
		*overlapRemainder = *remainder
	}
	region.Visible = region.Flag&(RgnFlagHidden|RgnFlagTooSmall) == 0

	return kit.Rect{}, false
}

// areaCalcTotrct is area_calc_totrct.
func areaCalcTotrct(screenNode *kit.Node, area *areaData, windowRect *kit.Rect) {
	if screenNode == nil { // a lone area: the whole node, no border
		area.totrct = kit.Rect{Xmin: 0, Xmax: area.node.W - 1, Ymin: 0, Ymax: area.node.H - 1}
	} else {
		areaScreenRect(screenNode, area, windowRect)
	}
	area.WinX = area.totrct.SizeX() + 1
	area.WinY = area.totrct.SizeY() + 1
}

func azoneAdd(area *areaData, typ int) *aZone {
	if len(area.azones) == areaMaxAZones {
		return nil
	}
	area.azones = append(area.azones, aZone{Type: typ})

	return &area.azones[len(area.azones)-1]
}

// areaAzoneInit is area_azone_init.
func areaAzoneInit(screenNode *kit.Node, area *areaData) {
	area.azones = area.azones[:0]
	if screenNode == nil || screenDataOf(screenNode).state != ScreenNormal ||
		screenDataOf(screenNode).resizeOnly {
		return
	}
	// A taller zone on the left side, the height of the header; the ones
	// on the right are shorter to not interfere with scroll bars.
	t := area.totrct
	px := int(kit.RendererOf(area.node).Px())
	hs := screenHeadersize(kit.RendererOf(area.node))
	spotLeft := uiHeaderOffset(kit.RendererOf(screenNode))
	spotRight := 8 * kit.RendererOf(area.node).Scale()
	spotH := 0.6 * float32(kit.RendererOf(area.node).Unit())
	coords := [4][4]float32{
		{float32(t.Xmin - px), float32(t.Ymin - px), float32(t.Xmin) + spotLeft, float32(t.Ymin + hs)},
		{float32(t.Xmax) - spotRight, float32(t.Ymin - px), float32(t.Xmax + px), float32(t.Ymin) + spotH},
		{float32(t.Xmin - px), float32(t.Ymax - hs), float32(t.Xmin) + spotLeft, float32(t.Ymax + px)},
		{float32(t.Xmax) - spotRight, float32(t.Ymax) - spotH, float32(t.Xmax + px), float32(t.Ymax + px)},
	}

	for i := range 4 {
		az := azoneAdd(area, azoneArea)
		if az != nil {
			az.Rect = kit.NewRct(int(coords[i][0]), int(coords[i][2]), int(coords[i][1]),
				int(coords[i][3]))
		}
	}
}

func fullscreenAzoneInit(area *areaData, region *Region) {
	az := azoneAdd(area, azoneFullscreen)
	if az == nil {
		return
	}
	fade := int(6.5 * float32(kit.RendererOf(area.node).Unit())) // AZONEFADEOUT
	az.Rect = kit.NewRct(region.WinRct.Xmax-fade, region.WinRct.Xmax,
		region.WinRct.Ymax-fade, region.WinRct.Ymax)
}

func regionAzoneEdge(area *areaData, az *aZone, region *Region) {
	// Narrow regions like headers need a smaller hit-space.
	isNarrow := regionIsHeaderAny(region.Type)
	padOut := int(3 * kit.RendererOf(area.node).Scale())
	if isNarrow {
		padOut = int(2 * kit.RendererOf(area.node).Scale())
	}
	padIn := int(4 * kit.RendererOf(area.node).Scale())
	if isNarrow {
		padIn = int(1 * kit.RendererOf(area.node).Scale())
	}
	w := &region.WinRct

	switch az.Edge {
	case aeTopToBottomRight:
		az.Rect = kit.NewRct(w.Xmin, w.Xmax, w.Ymax-padIn, w.Ymax+padOut)
	case aeBottomToTopLeft:
		az.Rect = kit.NewRct(w.Xmin, w.Xmax, w.Ymin-padIn, w.Ymin+padOut)
	case aeLeftToTopRight:
		az.Rect = kit.NewRct(w.Xmin-padOut, w.Xmin+padIn, w.Ymin, w.Ymax)
	case aeRightToTopLeft:
		az.Rect = kit.NewRct(w.Xmax-padIn, w.Xmax+padOut, w.Ymin, w.Ymax)
	}
}

// regionAzoneTabPlus is region_azone_tab_plus: a zero-sized region
// shown as an edge tab.
func regionAzoneTabPlus(area *areaData, az *aZone, region *Region) {
	edgeOffset := float32(1)
	tabSizeX := 1 * float32(kit.RendererOf(area.node).Unit())
	tabSizeY := 0.5 * float32(kit.RendererOf(area.node).Unit())
	w := &region.WinRct
	px := int(kit.RendererOf(area.node).Px())

	switch az.Edge {
	case aeTopToBottomRight:
		add := 0
		if w.Ymax == area.totrct.Ymin {
			add = 1
		}
		az.Rect = kit.NewRct(
			int(float32(w.Xmax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Xmax)-edgeOffset*tabSizeX),
			w.Ymax-px, int(float32(w.Ymax-add)+tabSizeY))
	case aeBottomToTopLeft:
		az.Rect = kit.NewRct(
			int(float32(w.Xmax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Xmax)-edgeOffset*tabSizeX),
			int(float32(w.Ymin)-tabSizeY), w.Ymin+px)
	case aeLeftToTopRight:
		az.Rect = kit.NewRct(int(float32(w.Xmin)-tabSizeY), w.Xmin+px,
			int(float32(w.Ymax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Ymax)-edgeOffset*tabSizeX))
	case aeRightToTopLeft:
		az.Rect = kit.NewRct(w.Xmax-px, int(float32(w.Xmax)+tabSizeY),
			int(float32(w.Ymax)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Ymax)-edgeOffset*tabSizeX))
	}
}

func regionAzoneEdgePoll(area *areaData, region *Region, isFullscreen bool) bool {
	if area.WinY < int(float32(screenHeadersize(kit.RendererOf(area.node)))*1.5) {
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

func regionAzonesAdd(screenNode *kit.Node, area *areaData, node *kit.Node, region *Region) {
	isFullscreen := screenNode != nil && screenDataOf(screenNode).state == ScreenFull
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
	if !regionAzoneEdgePoll(area, region, isFullscreen) {
		return
	}
	az := azoneAdd(area, azoneRegion)
	if az == nil {
		return
	}
	az.Region = node
	az.Edge = edge
	if region.Flag&(RgnFlagHidden|RgnFlagTooSmall) != 0 {
		regionAzoneTabPlus(area, az, region)
	} else {
		regionAzoneEdge(area, az, region)
	}
}

// areaActionzoneFindXY is area_actionzone_find_xy.
func areaActionzoneFindXY(area *areaData, x, y int) *aZone {
	for i := range area.azones {
		az := &area.azones[i]
		if az.Rect.IsectPt(x, y) {
			if az.Type == azoneFullscreen {
				// fullscreen_click_rcti_init: only the corner icon takes the click
				click := kit.NewRct(az.Rect.Xmax-kit.RendererOf(area.node).Unit(), az.Rect.Xmax,
					az.Rect.Ymax-kit.RendererOf(area.node).Unit(), az.Rect.Ymax)
				if !click.IsectPt(x, y) {
					continue
				}
			}

			return az
		}
	}

	return nil
}

// areaUpdateRegionSizes is area_update_region_sizes.
func areaUpdateRegionSizes(rd *kit.Renderer, areaNode *kit.Node, screenNode *kit.Node, windowRect *kit.Rect) {
	area := areaOf(areaNode)
	areaCalcTotrct(screenNode, area, windowRect)

	regions := areaRegionsOrdered(areaNode, RgnNum)
	rect := area.totrct
	overlapRect := rect

	main := rect
	for i := range regions {
		if r, ok := regionRectCalc(rd, area, regions, i, &rect, &overlapRect); ok {
			main = r
		}
	}
	areaAzoneInit(screenNode, area)

	// Place the nodes: regions at their rects (a hidden one has no size),
	// the main region in the rest; children that are neither are not shown.
	space := screenNode
	if space == nil {
		space = areaNode
	}

	for _, c := range areaNode.Kids {
		placed := slices.Contains(regions, c)
		region := regionOf(c)
		if !placed {
			kit.Arrange(c, areaNode.X, areaNode.Y, 0, 0, rd)
			continue
		}
		if region != nil {
			r := spaceToWindow(space, &region.WinRct)
			if region.Visible {
				kit.Arrange(c, r.Xmin, r.Ymin, r.W(), r.H(), rd)
			} else {
				kit.Arrange(c, r.Xmin, r.Ymin, 0, 0, rd)
			}
			regionAzonesAdd(screenNode, area, c, region)
		} else {
			r := spaceToWindow(space, &main)
			kit.Arrange(c, r.Xmin, r.Ymin, max(0, r.W()), max(0, r.H()), rd)
		}
	}
	if screenNode != nil && screenDataOf(screenNode).state == ScreenFull && len(regions) > 0 {
		// the exit icon in the main region's top-right corner
		corner := Region{WinRct: main}
		fullscreenAzoneInit(area, &corner)
	}
}

// areaMaxRegionsize is area_max_regionsize.
func areaMaxRegionsize(area *areaData, scaleNode *kit.Node, edge int) int {
	scaleRegion := rgnOf(scaleNode)
	dist := area.totrct.SizeY()
	if edge == aeRightToTopLeft || edge == aeLeftToTopRight {
		dist = area.totrct.SizeX()
	}
	// Subtract the width of regions on the opposite side.
	for _, c := range area.node.Kids {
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
	dist = int(float32(dist) / kit.RendererOf(area.node).Scale())
	if scaleRegion.MaxSize > 0 {
		dist = min(dist, scaleRegion.MaxSize)
	}

	return dist
}

// regionChanged is region_changed: a region was resized, hidden or
// flipped: relayout, BK_EV_RESIZE on it, BK_EV_CHANGE.
func regionChanged(areaNode *kit.Node, regionNode *kit.Node) {
	region := rgnOf(regionNode)
	kit.Relayout(areaNode)
	kit.Invalidate(areaNode)
	size := region.SizeY
	if region.Alignment == RgnAlignLeft || region.Alignment == RgnAlignRight {
		size = region.SizeX
	}
	screenNode := areaScreen(areaNode) // first: a resize handler may close the area
	kit.Emit(regionNode, kit.EvResize, nil, float64(size), boolFloat(regionIsHidden(region)))
	if screenNode != nil {
		kit.Emit(screenNode, kit.EvChange, nil, 0, 0)
	}
}

func boolFloat(v bool) float64 {
	if v {
		return 1
	}

	return 0
}

func regionToggleHidden(areaNode *kit.Node, regionNode *kit.Node) {
	region := rgnOf(regionNode)
	region.Flag ^= RgnFlagHidden
	regionChanged(areaNode, regionNode)
}

func regionFlip(areaNode *kit.Node, regionNode *kit.Node) {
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
	regionChanged(areaNode, regionNode)
}

func rgnOf(n *kit.Node) *Region {
	r, _ := n.Rgn.(*Region)

	return r
}

func regionActionEdge(region *Region, winrct *kit.Rect, alignment int) {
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

func areaScreenRect(screenNode *kit.Node, area *areaData, windowRect *kit.Rect) {
	screen := screenDataOf(screenNode)
	// Padding around each area, except at window edges.
	px := int(max(float32(uBorderWidth)*kit.RendererOf(area.node).Scale(), kit.RendererOf(area.node).Scale()))
	// Padding at window edges. Cannot be less than border width.
	pxEdge := int(min(kit.RendererOf(area.node).Scale()*2, float32(uBorderWidth)*kit.RendererOf(area.node).Scale()))
	area.totrct.Xmin = area.v1.x
	area.totrct.Xmax = area.v4.x
	area.totrct.Ymin = area.v1.y
	area.totrct.Ymax = area.v2.y
	if screen.state != ScreenFull && len(screenNode.Kids) > 1 && screen.state == ScreenNormal {
		padAreaRect(area, windowRect, px, pxEdge)
	} else if area.full != 0 { // the temporary screen of one area
		area.totrct = kit.Rect{
			Xmin: windowRect.Xmin, Xmax: windowRect.Xmax - 1,
			Ymin: windowRect.Ymin, Ymax: windowRect.Ymax - 1,
		}
	}
}

func padAreaRect(area *areaData, windowRect *kit.Rect, px, pxEdge int) {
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

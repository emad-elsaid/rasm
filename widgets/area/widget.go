// SPDX-License-Identifier: GPL-3.0-or-later

// Package area hosts an editor and its surrounding regions.
package area

import (
	"image"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
)

// ActionZone marks a draggable corner or a region control.
type ActionZone struct {
	Type   int
	Edge   int // region edge for resize zones
	Region *rasm.Base
	Rect   image.Rectangle
}

type regionMoveData struct {
	region      *rasm.Base
	edge        int
	origval     int
	maxSize     int
	origXY      [2]int
	active      bool
	hiddenStart bool // pressed on a hidden region: its saved size resets once a drag starts
}

// Region stores a child's layout and visibility. Content and Type identify its slot while attached.
type Region struct {
	Content   rasm.Widget
	Hotkey    string
	OnResize  func(size int, hidden bool) // An explicit rasm.Handlers.Resize on Content takes precedence.
	Type      int                         // RgnAuto infers the type from Content.
	Alignment int                         // Zero uses the type's default side.
	Size      int                         // Unscaled thickness; 1 or less uses the preferred size.
	MaxSize   int                         // Unscaled resize limit; zero means unlimited.
	Hidden    bool
	Fixed     bool
	NoOverlap bool

	hiddenBeforeFull bool
	Overlap          bool // Effective overlap at the last layout.
	Visible          bool
	child            *rasm.Base
	slot             int
	Flag             int
	WinRct           image.Rectangle
	WinX, WinY       int
	OffsetX, OffsetY int // floating regions: moved by the user
}

// RegionRecord holds saved state until the corresponding region exists.
type RegionRecord struct {
	Type   int
	Size   int
	Hidden int
	Side   string
}

// Area hosts one main view and auxiliary editor regions.
type Area struct {
	rasm.Base
	rasm.Container

	Body    rasm.Widget
	Header  []rasm.Widget
	Regions []*Region // Initial regions, consumed by Init.

	EditorName string

	Bounds image.Rectangle // Screen coordinates include the maximum edges.

	zones []ActionZone
	full  int

	rmd        regionMoveData
	menuRegion *rasm.Base

	pendingRegions []RegionRecord
	byChild        map[*rasm.Base]*Region
}

type host interface {
	rasm.Widget
	Transparent() bool
	ResizeOnly() bool
	ToggleArea(index, state int)
	AreaMenu(index int, items []rasm.MenuItem, touch bool) []rasm.MenuItem
}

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

// Screen display modes.
const (
	ScreenNormal    = 0
	ScreenMaximized = 1
	ScreenFull      = 2
)

// Action zone types.
const (
	ZoneCorner = 1 + iota
	azoneRegion
	azoneFullscreen
	azoneRegionQuad
)

// Region edges with action zones.
const (
	aeRightToTopLeft = iota
	aeLeftToTopRight
	aeTopToBottomRight
	aeBottomToTopLeft
)

// Region names identify the parts of an editor area.
const (
	RegionHeader  = "header"
	RegionToolbar = "toolbar"
	RegionSidebar = "sidebar"
	RegionFooter  = "footer"
	RegionWindow  = "window"
)

// Screen axes and unscaled editor dimensions.
const (
	AxisH          int = 'h'
	AxisV          int = 'v'
	GridSize           = 1
	MinWidth           = 29
	headerPaddingY     = 6
	HeaderHeight       = 20 + headerPaddingY
	BorderWidth        = 2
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
	RgnAuto = iota
	RgnHeader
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
	RgnFlagTooSmall   = 1 << 1
	RgnFlagSizeClampX = 1 << 5
	RgnFlagSizeClampY = 1 << 6
)

const (
	sidesTB = (1 << RgnAlignTop) | (1 << RgnAlignBottom)
	sidesLR = (1 << RgnAlignLeft) | (1 << RgnAlignRight)
)

// EditorRadius returns the scaled corner radius of an editor.
func EditorRadius(rd *rasm.Renderer) float32 {
	return 6 * rd.Scale()
}

// RegionSetName assigns a region type unless the area already has one of that type.
func RegionSetName(w rasm.Widget, v string) bool {
	n := rasm.BaseOf(w)
	typ := regionTypeFromName(v)

	if n == nil || typ < 0 {
		return false
	}

	area := rasm.As[*Area](n.ParentWidget())
	if area == nil {
		return false
	}

	if !area.canAssign(n, typ) {
		return false
	}

	n.Stale()

	r := regionEnsure(n)
	if r.Type != typ {
		r.Type = typ
		r.slot = typ
		r.Alignment = regionTypeInfo(typ).Alignment
	}

	regionPropsChanged(n)

	return true
}

// FloatRect includes the final pixel of each axis.
func FloatRect(src *image.Rectangle) rasm.Rect {
	return rasm.Rect{
		Xmin: float32(src.Min.X),
		Xmax: float32(src.Max.X) + 1,
		Ymin: float32(src.Min.Y),
		Ymax: float32(src.Max.Y) + 1,
	}
}

// RoundBox accepts nil for either the fill or the outline.
func RoundBox(rd *rasm.Renderer, space image.Rectangle, r *rasm.Rect, inner, outline *[4]float32,
	outlineWidth, rad float32, corners int,
) {
	w, h := r.W(), r.H()
	if w <= 0 || h <= 0 {
		return
	}

	wb := gpu.WidgetBase{}

	wb.Rect = [4]float32{wx(space, r.Xmin), wy(space, r.Ymax), w, h}
	wb.Rad = min(rad, 0.5*min(w, h))
	wb.Radi = max(0, wb.Rad-outlineWidth)
	wb.Corners = corners

	if inner != nil {
		wb.Inner1 = *inner
		wb.Inner2 = *inner
	}

	if outline != nil {
		wb.Outline = *outline
	}

	wb.Pixelsize = outlineWidth
	rd.R.WidgetBase(&wb)
}

// RegionName returns the node's region type, or an empty string for a non-region.
func RegionName(w rasm.Widget) string {
	n := rasm.BaseOf(w)
	if r := regionProps(n); r != nil {
		return regionTypeInfo(r.Type).Name
	}

	return ""
}

// RegionSetSide aligns a region to a side supported by its type.
func RegionSetSide(w rasm.Widget, side string) bool {
	n, r := regionForUpdate(w)
	alignment := sideFromName(side)

	if r == nil || alignment < 0 || regionTypeInfo(r.Type).AlignMask&(1<<alignment) == 0 {
		return false
	}

	r.Alignment = alignment

	regionPropsChanged(n)

	return true
}

// RegionSide returns the region's alignment name.
func RegionSide(w rasm.Widget) string {
	if r := regionProps(rasm.BaseOf(w)); r != nil {
		return sideName(r.Alignment)
	}

	return ""
}

// RegionSetHotkey binds a toggle shortcut or clears it with an empty string.
func RegionSetHotkey(w rasm.Widget, hotkey string) bool {
	n, r := regionForUpdate(w)
	if r == nil {
		return false
	}

	if !r.setHotkey(hotkey) {
		return false
	}

	regionPropsChanged(n)

	return true
}

// RegionHotkey returns the region's toggle shortcut.
func RegionHotkey(w rasm.Widget) string {
	if r := regionProps(rasm.BaseOf(w)); r != nil {
		return r.Hotkey
	}

	return ""
}

// RegionSetSize sets the region's thickness in pixels, respecting fixed heights.
func RegionSetSize(w rasm.Widget, px int) bool {
	n, r := regionForUpdate(w)
	if r == nil || !validSize(px) || r.Alignment == RgnAlignFloat {
		return false
	}

	if !regionTypeInfo(r.Type).FixedHeight {
		r.Size = px
	}

	regionPropsChanged(n)

	return true
}

// RegionSize returns the region's current thickness in pixels.
func RegionSize(w rasm.Widget) int {
	r := regionProps(rasm.BaseOf(w))
	if r == nil {
		return 0
	}

	return r.Size
}

// RegionSetMaxSize caps a region's size in pixels.
func RegionSetMaxSize(w rasm.Widget, px int) bool {
	n, r := regionForUpdate(w)
	if r == nil || !validSize(px) {
		return false
	}

	r.MaxSize = px

	regionPropsChanged(n)

	return true
}

// RegionMaxSize returns the region's resize limit in pixels.
func RegionMaxSize(w rasm.Widget) int {
	if r := regionProps(rasm.BaseOf(w)); r != nil {
		return r.MaxSize
	}

	return 0
}

// RegionSetHidden hides or shows a region.
func RegionSetHidden(w rasm.Widget, hidden bool) bool {
	n, r := regionForUpdate(w)
	if r == nil {
		return false
	}

	r.Hidden = hidden

	regionPropsChanged(n)

	return true
}

// RegionHidden reports whether a region is hidden.
func RegionHidden(w rasm.Widget) bool {
	r := regionProps(rasm.BaseOf(w))

	return r != nil && r.Hidden
}

// RegionSetOverlap enables overlap only for region types that support it.
func RegionSetOverlap(w rasm.Widget, on bool) bool {
	n, r := regionForUpdate(w)
	if r == nil || on && !regionTypeInfo(r.Type).Overlap {
		return false
	}

	r.NoOverlap = !on

	regionPropsChanged(n)

	return true
}

// RegionOverlap reports whether the region is configured to overlap the window.
func RegionOverlap(w rasm.Widget) bool {
	r := regionProps(rasm.BaseOf(w))

	return r != nil && regionTypeInfo(r.Type).Overlap && !r.NoOverlap
}

// RegionSetResizable allows or prevents user resizing.
func RegionSetResizable(w rasm.Widget, on bool) bool {
	n, r := regionForUpdate(w)
	if r == nil {
		return false
	}

	r.Fixed = !on

	regionPropsChanged(n)

	return true
}

// RegionResizable reports whether the user can resize the region.
func RegionResizable(w rasm.Widget) bool {
	r := regionProps(rasm.BaseOf(w))

	return r != nil && !r.Fixed
}

// RegionOf returns a snapshot of an auxiliary region, or nil for the main view or a detached node.
func RegionOf(n *rasm.Base) *Region {
	r := regionProps(n)
	if r == nil {
		return nil
	}

	snapshot := *r

	snapshot.child = nil
	snapshot.OnResize = nil

	return &snapshot
}

// FromWindow maps a pointer into bottom-up screen coordinates.
func FromWindow(space image.Rectangle, wx, wy int) (x, y int) {
	return wx - space.Min.X, space.Dy() - 1 - (wy - space.Min.Y)
}

// ToWindow converts a y-up screen rectangle to window coordinates.
func ToWindow(space image.Rectangle, r *image.Rectangle) image.Rectangle {
	return image.Rectangle{
		Min: image.Pt(space.Min.X+r.Min.X, space.Max.Y-1-r.Max.Y),
		Max: image.Pt(space.Min.X+r.Max.X+1, space.Max.Y-r.Min.Y),
	}
}

// HeaderSize returns the height of a header in whole pixels.
func HeaderSize(rd *rasm.Renderer) int {
	return scalar.IRound(headerHeight(rd))
}

// uiHeaderOffset reserves eight scaled pixels.
func uiHeaderOffset(rd *rasm.Renderer) float32 {
	return 8 * rd.Scale()
}

// Init binds the area at its final address.
func (area *Area) Init() {
	if area.Widget() != nil {
		return
	}

	rasm.InitBase(area, area.Component())

	if area.Header != nil {
		area.Add(rasm.Init(&areaheader.Areaheader{Content: area.Header}))

		area.Header = nil
	}

	if area.Body != nil {
		area.AddRegion(&Region{Content: area.Body, Type: RgnWindow})

		area.Body = nil
	}

	for _, r := range area.Regions {
		area.AddRegion(r)
	}

	area.Regions = nil
}

// Detached forgets region settings when a child leaves the editor.
func (area *Area) Detached(child *rasm.Base) {
	if area.rmd.region == child {
		area.rmd = regionMoveData{}
	}

	if area.menuRegion == child {
		area.menuRegion = nil
	}

	area.zones = slices.DeleteFunc(area.zones, func(zone ActionZone) bool { return zone.Region == child })
	if r := area.byChild[child]; r != nil {
		area.releaseRegion(r)
	}

	delete(area.byChild, child)
	area.Stale()
}

// MoveChildrenTo transfers editor contents and region settings together.
func (area *Area) MoveChildrenTo(dst *Area) {
	if dst == nil || area == dst {
		return
	}

	for _, child := range slices.Collect(area.Children()) {
		base := child.BaseWidget()
		dst.attach(base, rgnOf(base))
	}
}

// Destroy releases the editor's region settings.
func (area *Area) Destroy() {
	for _, r := range area.byChild {
		area.releaseRegion(r)
	}

	area.byChild = nil
	area.ClearPendingRegions()
}

// Layout combines the main view with visible nonoverlapping regions.
func (area *Area) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	var w, h, sideW, sideH float32

	for _, c := range area.ChildBases() {
		r := regionProps(c)
		if r == nil {
			continue
		}

		info := regionTypeInfo(r.Type)
		if r.Hidden || info.Overlap && !r.NoOverlap || r.Alignment == RgnAlignFloat {
			continue
		}

		switch {
		case r.Alignment == RgnAlignLeft || r.Alignment == RgnAlignRight:
			if r.Size > 1 {
				sideW += float32(r.Size) * rd.Scale()
			} else {
				sideW += float32(info.PrefSizeX) * rd.Scale()
			}
		case info.FixedHeight:
			sideH += headerHeight(rd)
		default:
			_, ch := rasm.Layout(c, rd, rasm.Loose(limits.MaxWidth)).Preferred()

			sideH += ch
		}
	}

	for _, c := range area.ChildBases() {
		if regionProps(c) == nil {
			cw, ch := rasm.Layout(c, rd, rasm.Loose(max(0, limits.MaxWidth-sideW))).Preferred()

			w = max(w, cw)
			h = max(h, ch)
		}
	}

	return max(w+sideW, 4*rd.LayoutUnit()), max(h+sideH, 2*headerHeight(rd))
}

// Placed restores pending regions and updates their rectangles and action zones.
func (area *Area) Placed(rd *rasm.Renderer) {
	if len(area.pendingRegions) > 0 {
		area.restoreRegions() // the host has had its chance to create them
	}

	screen := area.screen()

	if area.Box().W <= 0 || area.Box().H <= 0 {
		for _, c := range area.ChildBases() {
			rasm.Layout(c, rd, rasm.Tight(0, 0)).At(rd, area.Box().LayoutRect.Xmin, area.Box().LayoutRect.Ymin)
		}

		area.zones = area.zones[:0]

		return
	}

	area.updateRegionSizes(rd, screen)
}

// DrawTree paints the main view beneath auxiliary regions and any lifted panel.
func (area *Area) DrawTree(rd *rasm.Renderer) {
	if !area.Visible() || rd.Bounds.W <= 0 || rd.Bounds.H <= 0 {
		return
	}

	r := rasm.Pixels(rd.Bounds.X-3, rd.Bounds.Y-3, rd.Bounds.W+6, rd.Bounds.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	space := area.space().Add(rd.Offset())

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	area.drawRegionBackgrounds(rd)

	// the main region first, regions over it (overlapping ones float above)
	var lifted *rasm.Base

	if rd.Ctx != nil {
		lifted = rd.Ctx.Overlay().Node
	}

	var deferred *rasm.Base

	for pass := range 2 {
		for _, c := range area.ChildBases() {
			if (regionProps(c) != nil) == (pass == 1) {
				if lifted != nil && lifted.IsWithin(c) {
					deferred = c // a dragged panel goes above every region

					continue
				}

				rasm.DrawTree(c, rd)
			}
		}
	}

	if deferred != nil {
		rasm.DrawTree(deferred, rd)
	}

	area.drawActionZones(rd, space)

	if area.rmd.active {
		screenDrawRegionScaleHighlight(rd, space, rgnOf(area.rmd.region))
	}

	rd.ClipPop()
}

// Hit tests action zones and auxiliary regions before the main view.
func (area *Area) Hit(x, y int) *rasm.Base {
	sx, sy := FromWindow(area.space(), x, y)
	if area.ActionZoneAt(sx, sy) != nil {
		return &area.Base
	}

	// regions over the main region first
	for pass := 1; pass >= 0; pass-- {
		for i := area.ChildCount() - 1; i >= 0; i-- {
			c := area.ChildBase(i)
			if c.Parent() != &area.Base || (regionProps(c) != nil) != (pass == 1) {
				continue
			}

			if f := rasm.Hit(c, x, y); f != nil {
				return f
			}
		}
	}

	// Empty header space accepts right-clicks unless the host draws the region contents.
	screen := area.screen()
	if screen != nil && screen.Transparent() {
		return nil
	}

	for _, c := range area.ChildBases() {
		r := regionProps(c)
		if r != nil && r.Visible && c.Contains(x, y) &&
			regionHasMenu(r.Type) {
			return &area.Base
		}
	}

	return nil
}

// SetEditor names the editor displayed in the area.
func (area *Area) SetEditor(editor string) {
	if area == nil {
		return
	}

	area.Stale()

	area.EditorName = editor
}

// Editor returns the name of the displayed editor.
func (area *Area) Editor() string {
	if area == nil {
		return ""
	}

	return area.EditorName
}

// TextValue supplies the editor name to accessibility readers.
func (area *Area) TextValue() string {
	return area.Editor()
}

// SetFullMode switches an attached area to ScreenNormal, ScreenMaximized or ScreenFull.
func (area *Area) SetFullMode(state int) bool {
	area.Stale()

	screen := area.screen()
	if screen == nil || state < ScreenNormal || state > ScreenFull {
		return false
	}

	if area.full == state {
		return true
	}

	if area.full != ScreenNormal {
		screen.ToggleArea(area.index(), area.full)

		if area.screen() != screen {
			return false
		}
	}

	if state != ScreenNormal && area.full != state {
		screen.ToggleArea(area.index(), state)
	}

	return true
}

// FullMode returns ScreenNormal, ScreenMaximized or ScreenFull.
func (area *Area) FullMode() int {
	return area.full
}

// Accept permits auxiliary regions and at most one main view.
func (area *Area) Accept(child *rasm.Base) bool {
	return area.canAssign(child, area.regionType(child))
}

// Metadata exposes the area as an interactive pane.
func (*Area) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "area", A11yRole: a11y.RolePane, Flags: rasm.ClsInteractive}
}

// ForwardEvent returns the enclosing screen or nil for a standalone area.
func (area *Area) ForwardEvent(kind rasm.EventKind) *rasm.Base {
	if kind != rasm.BuiltinKind(rasm.EvArea) {
		return nil
	}

	return rasm.BaseOf(area.screen())
}

// -- region properties -------------------------------------------------

// regionProps returns the node's region state if present.
func regionProps(n *rasm.Base) *Region {
	if n == nil {
		return nil
	}

	if r := rgnOf(n); r != nil {
		if r.Type == RgnWindow {
			return nil
		}

		return r
	}

	if regionImplicitType(n) != RgnWindow {
		return regionEnsure(n)
	}

	return nil
}

func regionPropsChanged(n *rasm.Base) {
	if n.Parent() != nil && rasm.As[*Area](n.ParentWidget()) != nil {
		n.Parent().Relayout()
		n.Parent().Invalidate()
	}
}

func (r *Region) thickness() int {
	if r.Alignment == RgnAlignTop || r.Alignment == RgnAlignBottom {
		return r.WinY
	}

	return r.WinX
}

func sideFromName(v string) int {
	switch v {
	case "top":
		return RgnAlignTop
	case "bottom":
		return RgnAlignBottom
	case "left":
		return RgnAlignLeft
	case "right":
		return RgnAlignRight
	case "float":
		return RgnAlignFloat
	}

	return -1
}

func sideName(alignment int) string {
	switch alignment {
	case RgnAlignTop:
		return "top"
	case RgnAlignBottom:
		return "bottom"
	case RgnAlignLeft:
		return "left"
	case RgnAlignRight:
		return "right"
	}

	return "float"
}

// RegionOverlaps reports whether a child floats over the main region.
func (*Area) RegionOverlaps(n *rasm.Base) bool {
	r := regionProps(n)

	return r != nil && r.Overlap
}

// ApplyMode updates the mode during screen layout changes.
func (area *Area) ApplyMode(mode int) {
	if mode == area.full || mode < ScreenNormal || mode > ScreenFull {
		return
	}

	if mode == ScreenFull || area.full == ScreenFull {
		for _, c := range area.ChildBases() {
			r := regionProps(c)
			if r == nil {
				continue
			}

			if mode != ScreenFull {
				r.Hidden = r.hiddenBeforeFull

				continue
			}

			r.enterFullscreen()
		}
	}

	area.full = mode
}

// RegionByName is the area's child of a region type ("window" for main).
func (area *Area) RegionByName(region string) rasm.Widget {
	typ := regionTypeFromName(region)
	if area == nil || typ < 0 {
		return nil
	}

	if child := area.Region(typ); child != nil {
		return child.Widget()
	}

	return nil
}

// HeaderCorner identifies the left header corner that opens the area menu.
func (area *Area) HeaderCorner(x, y int) bool {
	if float32(x) > float32(area.Bounds.Min.X)+uiHeaderOffset(rasm.RendererOf(area)) {
		return false
	}

	header := area.Region(RgnHeader)
	if header == nil || rgnOf(header).Hidden {
		return false
	}

	height := HeaderSize(rasm.RendererOf(area))

	return (rgnOf(header).Alignment == RgnAlignTop && y > area.Bounds.Max.Y-height) ||
		(rgnOf(header).Alignment == RgnAlignBottom && y < area.Bounds.Min.Y+height)
}

// ContextItems returns the header or navigation menu for the targeted region.
func (area *Area) ContextItems() []rasm.MenuItem {
	ctx := area.Ctx()
	if ctx == nil {
		return nil
	}

	area.menuRegion = nil

	for _, c := range area.ChildBases() {
		if r := regionProps(c); r != nil && r.Visible && c.Contains(ctx.PointerX, ctx.PointerY) {
			area.menuRegion = c
		}
	}

	var region *Region

	if area.menuRegion != nil {
		region = rgnOf(area.menuRegion)
	}

	if region == nil || !regionHasMenu(region.Type) {
		return nil
	}

	label := regionHideLabel(region.Type)

	var items []rasm.MenuItem

	items = append(items, menuItem(label, icons.Icon{}, func() {
		if area.menuRegion != nil {
			area.regionToggleHidden(area.menuRegion)
		}
	}))

	var flip string

	switch region.Alignment {
	case RgnAlignLeft:
		flip = "Flip to Right"
	case RgnAlignRight:
		flip = "Flip to Left"
	case RgnAlignBottom:
		flip = "Flip to Top"
	default:
		flip = "Flip to Bottom"
	}

	items = append(items, menuItem(flip, icons.Icon{}, func() {
		if area.menuRegion != nil {
			area.regionFlip(area.menuRegion)
		}
	}))
	if region.Type != RgnNavBar && area.screen() != nil {
		items = append(items, rasm.MenuItem{Text: "-"})
		items = area.screen().AreaMenu(area.index(), items, false)
	}

	return items
}

// Press handles area action zones and starts region resizing.
func (area *Area) Press(e *input.Event) int {
	space := area.space()
	x, y := eventSpace(space, e)
	az := area.ActionZoneAt(x, y)

	area.rmd.active = false

	if az == nil {
		return 0
	}

	if az.Type == azoneFullscreen {
		area.screen().ToggleArea(area.index(), ScreenFull)

		return 1
	}

	if az.Type != azoneRegion {
		return 0
	}

	region := rgnOf(az.Region)

	area.rmd.region = az.Region
	area.rmd.edge = az.Edge
	area.rmd.origXY[0] = x
	area.rmd.origXY[1] = y
	area.rmd.maxSize = area.maxRegionSize(az.Region, area.rmd.edge)

	if region.Size == 0 {
		region.Size = int(float32(region.thickness()) / rasm.RendererOf(area).Scale())
	}

	area.rmd.hiddenStart = region.Hidden
	area.rmd.origval = region.Size
	area.rmd.maxSize = scalar.Clamp(area.rmd.maxSize, 0, 1000)
	area.rmd.active = true
	area.Invalidate()

	return 1
}

// Drag adjusts the active region's size.
func (area *Area) Drag(e *input.Event) int {
	if !area.rmd.active {
		return 0
	}

	region := rgnOf(area.rmd.region)
	info := regionTypeInfo(region.Type)
	delta, xAxis := area.regionDragDelta(e)

	if area.rmd.hiddenStart {
		area.resetHiddenRegion(region, xAxis)
	}

	sizeNoSnap := area.rmd.origval + delta
	// Clamp before snapping, so the snapping doesn't use an invalid size.
	region.Size = scalar.Clamp(sizeNoSnap, 0, area.rmd.maxSize)

	snapSizeThreshold := rasm.RendererOf(area).Unit() * 2

	if info.SnapSize != nil {
		axis := 1
		if xAxis {
			axis = 0
		}

		test := info.SnapSize(region, region.Size, axis)
		if scalar.AbsInt(region.Size-test) < snapSizeThreshold && test <= area.rmd.maxSize {
			region.Size = test
		}
	}

	// Footers and execution controls hide only when dragged below a quarter unit.
	hideBelow := rasm.RendererOf(area).Unit() / 4
	if xAxis {
		hideBelow = rasm.RendererOf(area).Unit()
	}

	if sizeNoSnap < hideBelow {
		region.Size = area.rmd.origval
		if !region.Hidden {
			area.regionScaleToggleHidden()
		}
	} else if region.Hidden {
		area.regionScaleToggleHidden()
	}

	// Hiding/unhiding is handled above, but still fix the size as requested.
	if region.Fixed || info.FixedHeight {
		region.Size = area.rmd.origval
	}

	area.Relayout()
	area.Invalidate()

	return 1
}

// Release ends the region resize gesture.
func (area *Area) Release(e *input.Event) int {
	if !area.rmd.active {
		return 0
	}

	area.rmd.active = false

	region := rgnOf(area.rmd.region)

	if !e.Dragged {
		if region.Hidden {
			area.regionScaleToggleHidden() // a click on the tab shows it
		} else if region.Flag&RgnFlagTooSmall != 0 {
			area.regionScaleValidateSize()
		}
	}

	area.regionChanged(area.rmd.region)

	return 1
}

// Cancel stops resizing without restoring the previous region size.
func (area *Area) Cancel() {
	if area.rmd.active {
		// Escape keeps the current region size.
		area.rmd.active = false
		area.Invalidate()
	}
}

// CursorAt chooses a cursor for the action zone at the given window position.
func (area *Area) CursorAt(wxp, wyp int) int {
	if area.rmd.active {
		if edgeIsX(area.rmd.edge) {
			return input.CursorEW
		}

		return input.CursorNS
	}

	x, y := FromWindow(area.space(), wxp, wyp)
	az := area.ActionZoneAt(x, y)

	if az != nil && az.Type == azoneRegion {
		if r := rgnOf(az.Region); r.Hidden || r.Flag&RgnFlagTooSmall != 0 {
			return input.CursorDefault // a tab: click to show
		}

		if edgeIsX(az.Edge) {
			return input.CursorEW
		}

		return input.CursorNS
	}

	return input.CursorDefault
}

// Key dispatches area and region shortcuts.
func (area *Area) Key(e *input.Event) int {
	screen := area.screen()
	maximize := input.KeysymIs(e.Keysym, "space") && e.Ctrl() && !e.Shift()

	if screen != nil && !screen.ResizeOnly() && maximize {
		// Ctrl+Space maximizes; Ctrl+Alt+Space focuses.
		state := ScreenMaximized
		if e.Alt() {
			state = ScreenFull
		}

		if area.full != 0 {
			state = area.full
		}

		screen.ToggleArea(area.index(), state)

		return 1
	}

	for _, c := range area.ChildBases() {
		r := regionProps(c)
		if r != nil && r.Hotkey != "" && input.Matches(r.Hotkey, e.Mods, e.Keysym) {
			area.regionToggleHidden(c)

			return 1
		}
	}

	return 0
}

// ClearPendingRegions discards settings from a previous layout.
func (area *Area) ClearPendingRegions() {
	area.pendingRegions = nil
}

// RestoreRegion applies a saved region or keeps it until the child is attached.
func (area *Area) RestoreRegion(name, side string, size, hidden int) {
	t := regionTypeFromName(name)
	if t < 0 {
		return
	}

	rec := RegionRecord{Type: t, Side: side, Size: size, Hidden: hidden}
	node := area.Region(t)

	if node != nil && rgnOf(node) != nil {
		area.regionRecordApplyIn(node, &rec)

		return
	}

	// The host hasn't given this area that region yet: keep the record.
	if existing := area.regionRecordFind(t); existing != nil {
		*existing = rec

		return
	}

	area.pendingRegions = append(area.pendingRegions, rec)
}

// SavedRegions yields live and pending region settings in layout order.
func (area *Area) SavedRegions(yield func(RegionRecord) bool) {
	for _, c := range area.ChildBases() {
		r := regionProps(c)
		if r == nil {
			continue
		}

		if rec := area.regionRecordFind(r.Type); rec != nil {
			// restored but not applied yet: the record is its state
			if !yield(*rec) {
				return
			}

			continue
		}

		// Focus mode hides panels temporarily: save the state to come back to.
		hidden := r.Hidden
		if area.full == ScreenFull {
			hidden = r.hiddenBeforeFull
		}

		cur := RegionRecord{Type: r.Type, Size: r.Size, Hidden: scalar.Btoi(hidden), Side: sideName(r.Alignment)}
		if !yield(cur) {
			return
		}
	}

	// Records for regions the host hasn't made yet.
	for i := range area.pendingRegions {
		rec := &area.pendingRegions[i]
		if area.Region(rec.Type) == nil {
			if !yield(*rec) {
				return
			}
		}
	}
}

// Region finds the child occupying a region by type.
func (area *Area) Region(typ int) *rasm.Base {
	for _, c := range area.ChildBases() {
		r := regionProps(c)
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

// ActionZoneAt finds the control under a screen-space point.
func (area *Area) ActionZoneAt(x, y int) *ActionZone {
	for i := range area.zones {
		az := &area.zones[i]
		if regionContains(az.Rect, x, y) {
			if az.Type == azoneFullscreen {
				// Only the corner icon accepts clicks.
				click := image.Rect(
					az.Rect.Max.X-rasm.RendererOf(area).Unit(),
					az.Rect.Max.Y-rasm.RendererOf(area).Unit(),
					az.Rect.Max.X,
					az.Rect.Max.Y,
				)
				if !regionContains(click, x, y) {
					continue
				}
			}

			return az
		}
	}

	return nil
}

// AddRegion attaches r.Content and keeps r at its supplied address.
func (area *Area) AddRegion(r *Region) bool {
	if r == nil || !r.validIdentity() || r.Type < RgnAuto || r.Type >= RgnNum {
		return false
	}

	content, typ, child := r.Content, r.Type, r.child
	node := rasm.InitWidget(content)

	if node == nil || r.child != child || r.Content != content || r.Type != typ {
		return false
	}

	if node.Parent() == &area.Base && area.byChild[node] == r {
		return true
	}

	if typ == RgnAuto {
		typ = regionImplicitType(node)
	}

	if !area.canAssign(node, typ) {
		return false
	}

	info := regionTypeInfo(typ)
	if r.Alignment < 0 || info.AlignMask&(1<<r.Alignment) == 0 {
		r.Alignment = info.Alignment
	}

	r.Type = typ
	if !validSize(r.Size) || info.FixedHeight || r.Alignment == RgnAlignFloat {
		r.Size = 0
	}

	if !validSize(r.MaxSize) {
		r.MaxSize = 0
	}

	if !r.setHotkey(r.Hotkey) {
		r.Hotkey = ""
	}

	if !area.attach(node, r) {
		return false
	}

	if node.On == nil {
		node.On = regionEvent
	} else if rasm.Callbacks(node).Resize == nil {
		rasm.On(node, rasm.Handlers{Resize: resizeRegion})
	}

	area.Relayout()

	return true
}

func (r *Region) validIdentity() bool {
	if r.child == nil || r.Type == r.slot && (r.Content == r.child || r.Content == r.child.Widget()) {
		return true
	}

	r.Content = r.child.Widget()
	r.Type = r.slot

	return false
}

func (area *Area) regionType(child *rasm.Base) int {
	if r := area.byChild[child]; r != nil {
		return r.slot
	}

	return regionImplicitType(child)
}

func (area *Area) canAssign(child *rasm.Base, typ int) bool {
	// Include reservations made before the previous parent runs detach callbacks.
	for c, r := range area.byChild {
		if c != child && r.slot == typ {
			return false
		}
	}

	for i := range area.ChildCount() {
		c := area.ChildBase(i)
		if c != child && area.byChild[c] == nil && regionImplicitType(c) == typ {
			return false
		}
	}

	return true
}

// Register before Add so Accept can distinguish a named region from the main view.
func (area *Area) attach(child *rasm.Base, r *Region) bool {
	previous := area.byChild[child]
	if r != nil {
		area.storeRegion(child, r)
	}

	if child.Parent() != &area.Base && !area.Add(child) {
		if child.Parent() != &area.Base && area.byChild[child] == r {
			delete(area.byChild, child)

			if r != nil && rgnOf(child) != r {
				r.child = nil
			}
		}

		return false
	}

	if area.byChild[child] != r || child.Parent() != &area.Base {
		return false
	}

	if previous != nil && previous != r {
		area.releaseRegion(previous)
	}

	if r != nil {
		r.child = child
		if area.full == ScreenFull && r.Type != RgnWindow {
			r.enterFullscreen()
		}
	}

	return true
}

func (area *Area) releaseRegion(r *Region) {
	if area.full == ScreenFull && r.slot != RgnWindow {
		r.Hidden = r.hiddenBeforeFull
	}

	r.child = nil
}

// A later typed resize binding takes precedence over this allocation-free default.
func regionEvent(e rasm.Event) {
	if ev, ok := e.(rasm.ResizeEvent); ok && rasm.Callbacks(ev.N).Resize == nil {
		resizeRegion(ev.N, ev.Side, ev.Active)
	}
}

func resizeRegion(w rasm.Widget, size int, hidden bool) {
	if r := rgnOf(rasm.BaseOf(w)); r != nil && r.OnResize != nil {
		r.OnResize(size, hidden)
	}
}

func wx(space image.Rectangle, x float32) float32 {
	return float32(space.Min.X) + x
}

func wy(space image.Rectangle, y float32) float32 {
	return float32(space.Max.Y) - y
}

func screenDrawRegionScaleHighlight(rd *rasm.Renderer, space image.Rectangle, region *Region) {
	rect := FloatRect(&region.WinRct)
	px := float32(rd.Px())

	switch region.Alignment {
	case RgnAlignRight:
		rect.Xmax = rect.Xmin - px
		rect.Xmin = rect.Xmax - 4*px

		rect.Ymax -= EditorRadius(rd)

		rect.Ymin += EditorRadius(rd)
	case RgnAlignLeft:
		rect.Xmin = rect.Xmax + px
		rect.Xmax = rect.Xmin + 4*px

		rect.Ymax -= EditorRadius(rd)

		rect.Ymin += EditorRadius(rd)
	case RgnAlignTop:
		rect.Ymax = rect.Ymin - px
		rect.Ymin = rect.Ymax - 4*px

		rect.Xmax -= EditorRadius(rd)

		rect.Xmin += EditorRadius(rd)
	case RgnAlignBottom:
		rect.Ymin = rect.Ymax + px
		rect.Ymax = rect.Ymin + 4*px

		rect.Xmax -= EditorRadius(rd)

		rect.Xmin += EditorRadius(rd)
	default:
		return
	}

	inner := [4]float32{1, 1, 1, 0.4}
	outline := [4]float32{0, 0, 0, 0.3}
	RoundBox(rd, space, &rect, &inner, &outline, 1*px, 2.5*rd.Scale(), rasm.CnrAll)
}

func drawAzoneArrow(rd *rasm.Renderer, space image.Rectangle, r *image.Rectangle, edge int) {
	size := 0.2 * float32(rd.Unit())
	l, s := float32(1), float32(0.25)
	hl := l / 2
	points := [6][2]float32{
		{0, -hl},
		{l, hl},
		{l - s, hl + s},
		{0, s + s - hl},
		{s - l, hl + s},
		{-l, hl},
	}
	center := [2]float32{float32(r.Min.X+r.Max.X) / 2, float32(r.Min.Y+r.Max.Y) / 2}

	var axis, sign int

	switch edge {
	case aeBottomToTopLeft:
		axis, sign = 0, 1
	case aeTopToBottomRight:
		axis, sign = 0, -1
	case aeLeftToTopRight:
		axis, sign = 1, 1
	default:
		axis, sign = 1, -1
	}

	var pts [6][2]float32

	for i := range 6 {
		var px, py float32

		if axis == 0 {
			px = center[0] + points[i][0]*size
			py = center[1] + points[i][1]*float32(sign)*size
		} else {
			px = center[0] + points[i][1]*float32(sign)*size
			py = center[1] + points[i][0]*size
		}

		pts[i][0] = wx(space, px)
		pts[i][1] = wy(space, py)
	}

	color := [4]float32{0.8, 0.8, 0.8, 0.4}
	out := make([][2]float32, 6)
	copy(out, pts[:])
	rd.R.Polygon(out, color)
}

func (area *Area) drawActionZones(rd *rasm.Renderer, space image.Rectangle) {
	for i := range area.zones {
		az := &area.zones[i]
		if az.Type == azoneRegion {
			region := rgnOf(az.Region)
			// only display tab or icons when the region is hidden
			if !region.Hidden && region.Flag&RgnFlagTooSmall == 0 {
				continue
			}

			corners := rasm.CnrTR | rasm.CnrBR

			switch az.Edge {
			case aeTopToBottomRight:
				corners = rasm.CnrTL | rasm.CnrTR
			case aeBottomToTopLeft:
				corners = rasm.CnrBR | rasm.CnrBL
			case aeLeftToTopRight:
				corners = rasm.CnrTL | rasm.CnrBL
			}

			color := [4]float32{0.05, 0.05, 0.05, 0.4}
			// Hit size is a bit larger than visible background.
			px := rd.Px()
			rect := rasm.Rect{
				Xmin: float32(az.Rect.Min.X) + px,
				Xmax: float32(az.Rect.Max.X) - px + 1,
				Ymin: float32(az.Rect.Min.Y) + px, Ymax: float32(az.Rect.Max.Y) - px + 1,
			}
			RoundBox(rd, space, &rect, &color, nil, 0, 4, corners)
			drawAzoneArrow(rd, space, &az.Rect, az.Edge)
		} else if az.Type == azoneFullscreen {
			// the corner icon that leaves focus mode
			u := float32(rd.Unit())
			rd.Icon(icons.FullscreenExit(),
				wx(space, float32(az.Rect.Max.X)-u*0.5),
				wy(space, float32(az.Rect.Max.Y)-u*0.5), nil, 0.75, 0)
		}
	}
}

func (area *Area) drawRegionBackgrounds(rd *rasm.Renderer) {
	screen := area.screen()
	if screen != nil && screen.Transparent() {
		return
	}

	for _, c := range area.ChildBases() {
		region := regionProps(c)
		if c.Box().W <= 0 || c.Box().H <= 0 || rasm.Is[*areaheader.Areaheader](c) || rasm.Is[*sidebar.Sidebar](c) {
			continue // hidden, or a region class that draws its own background
		}

		if region != nil && region.Overlap {
			continue // drawn over the main region, without a background
		}

		header := region != nil && (region.Type == RgnHeader ||
			region.Type == RgnToolHeader || region.Type == RgnFooter)
		col := rd.Theme.RegionBg

		if header {
			col = rd.Theme.AreaHeader
		}

		r := c.Box().Pixels().Add(rd.Offset())
		rd.Fill(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), col)
	}
}

func eventSpace(space image.Rectangle, e *input.Event) (x, y int) {
	return FromWindow(space, e.X, e.Y)
}

func menuItem(label string, icon icons.Icon, fn func()) rasm.MenuItem {
	return rasm.MenuItem{Text: label, Icon: icon, Checked: -1, Enabled: 1, Fn: func(any) { fn() }}
}

func regionHasMenu(typ int) bool {
	return regionIsHeaderAny(typ) || typ == RgnNavBar
}

func edgeIsX(edge int) bool {
	return edge == aeLeftToTopRight || edge == aeRightToTopLeft
}

func (area *Area) regionScaleValidateSize() {
	region := rgnOf(area.rmd.region)
	if !region.Hidden {
		maxsize := area.rmd.maxSize - int(float32(rasm.RendererOf(area).Unit())/rasm.RendererOf(area).Scale())
		if region.Size > maxsize && maxsize > 0 {
			region.Size = maxsize
		}
	}
}

func (area *Area) regionScaleToggleHidden() {
	r := rgnOf(area.rmd.region)

	r.Hidden = !r.Hidden

	area.regionScaleValidateSize()
}

// -- keys: maximize, focus, region toggles -----------------------------

func regionHideLabel(typ int) string {
	switch typ {
	case RgnFooter:
		return "Hide Footer"
	case RgnNavBar:
		return "Hide"
	case RgnHeader:
		return "Hide Header"
	default:
		return "Hide Tool Settings"
	}
}

func (area *Area) resetHiddenRegion(region *Region, xAxis bool) {
	area.rmd.hiddenStart = false

	if xAxis {
		region.WinX = 0
	} else {
		region.WinY = 0
	}

	region.Size = 0
	area.rmd.origval = 0
}

func (area *Area) regionDragDelta(e *input.Event) (int, bool) {
	x, y := eventSpace(area.space(), e)

	xAxis := edgeIsX(area.rmd.edge)
	delta := y - area.rmd.origXY[1]

	if xAxis {
		delta = x - area.rmd.origXY[0]
	}

	if area.rmd.edge == aeLeftToTopRight || area.rmd.edge == aeBottomToTopLeft {
		delta = -delta
	}

	delta = int(float32(delta) / rasm.RendererOf(area).Scale()) // region sizes now get multiplied

	return delta, xAxis
}

func regionRecordApply(node *rasm.Base, rec *RegionRecord) {
	if rec.Side != "" {
		RegionSetSide(node, rec.Side)
	}

	RegionSetSize(node, rec.Size)
	RegionSetHidden(node, rec.Hidden != 0)
}

// Name returns the region key used in screen layouts.
func (rec RegionRecord) Name() string {
	return regionTypeInfo(rec.Type).Name
}

func (area *Area) regionRecordFind(typ int) *RegionRecord {
	for i := range area.pendingRegions {
		if area.pendingRegions[i].Type == typ {
			return &area.pendingRegions[i]
		}
	}

	return nil
}

// regionRecordApplyIn also applies the saved visibility to fullscreen state in focus mode.
func (area *Area) regionRecordApplyIn(node *rasm.Base, rec *RegionRecord) {
	regionRecordApply(node, rec)

	if area.full == ScreenFull {
		rgnOf(node).enterFullscreen()
	}
}

func (r *Region) enterFullscreen() {
	r.hiddenBeforeFull = r.Hidden
	r.Hidden = r.Hidden || hiddenInFocus(r.Type)
}

// restoreRegions applies and discards saved records for regions that now exist.
func (area *Area) restoreRegions() {
	kept := area.pendingRegions[:0]
	for i := range area.pendingRegions {
		rec := &area.pendingRegions[i]
		node := area.Region(rec.Type)

		if node != nil && rgnOf(node) != nil {
			area.regionRecordApplyIn(node, rec)
		} else {
			kept = append(kept, *rec)
		}
	}

	area.pendingRegions = kept
}

func regionForUpdate(w rasm.Widget) (*rasm.Base, *Region) {
	n := rasm.BaseOf(w)
	n.Stale()

	return n, regionProps(n)
}

func (r *Region) setHotkey(hotkey string) bool {
	if _, keysym := input.ParseCombo(hotkey); hotkey != "" && keysym == "" {
		return false
	}

	r.Hotkey = hotkey[:min(len(hotkey), 23)]

	return true
}

func validSize(px int) bool {
	return px >= 0 && px <= 10000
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
			testDiff := scalar.AbsInt(testSize - size)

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

func regionTypeInfo(typ int) regionTypeDef {
	switch typ {
	case RgnHeader:
		return regionTypeDef{
			Name: "header", Alignment: RgnAlignTop, AlignMask: sidesTB, PrefSizeY: HeaderHeight,
			FixedHeight: true,
		}
	case RgnToolHeader:
		return regionTypeDef{
			Name: "tool_header", Alignment: RgnAlignTop, AlignMask: sidesTB, PrefSizeY: HeaderHeight,
			Overlap: true, FixedHeight: true,
		}
	case RgnFooter:
		return regionTypeDef{
			Name: "footer", Alignment: RgnAlignBottom, AlignMask: sidesTB, PrefSizeY: HeaderHeight,
			Overlap: true, FixedHeight: true,
		}
	case RgnAssetShelf:
		return regionTypeDef{
			Name: "asset_shelf", Alignment: RgnAlignBottom, AlignMask: sidesTB, PrefSizeY: 120,
			Overlap: true,
		}
	case RgnChannels:
		return regionTypeDef{Name: "channels", Alignment: RgnAlignLeft, AlignMask: sidesLR, PrefSizeX: 200}
	case RgnNavBar:
		return regionTypeDef{
			Name: "nav_bar", Alignment: RgnAlignLeft, AlignMask: sidesLR,
			PrefSizeX: uiNavigationRegionWidth,
		}
	case RgnTools:
		return regionTypeDef{
			Name: "toolbar", Alignment: RgnAlignLeft, AlignMask: sidesLR, PrefSizeX: uiToolbarWidth,
			Overlap: true, SnapSize: toolsSnapSize,
		}
	case RgnUI:
		return regionTypeDef{
			Name: "sidebar", Alignment: RgnAlignRight, AlignMask: sidesLR, PrefSizeX: uiSidebarPanelWidth,
			Overlap: true, CategoryTabs: true, SnapSize: panelSnapSize,
		}
	case RgnExecute:
		return regionTypeDef{
			Name: "execute", Alignment: RgnAlignBottom, AlignMask: sidesTB, PrefSizeY: HeaderHeight,
			FixedHeight: true,
		}
	case RgnHUD:
		return regionTypeDef{
			Name: "hud", Alignment: RgnAlignFloat, AlignMask: 1 << RgnAlignFloat,
			Overlap: true,
		}
	case RgnWindow:
		return regionTypeDef{Name: "window", Alignment: RgnAlignNone, AlignMask: 1 << RgnAlignNone}
	}

	return regionTypeDef{}
}

func regionTypeFromName(name string) int {
	for i := RgnHeader; i < RgnNum; i++ {
		if regionTypeInfo(i).Name == name {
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

func regionEnsure(n *rasm.Base) *Region {
	if r := rgnOf(n); r != nil {
		return r
	}

	a := rasm.As[*Area](n.ParentWidget())
	if a == nil {
		return nil
	}

	r := &Region{Content: n.Widget(), Type: regionImplicitType(n)}

	r.Alignment = regionTypeInfo(r.Type).Alignment

	a.storeRegion(n, r)

	return r
}

func (area *Area) storeRegion(n *rasm.Base, r *Region) {
	if area.byChild == nil {
		area.byChild = make(map[*rasm.Base]*Region)
	}

	r.child, r.slot = n, r.Type
	area.byChild[n] = r
}

// Overlapping regions float above the remaining space instead of consuming it.
func rctConsumeX(remainder *image.Rectangle, region *Region, fromRight bool) {
	if region.Overlap {
		return
	}

	if fromRight {
		remainder.Max.X = region.WinRct.Min.X - 1
	} else {
		remainder.Min.X = region.WinRct.Max.X + 1
	}
}

// dir specifies the dimension to check, not the split edge.
func rctFits(rect *image.Rectangle, dirAxis int, size int) int {
	if dirAxis == AxisH {
		return rect.Dx() + 1 - size
	}

	return rect.Dy() + 1 - size
}

func checkOverlapAfterShift(regions []*rasm.Base, index int, region *Region, align int) {
	for iter := index - 1; iter >= 0; iter-- {
		ri := regionProps(regions[iter])
		if ri == nil || ri.Hidden || !ri.Overlap || ri.Alignment == RgnAlignFloat {
			continue
		}

		if ri.Alignment != align {
			if _, ok := regionIntersection(ri.WinRct, region.WinRct); ok {
				region.Flag |= RgnFlagTooSmall

				return
			}
		}
	}
}

func regionPreferredSize(rd *rasm.Renderer, node *rasm.Base, region *Region, info regionTypeDef) (width, height int) {
	alignment := region.Alignment

	var naturalW, naturalH float32

	if alignment == RgnAlignFloat {
		naturalW, naturalH = rasm.Layout(node, rd, rasm.Loose(0)).Preferred() // the HUD sizes itself to its panel
	}

	var prefSizeX int

	switch {
	case alignment == RgnAlignFloat:
		prefSizeX = scalar.IRound(naturalW)
	case region.Size > 1:
		prefSizeX = int(rd.Scale() * (float32(region.Size) + 0.5))
	default:
		prefSizeX = int(rd.Scale() * float32(info.PrefSizeX))
	}

	var prefSizeY int

	switch {
	case info.FixedHeight:
		prefSizeY = HeaderSize(rd)
	case alignment == RgnAlignFloat:
		prefSizeY = scalar.IRound(naturalH)
	case region.Size > 1:
		prefSizeY = int(rd.Scale() * (float32(region.Size) + 0.5))
	default:
		prefSizeY = int(rd.Scale() * float32(info.PrefSizeY))
	}

	return prefSizeX, prefSizeY
}

// Region coordinates include the last pixel on both axes.
func regionContains(r image.Rectangle, x, y int) bool {
	return x >= r.Min.X && x <= r.Max.X && y >= r.Min.Y && y <= r.Max.Y
}

func regionIntersection(a, b image.Rectangle) (image.Rectangle, bool) {
	lo := image.Pt(max(a.Min.X, b.Min.X), max(a.Min.Y, b.Min.Y))
	hi := image.Pt(min(a.Max.X, b.Max.X), min(a.Max.Y, b.Max.Y))

	if hi.X < lo.X || hi.Y < lo.Y {
		return image.Rectangle{}, false
	}

	return image.Rectangle{Min: lo, Max: hi}, true
}

func regionFloatRect(
	rd *rasm.Renderer,
	region *Region,
	overlapRemainder *image.Rectangle,
	prefSizeX, prefSizeY int,
) {
	// Aligns to the lower left of the area (only the HUD floats).
	size := image.Pt(max(0, overlapRemainder.Dx()-rd.Unit()/2), max(0, overlapRemainder.Dy()-rd.Unit()/2))
	center := overlapRemainder.Min.Add(overlapRemainder.Max).Div(2)
	origin := center.Sub(size.Div(2))
	margin := image.Rectangle{Min: origin, Max: origin.Add(size)}

	region.WinRct.Min.X = margin.Min.X + region.OffsetX
	region.WinRct.Min.Y = margin.Min.Y + region.OffsetY
	region.WinRct.Max.X = region.WinRct.Min.X + prefSizeX - 1
	region.WinRct.Max.Y = region.WinRct.Min.Y + prefSizeY - 1
	region.WinRct, _ = regionIntersection(region.WinRct, margin)

	if region.WinRct.Dx() != prefSizeX-1 {
		region.Flag |= RgnFlagSizeClampX
	}

	if region.WinRct.Dy() != prefSizeY-1 {
		region.Flag |= RgnFlagSizeClampY
	}

	test := rasm.Pixels(region.WinRct.Min.X, region.WinRct.Min.Y, rd.Unit(), rd.Unit())

	test, _ = regionIntersection(test, margin)

	if test.Dx() < rd.Unit() || test.Dy() < rd.Unit() {
		region.Flag |= RgnFlagTooSmall
	}
}

func regionVerticalRect(rd *rasm.Renderer, region *Region, winrct *image.Rectangle, prefSizeY int) {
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
		region.WinRct.Min.Y = region.WinRct.Max.Y - prefSizeY + 1
		winrct.Max.Y = region.WinRct.Min.Y - 1
	} else {
		region.WinRct.Max.Y = region.WinRct.Min.Y + prefSizeY - 1
		winrct.Min.Y = region.WinRct.Max.Y + 1
	}

	*winrct = winrct.Canon()
}

func regionHorizontalRect(
	rd *rasm.Renderer,
	region *Region,
	info regionTypeDef,
	winrct *image.Rectangle,
	prefSizeX int,
) {
	alignment := region.Alignment

	width := winrct.Dx() + 1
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

			*winrct = winrct.Canon()
		case info.CategoryTabs:
			// Too narrow for content so show only the category tabs.
			catMin := int(float32(uiPanelCategoryMinWidth) * rd.Scale())

			region.WinRct = *winrct

			if alignment == RgnAlignRight {
				region.WinRct.Min.X = region.WinRct.Max.X - catMin + 1
			} else {
				region.WinRct.Max.X = region.WinRct.Min.X + catMin - 1
			}

			rctConsumeX(winrct, region, alignment == RgnAlignRight)

			*winrct = winrct.Canon()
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
			region.WinRct.Min.X = region.WinRct.Max.X - prefSizeX + 1
			winrct.Max.X = region.WinRct.Min.X - 1
		} else {
			region.WinRct.Max.X = region.WinRct.Min.X + prefSizeX - 1
			winrct.Min.X = region.WinRct.Max.X + 1
		}

		*winrct = winrct.Canon()
	}
}

func regionStoreSize(rd *rasm.Renderer, region *Region, isHidden bool) {
	region.WinX = region.WinRct.Dx() + 1
	region.WinY = region.WinRct.Dy() + 1

	if region.WinY <= BorderWidth && !isHidden {
		region.Flag |= RgnFlagTooSmall // don't draw when just a couple pixels tall
	}

	// If the region opened normally, store this for hide/reveal usage.
	if pixels := region.thickness(); pixels > 1 {
		region.Size = int((float32(pixels) + 0.5) / rd.Scale())
	}
}

func takeMainRect(remainder *image.Rectangle) image.Rectangle {
	main := *remainder
	if rctFits(remainder, AxisV, 1) < 0 || rctFits(remainder, AxisH, 1) < 0 {
		main.Max.X = main.Min.X
		main.Max.Y = main.Min.Y
	}

	*remainder = image.Rectangle{}

	return main
}

func boolFloat(v bool) float64 {
	if v {
		return 1
	}

	return 0
}

func rgnOf(n *rasm.Base) *Region {
	if n != nil {
		if a := rasm.As[*Area](n.ParentWidget()); a != nil {
			r := a.byChild[n]
			if r != nil {
				r.validIdentity()
			}

			return r
		}
	}

	return nil
}

func regionActionEdge(region *Region, winrct *image.Rectangle, alignment int) {
	region.WinRct = *winrct

	switch alignment {
	case RgnAlignTop:
		region.WinRct.Min.Y = region.WinRct.Max.Y
	case RgnAlignBottom:
		region.WinRct.Max.Y = region.WinRct.Min.Y
	case RgnAlignRight:
		region.WinRct.Min.X = region.WinRct.Max.X
	case RgnAlignLeft:
		region.WinRct.Max.X = region.WinRct.Min.X
	default:
		region.WinRct.Max.X = region.WinRct.Min.X
	}

	region.WinRct = region.WinRct.Canon()
}

func headerHeight(rd *rasm.Renderer) float32 {
	return rd.LayoutUnit() + rd.Scale()*headerPaddingY
}

// hiddenInFocus reports whether focus mode hides the region.
func hiddenInFocus(typ int) bool {
	return typ == RgnUI || typ == RgnHeader || typ == RgnToolHeader || typ == RgnFooter ||
		typ == RgnTools || typ == RgnNavBar || typ == RgnExecute || typ == RgnAssetShelf
}

// space returns the bounds of the screen or standalone area.
func (area *Area) space() image.Rectangle {
	if screen := area.screen(); screen != nil {
		return rasm.NodeRect(screen)
	}

	return rasm.NodeRect(area)
}

// orderedRegions returns regions in layout order with the main view last.
func (area *Area) orderedRegions(limit int) []*rasm.Base {
	out := make([]*rasm.Base, 0, min(limit, area.ChildCount()))
	for typ := RgnHeader; typ < RgnNum && len(out) < limit; typ++ {
		for _, c := range area.ChildBases() {
			if len(out) >= limit {
				break
			}

			r := regionProps(c)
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
		ri := regionProps(regions[iter])
		if ri == nil || ri.Hidden || !ri.Overlap || ri.Alignment == RgnAlignFloat {
			continue
		}

		align1 = ri.Alignment
		if _, ok := regionIntersection(ri.WinRct, region.WinRct); ok {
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
			if region.WinRct.Max.X+ri.WinX > area.Bounds.Dx()-rasm.RendererOf(area).Unit() {
				region.Flag |= RgnFlagTooSmall

				return
			}

			region.WinRct = region.WinRct.Add(image.Pt(ri.WinX, 0))
		case RgnAlignRight:
			if region.WinRct.Min.X-ri.WinX < rasm.RendererOf(area).Unit() {
				region.Flag |= RgnFlagTooSmall

				return
			}

			region.WinRct = region.WinRct.Sub(image.Pt(ri.WinX, 0))
		}
	}

	checkOverlapAfterShift(regions, index, region, align)
}

// regionRectCalc allocates space for one region, leaving the remainder for the main view.
func (area *Area) regionRectCalc(rd *rasm.Renderer, regions []*rasm.Base, index int, remainder,
	overlapRemainder *image.Rectangle,
) (image.Rectangle, bool) {
	node := regions[index]
	region := regionProps(node)

	if region == nil {
		return takeMainRect(remainder), true
	}

	info := regionTypeInfo(region.Type)
	alignment := region.Alignment
	isHidden := region.Hidden

	region.Overlap = info.Overlap && !region.NoOverlap
	region.WinRct = image.Rectangle{}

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

	region.Visible = !region.Hidden && region.Flag&RgnFlagTooSmall == 0

	return image.Rectangle{}, false
}

func (area *Area) azoneAdd(typ int) *ActionZone {
	area.zones = append(area.zones, ActionZone{Type: typ})

	return &area.zones[len(area.zones)-1]
}

func (area *Area) initActionZones(screen host) {
	area.zones = area.zones[:0]

	if screen == nil || area.full != ScreenNormal ||
		screen.ResizeOnly() {
		return
	}

	// The left zone spans the header height; shorter right zones avoid scrollbars.
	t := area.Bounds
	px := int(rasm.RendererOf(area).Px())
	hs := HeaderSize(rasm.RendererOf(area))
	spotLeft := uiHeaderOffset(rasm.RendererOf(screen))
	spotRight := 8 * rasm.RendererOf(area).Scale()
	spotH := 0.6 * float32(rasm.RendererOf(area).Unit())
	coords := [4][4]float32{
		{float32(t.Min.X - px), float32(t.Min.Y - px), float32(t.Min.X) + spotLeft, float32(t.Min.Y + hs)},
		{float32(t.Max.X) - spotRight, float32(t.Min.Y - px), float32(t.Max.X + px), float32(t.Min.Y) + spotH},
		{float32(t.Min.X - px), float32(t.Max.Y - hs), float32(t.Min.X) + spotLeft, float32(t.Max.Y + px)},
		{float32(t.Max.X) - spotRight, float32(t.Max.Y) - spotH, float32(t.Max.X + px), float32(t.Max.Y + px)},
	}

	for i := range 4 {
		az := area.azoneAdd(ZoneCorner)

		az.Rect = image.Rect(int(coords[i][0]), int(coords[i][1]), int(coords[i][2]), int(coords[i][3]))
	}
}

func (area *Area) fullscreenAzoneInit(region *Region) {
	az := area.azoneAdd(azoneFullscreen)
	fade := int(6.5 * float32(rasm.RendererOf(area).Unit()))

	az.Rect = image.Rect(region.WinRct.Max.X-fade, region.WinRct.Max.Y-fade, region.WinRct.Max.X, region.WinRct.Max.Y)
}

func (area *Area) regionAzoneEdge(az *ActionZone, region *Region) {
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
		az.Rect = image.Rect(w.Min.X, w.Max.Y-padIn, w.Max.X, w.Max.Y+padOut)
	case aeBottomToTopLeft:
		az.Rect = image.Rect(w.Min.X, w.Min.Y-padIn, w.Max.X, w.Min.Y+padOut)
	case aeLeftToTopRight:
		az.Rect = image.Rect(w.Min.X-padOut, w.Min.Y, w.Min.X+padIn, w.Max.Y)
	case aeRightToTopLeft:
		az.Rect = image.Rect(w.Max.X-padIn, w.Min.Y, w.Max.X+padOut, w.Max.Y)
	}
}

// regionAzoneTabPlus gives a zero-sized region an edge tab.
func (area *Area) regionAzoneTabPlus(az *ActionZone, region *Region) {
	edgeOffset := float32(1)
	tabSizeX := 1 * float32(rasm.RendererOf(area).Unit())
	tabSizeY := 0.5 * float32(rasm.RendererOf(area).Unit())
	w := &region.WinRct
	px := int(rasm.RendererOf(area).Px())

	switch az.Edge {
	case aeTopToBottomRight:
		add := 0
		if w.Max.Y == area.Bounds.Min.Y {
			add = 1
		}

		az.Rect = image.Rect(
			int(float32(w.Max.X)-(edgeOffset+1)*tabSizeX),
			w.Max.Y-px,
			int(float32(w.Max.X)-edgeOffset*tabSizeX),
			int(float32(w.Max.Y-add)+tabSizeY),
		)
	case aeBottomToTopLeft:
		az.Rect = image.Rect(
			int(float32(w.Max.X)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Min.Y)-tabSizeY),
			int(float32(w.Max.X)-edgeOffset*tabSizeX),
			w.Min.Y+px,
		)
	case aeLeftToTopRight:
		az.Rect = image.Rect(
			int(float32(w.Min.X)-tabSizeY),
			int(float32(w.Max.Y)-(edgeOffset+1)*tabSizeX),
			w.Min.X+px,
			int(float32(w.Max.Y)-edgeOffset*tabSizeX),
		)
	case aeRightToTopLeft:
		az.Rect = image.Rect(
			w.Max.X-px,
			int(float32(w.Max.Y)-(edgeOffset+1)*tabSizeX),
			int(float32(w.Max.X)+tabSizeY),
			int(float32(w.Max.Y)-edgeOffset*tabSizeX),
		)
	}
}

func (area *Area) regionAzoneEdgePoll(region *Region, isFullscreen bool) bool {
	if area.Bounds.Dy() < int(float32(HeaderSize(rasm.RendererOf(area)))*1.5) {
		return false
	}

	isHidden := region.Hidden || region.Flag&RgnFlagTooSmall != 0
	if isHidden && isFullscreen {
		return false
	}

	if !isHidden && (region.Type == RgnHeader || region.Type == RgnToolHeader) {
		return false
	}

	return true
}

func (area *Area) addRegionZones(screen host, node *rasm.Base, region *Region) {
	isFullscreen := screen != nil && area.full == ScreenFull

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

	if region.Hidden || region.Flag&RgnFlagTooSmall != 0 {
		area.regionAzoneTabPlus(az, region)
	} else {
		area.regionAzoneEdge(az, region)
	}
}

func (area *Area) regionLayout(space, bounds image.Rectangle) rasm.Rect {
	r := ToWindow(space, &bounds)
	layout := area.Box().LayoutRect

	// Only internal region edges are pinned to the pixel grid.
	if bounds.Min.X != area.Bounds.Min.X {
		layout.Xmin = float32(r.Min.X)
	}

	if bounds.Max.X != area.Bounds.Max.X {
		layout.Xmax = float32(r.Max.X)
	}

	if bounds.Max.Y != area.Bounds.Max.Y {
		layout.Ymin = float32(r.Min.Y)
	}

	if bounds.Min.Y != area.Bounds.Min.Y {
		layout.Ymax = float32(r.Max.Y)
	}

	return layout
}

func (area *Area) updateRegionSizes(rd *rasm.Renderer, screen host) {
	if screen == nil {
		area.Bounds = image.Rectangle{Max: image.Pt(area.Box().W-1, area.Box().H-1)}
	}

	regions := area.orderedRegions(RgnNum)
	rect := area.Bounds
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

	for _, c := range area.ChildBases() {
		placed := slices.Contains(regions, c)
		region := regionProps(c)

		if !placed {
			rasm.Layout(c, rd, rasm.Tight(0, 0)).At(rd, area.Box().LayoutRect.Xmin, area.Box().LayoutRect.Ymin)

			continue
		}

		if region != nil {
			r := area.regionLayout(space, region.WinRct)
			if region.Visible {
				rasm.Layout(c, rd, rasm.Tight(r.W(), r.H())).At(rd, r.Xmin, r.Ymin)
			} else {
				rasm.Layout(c, rd, rasm.Tight(0, 0)).At(rd, r.Xmin, r.Ymin)
			}

			area.addRegionZones(screen, c, region)
		} else {
			r := area.regionLayout(space, main)
			rasm.Layout(c, rd, rasm.Tight(max(0, r.W()), max(0, r.H()))).At(rd, r.Xmin, r.Ymin)
		}
	}

	if screen != nil && area.full == ScreenFull && len(regions) > 0 {
		// the exit icon in the main region's top-right corner
		corner := Region{WinRct: main}
		area.fullscreenAzoneInit(&corner)
	}
}

func (area *Area) maxRegionSize(scaleNode *rasm.Base, edge int) int {
	scaleRegion := rgnOf(scaleNode)
	dist := area.Bounds.Dy()

	if edge == aeRightToTopLeft || edge == aeLeftToTopRight {
		dist = area.Bounds.Dx()
	}

	// Subtract the width of regions on the opposite side.
	for _, c := range area.ChildBases() {
		region := regionProps(c)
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

	area.Relayout()
	area.Invalidate()

	screen := area.screen() // first: a resize handler may close the area

	rasm.Emit(regionNode, rasm.EvResize, nil, float64(region.Size), boolFloat(region.Hidden))

	if screen != nil {
		rasm.Emit(screen, rasm.EvChange, nil, 0, 0)
	}
}

func (area *Area) regionToggleHidden(regionNode *rasm.Base) {
	region := rgnOf(regionNode)

	region.Hidden = !region.Hidden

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

func (area *Area) index() int {
	return area.Parent().ChildIndex(&area.Base)
}

func (area *Area) screen() host {
	if area == nil {
		return nil
	}

	return rasm.As[host](area.ParentWidget())
}

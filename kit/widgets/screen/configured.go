// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Region names as upstream sets them.
const (
	RegionHeader  = "header"
	RegionToolbar = "toolbar"
	RegionSidebar = "sidebar"
	RegionFooter  = "footer"
	RegionWindow  = "window"
)

// ScreenOpts is Screen.
type ScreenOpts struct {
	kit.Opts
	Axis        int     // AxisV (left/right) or AxisH (top/bottom)
	Factor      float32 // 0.5 when zero
	Saved       string  // a saved arrangement; the host refills editors
	ResizeOnly  bool    // only the edges drag (upstream ops="resize")
	Transparent bool    // the host draws the regions' contents
	OnArea      func(area *Area, index, kind int)
	OnWindow    func(area *Area) // upstream's on_window: dragged out of the window
	OnChange    func(layout string)
}

// NewScreenWith assembles areas in visual order, with Factor setting the first area’s share.
func NewScreenWith(o ScreenOpts, areas ...*Area) *Screen {
	s := NewScreen()
	o.Apply(s)
	if !o.Fixed { // upstream defaults fill to true
		s.SetFill(true)
	}
	if o.ResizeOnly {
		s.SetResizeOnly(true)
	}
	if o.Transparent {
		s.SetTransparent(true)
	}
	s.addAreas(o, areas)
	if o.Saved != "" {
		s.SetLayout(o.Saved)
	}
	if o.OnArea != nil || o.OnChange != nil || o.OnWindow != nil {
		cb, ch, win := o.OnArea, o.OnChange, o.OnWindow
		kit.On(s, kit.Handlers{
			Area: func(source kit.Widget, index, kind int) {
				area := eventArea(source, index)
				if kind == AreaWindow && win != nil {
					win(area)
				}
				if cb != nil {
					cb(area, index, kind)
				}
			},
			Change: func(kit.Widget) {
				if ch != nil {
					ch(s.Layout())
				}
			},
		})
	}

	return s
}

func eventArea(w kit.Widget, index int) *Area {
	if screen := kit.As[*Screen](w); screen != nil {
		return kit.As[*Area](screen.Child(index))
	}

	return kit.As[*Area](w)
}

func (s *Screen) addAreas(o ScreenOpts, areas []*Area) {
	axis, factor := o.Axis, o.Factor
	if axis != AxisH {
		axis = AxisV
	}
	if factor <= 0 || factor >= 1 {
		factor = 0.5
	}
	// kit factors run from the left, and from the bottom for AxisH
	kitFactor := factor
	if axis == AxisH {
		kitFactor = 1 - factor
	}
	newIsFirst := kitFactor <= 0.5
	if axis == AxisH {
		newIsFirst = kitFactor > 0.5
	}
	var current *Area

	for _, tpl := range areas {
		if tpl == nil {
			continue
		}
		if current == nil {
			s.Add(tpl)
			current = tpl
			continue
		}
		next := current.split(axis, kitFactor)
		if next == nil {
			break
		}
		if newIsFirst {
			// Move the current area before installing the next template.
			moveArea(current, next)
			moveArea(tpl, current)
		} else {
			moveArea(tpl, next)
			current = next
		}
	}
}

// NewTwoAreaScreen stacks two areas vertically for AxisH or horizontally for AxisV.
func NewTwoAreaScreen(o ScreenOpts, first, second *Area) *Screen {
	return NewScreenWith(o, first, second)
}

// ScreenAreas is upstream's Screen.areas.
func ScreenAreas(s *Screen) []*Area {
	if s == nil {
		return nil
	}

	var areas []*Area

	for _, a := range s.areas {
		areas = append(areas, a)
	}

	return areas
}

// AreaByEditor is the first area showing editor, or nil.
func AreaByEditor(s *Screen, editor string) *Area {
	if s == nil {
		return nil
	}

	for _, a := range s.areas {
		if a.Editor() == editor {
			return a
		}
	}

	return nil
}

// AreasByEditor is every area showing editor.
func AreasByEditor(s *Screen, editor string) []*Area {
	if s == nil {
		return nil
	}

	var out []*Area

	for _, a := range s.areas {
		if a.Editor() == editor {
			out = append(out, a)
		}
	}

	return out
}

// SplitArea splits an area at factor and returns the new area.
func SplitArea(a *Area, axis int, factor float32) *Area {
	return a.split(axis, factor)
}

// CreateArea makes an area showing editor: the first area on an empty screen, else a split of the last one.
func CreateArea(s *Screen, editor string, axis int, factor float32) *Area {
	if s == nil {
		return nil
	}
	if len(s.Kids) == 0 {
		a := NewArea(editor)
		a.SetFill(true) // areas this helper makes fill, as upstream does
		s.Add(a)

		return a
	}
	a := s.area(len(s.Kids)-1).split(axis, factor)
	if a != nil {
		a.SetEditor(editor)
	}

	return a
}

// JoinArea makes gone join into keep along their shared edge.
func JoinArea(first, second *Area) bool {
	return AreaJoin(first, second)
}

// DockArea moves area beside target (or into it with DockCenter).
func DockArea(area, dest *Area, where int, factor float32) bool {
	return AreaDock(area, dest, where, factor)
}

// SwapArea trades the two areas' places.
func SwapArea(first, second *Area) bool {
	return AreaSwap(first, second)
}

// CloseArea lets a neighbor take the area's place.
func CloseArea(area *Area) bool {
	return AreaClose(area)
}

// RegionOpts is Region and Area region specs.
type RegionOpts struct {
	Region    string // header, toolbar, sidebar, footer, window, ...
	Side      string // top, bottom, left, right, float
	Size      *int
	Hidden    bool
	Overlap   *bool
	Hotkey    string
	Resizable *bool
	MaxSize   *int
	OnResize  func(size int, hidden bool)
}

// ApplyRegion applies o to node and returns it. One region of each type per area; "window" is the area's main region.
func ApplyRegion(child kit.Widget, o RegionOpts) kit.Widget {
	node := kit.BaseOf(child)
	if node == nil {
		return nil
	}
	if o.Region != "" {
		RegionSetName(node, o.Region)
	}
	if o.Side != "" {
		RegionSetSide(node, o.Side)
	}
	if o.Size != nil {
		RegionSetSize(node, *o.Size)
	}
	if o.Hidden {
		RegionSetHidden(node, true)
	}
	if o.Overlap != nil {
		RegionSetOverlap(node, *o.Overlap)
	}
	if o.Hotkey != "" {
		RegionSetHotkey(node, o.Hotkey)
	}
	if o.Resizable != nil {
		RegionSetResizable(node, *o.Resizable)
	}
	if o.MaxSize != nil {
		RegionSetMaxSize(node, *o.MaxSize)
	}
	setResize(node, o.OnResize)

	return node.Widget
}

// RegionSpec is one named region of an Area.
type RegionSpec struct {
	Node kit.Widget
	RegionOpts
}

// AreaOpts is Area.
type AreaOpts struct {
	kit.Opts
	Header []kit.Widget // nil: no header region
}

// NewAreaWith builds an area showing editor: an optional header, the main window body, then the named regions.
func NewAreaWith(editor string, body kit.Widget, o AreaOpts, regions ...RegionSpec) *Area {
	n := NewArea(editor)
	o.Apply(n)
	if !o.Fixed { // upstream defaults fill to true
		n.SetFill(true)
	}
	if o.Header != nil {
		n.Add(NewAreaHeader(kit.Opts{}, o.Header...))
	}
	if body != nil {
		n.Add(body)
	}

	for _, r := range regions {
		if r.Node != nil {
			ApplyRegion(r.Node, r.RegionOpts)
			n.Add(r.Node)
		}
	}

	return n
}

// moveArea hands a template's editor and children to an area node.
func moveArea(tpl, dst *Area) {
	if tpl == nil || dst == nil || tpl == dst {
		return
	}
	dst.editor = tpl.Editor()
	dst.Desc = tpl.Desc
	dst.Weight = tpl.Weight
	dst.Fill = tpl.Fill

	dst.SetVisible(tpl.Visible())
	dst.SetEnabled(tpl.Enabled())
	dst.SetEvents(tpl.EventsEnabled())
	dst.SetViewEvents(tpl.ViewEventsEnabled())
	dst.Retained, tpl.Retained = tpl.Retained, false
	dst.MoveHandlers(tpl)

	for _, c := range append([]*kit.Base(nil), tpl.Kids...) {
		dst.Add(c)
	}
}

// NewAreaHeader keeps non-spacer children at their natural width.
func NewAreaHeader(o kit.Opts, children ...kit.Widget) *Areaheader {
	n := NewEmptyAreaHeader()
	o.Apply(n)

	for _, w := range children {
		n.Add(w)
		c := kit.BaseOf(w)
		if c != nil && !isHeaderSpacer(c) {
			c.SetWeight(float32(0))
		}
	}

	return n
}

// AreaScreen is the screen the area is on, or nil.
func AreaScreen(a *Area) *Screen {
	return a.screen()
}

// AreaRegionOf is the area's child of a region type ("window" for main).
func AreaRegionOf(a *Area, region string) kit.Widget {
	typ := regionTypeFromName(region)
	if a == nil || typ < 0 {
		return nil
	}
	if child := a.region(typ); child != nil {
		return child.Widget
	}

	return nil
}

// AreaFull is "", "maximized" or "focus".
func AreaFull(a *Area) string {
	if a != nil {
		switch a.FullMode() {
		case ScreenMaximized:
			return "maximized"
		case ScreenFull:
			return "focus"
		}
	}

	return ""
}

// MaximizeArea enters Ctrl+Space maximized mode.
func MaximizeArea(a *Area) {
	if a != nil {
		a.SetFullMode(ScreenMaximized)
	}
}

// FocusArea enters Ctrl+Alt+Space focus mode.
func FocusArea(a *Area) {
	if a != nil {
		a.SetFullMode(ScreenFull)
	}
}

// RestoreArea leaves maximized/focus mode.
func RestoreArea(a *Area) {
	if a != nil {
		a.SetFullMode(ScreenNormal)
	}
}

func setResize(n *kit.Base, cb func(size int, hidden bool)) {
	if n == nil || cb == nil {
		return
	}
	fn := func(_ kit.Widget, size int, hidden bool) { cb(size, hidden) }
	kit.On(n, kit.Handlers{Resize: fn})
}

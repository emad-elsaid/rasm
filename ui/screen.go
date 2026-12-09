// Screen and Area: Blender's area layout over kit's screen subsystem
// (kit/screen.go, kit/area.go): splits, joins, docks, regions.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import "github.com/emad-elsaid/bui-go/kit"

// Screen axes and dock targets, as kit's BK_AXIS_* / BK_DOCK_*.
const (
	AxisH = kit.AxisH
	AxisV = kit.AxisV

	DockLeft   = kit.DockLeft
	DockRight  = kit.DockRight
	DockTop    = kit.DockTop
	DockBottom = kit.DockBottom
	DockCenter = kit.DockCenter
)

// Region names as the Python binding sets them.
const (
	RegionHeader  = "header"
	RegionToolbar = "toolbar"
	RegionSidebar = "sidebar"
	RegionFooter  = "footer"
	RegionWindow  = "window"
)

// ScreenOpts is Screen.
type ScreenOpts struct {
	Opts
	Axis        int     // kit.AxisV (left/right) or kit.AxisH (top/bottom)
	Factor      float32 // 0.5 when zero
	Saved       string  // a ScreenLayout arrangement; the host refills editors
	ResizeOnly  bool    // only the edges drag (Python ops="resize")
	Transparent bool    // the host draws the regions' contents
	OnArea      func(area *kit.Node, index, kind int)
	OnWindow    func(area *kit.Node) // Python's on_window: dragged out of the window
	OnChange    func(layout string)
}

// Screen builds a screen from area templates in visual order (left/right
// for AxisV, top/bottom for AxisH); Factor is the first area's share.
func Screen(o ScreenOpts, areas ...*kit.Node) *kit.Node {
	s := kit.NewScreen()
	o.Opts.apply(s)
	if !o.Fixed { // Python's setdefault("fill", True)
		kit.SetNum(s, "fill", 1)
	}
	if o.ResizeOnly {
		kit.SetStr(s, "ops", "resize")
	}
	if o.Transparent {
		kit.SetNum(s, "transparent", 1)
	}
	axis, factor := o.Axis, o.Factor
	if axis != kit.AxisH {
		axis = kit.AxisV
	}
	if factor <= 0 || factor >= 1 {
		factor = 0.5
	}
	// kit factors run from the left, and from the bottom for AxisH
	kitFactor := factor
	if axis == kit.AxisH {
		kitFactor = 1 - factor
	}
	newIsFirst := kitFactor <= 0.5
	if axis == kit.AxisH {
		newIsFirst = kitFactor > 0.5
	}
	var current *kit.Node
	for _, tpl := range areas {
		if tpl == nil {
			continue
		}
		if current == nil {
			s.Add(tpl)
			current = tpl
			continue
		}
		next := kit.AreaSplit(current, axis, kitFactor)
		if next == nil {
			break
		}
		if newIsFirst {
			// the new area is before current: it takes current's place, and
			// current (the last area) takes this template
			moveArea(current, next)
			moveArea(tpl, current)
		} else {
			moveArea(tpl, next)
			current = next
		}
	}
	if o.Saved != "" {
		kit.SetStr(s, "layout", o.Saved)
	}
	if o.OnArea != nil || o.OnChange != nil || o.OnWindow != nil {
		cb, ch, win := o.OnArea, o.OnChange, o.OnWindow
		On(s, Handlers{
			Area: func(n *kit.Node, index, kind int) {
				area := n
				if n != nil && n.Type() == "screen" {
					area = nil
					if index >= 0 && index < len(n.Kids) {
						area = n.Kids[index]
					}
				}
				if kind == kit.AreaWindow && win != nil {
					win(area)
				}
				if cb != nil {
					cb(area, index, kind)
				}
			},
			Change: func(n *kit.Node) {
				if ch != nil {
					ch(ScreenLayout(n))
				}
			},
		})
	}
	return s
}

// TwoAreaScreen is the default two-area screen: first and second side by
// side (AxisV) or stacked (AxisH), first taking Factor.
func TwoAreaScreen(o ScreenOpts, first, second *kit.Node) *kit.Node {
	return Screen(o, first, second)
}

// ScreenAreas is Python's Screen.areas.
func ScreenAreas(s *kit.Node) []*kit.Node {
	if s == nil {
		return nil
	}
	return append([]*kit.Node(nil), s.Kids...)
}

// AreaByEditor is the first area showing editor, or nil.
func AreaByEditor(s *kit.Node, editor string) *kit.Node {
	for _, a := range ScreenAreas(s) {
		if a.Text == editor {
			return a
		}
	}
	return nil
}

// AreasByEditor is every area showing editor.
func AreasByEditor(s *kit.Node, editor string) []*kit.Node {
	var out []*kit.Node
	for _, a := range ScreenAreas(s) {
		if a.Text == editor {
			out = append(out, a)
		}
	}
	return out
}

// SplitArea splits an area at factor and returns the new area.
func SplitArea(area *kit.Node, axis int, factor float32) *kit.Node {
	if area == nil {
		return nil
	}
	return kit.AreaSplit(area, axis, factor)
}

// CreateArea makes an area showing editor: the first area on an empty
// screen, else a split of the last one.
func CreateArea(s *kit.Node, editor string, axis int, factor float32) *kit.Node {
	if s == nil {
		return nil
	}
	if len(s.Kids) == 0 {
		a := kit.NewArea(editor)
		kit.SetNum(a, "fill", 1) // Python's self-made areas fill
		s.Add(a)
		return a
	}
	a := SplitArea(s.Kids[len(s.Kids)-1], axis, factor)
	if a != nil {
		a.Text = editor
	}
	return a
}

// JoinArea makes gone join into keep along their shared edge.
func JoinArea(keep, gone *kit.Node) bool { return kit.AreaJoin(keep, gone) }

// DockArea moves area beside target (or into it with DockCenter).
func DockArea(area, target *kit.Node, where int, factor float32) bool {
	return kit.AreaDock(area, target, where, factor)
}

// SwapArea trades the two areas' places.
func SwapArea(a, b *kit.Node) bool { return kit.AreaSwap(a, b) }

// CloseArea lets a neighbor take the area's place.
func CloseArea(area *kit.Node) bool { return kit.AreaClose(area) }

// ScreenLayout is the arrangement as JSON text; store it to restore.
func ScreenLayout(s *kit.Node) string {
	if s == nil {
		return ""
	}
	v, _ := kit.GetStr(s, "layout")
	return v
}

// SetScreenLayout restores a saved arrangement.
func SetScreenLayout(s *kit.Node, layout string) bool {
	if s == nil {
		return false
	}
	return kit.SetStr(s, "layout", layout)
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

// Region applies o to node and returns it. One region of each type per
// area; "window" is the area's main region.
func Region(node *kit.Node, o RegionOpts) *kit.Node {
	if node == nil {
		return nil
	}
	if o.Region != "" {
		kit.SetStr(node, "region", o.Region)
	}
	if o.Side != "" {
		kit.SetStr(node, "side", o.Side)
	}
	if o.Size != nil {
		kit.SetNum(node, "size", float64(*o.Size))
	}
	if o.Hidden {
		kit.SetNum(node, "hidden", 1)
	}
	if o.Overlap != nil {
		kit.SetNum(node, "overlap", onOff(*o.Overlap))
	}
	if o.Hotkey != "" {
		kit.SetStr(node, "hotkey", o.Hotkey)
	}
	if o.Resizable != nil {
		kit.SetNum(node, "resizable", onOff(*o.Resizable))
	}
	if o.MaxSize != nil {
		kit.SetNum(node, "maxsize", float64(*o.MaxSize))
	}
	setResize(node, o.OnResize)
	return node
}

// RegionSpec is one named region of an Area.
type RegionSpec struct {
	Node *kit.Node
	RegionOpts
}

// AreaOpts is Area.
type AreaOpts struct {
	Opts
	Header []*kit.Node // nil: no header region
}

// Area builds an area showing editor: an optional header, the main
// window body, then the named regions.
func Area(editor string, body *kit.Node, o AreaOpts, regions ...RegionSpec) *kit.Node {
	n := kit.NewArea(editor)
	o.Opts.apply(n)
	if !o.Fixed { // Python's setdefault("fill", True)
		kit.SetNum(n, "fill", 1)
	}
	if o.Header != nil {
		n.Add(AreaHeader(StackOpts{}, o.Header...))
	}
	if body != nil {
		n.Add(body)
	}
	for _, r := range regions {
		if r.Node != nil {
			Region(r.Node, r.RegionOpts)
			n.Add(r.Node)
		}
	}
	return n
}

// moveArea hands a template's editor and children to an area node.
func moveArea(tpl, dst *kit.Node) {
	if tpl == nil || dst == nil || tpl == dst {
		return
	}
	dst.Text = tpl.Text
	dst.Desc = tpl.Desc
	dst.Weight = tpl.Weight
	dst.Fill = tpl.Fill
	const keep = kit.NFVisible | kit.NFEnabled | kit.NFEvents | kit.NFViewEvents
	dst.Flags = dst.Flags&^keep | tpl.Flags&keep
	if tpl.Ref != nil { // callbacks attached to the template follow it
		dst.SetRef(tpl.Ref)
		dst.On = tpl.On // the typed handler lives beside Ref
		tpl.SetRef(nil)
		tpl.On = nil
	} else if tpl.On != nil { // a handler set directly, without a Ref
		dst.On = tpl.On
		tpl.On = nil
	}
	for _, c := range append([]*kit.Node(nil), tpl.Kids...) {
		dst.Add(c)
	}
}

// AreaHeader is an editor header region; non-spacer children keep their
// natural width, as Python's AreaHeader does.
func AreaHeader(o StackOpts, children ...*kit.Node) *kit.Node {
	n := newStack("areaheader", o, children)
	for _, c := range children {
		if c != nil && !isHeaderSpacer(c) {
			kit.SetNum(c, "weight", 0)
		}
	}
	return n
}

func isHeaderSpacer(c *kit.Node) bool {
	return c.Type() == "separator" && c.Factor == 1
}

// AreaEditor is the name the area shows.
func AreaEditor(a *kit.Node) string {
	if a == nil {
		return ""
	}
	v, _ := kit.GetStr(a, "editor")
	return v
}

// SetAreaEditor changes the editor name.
func SetAreaEditor(a *kit.Node, editor string) {
	if a != nil {
		kit.SetStr(a, "editor", editor)
	}
}

// AreaScreen is the screen the area is on, or nil.
func AreaScreen(a *kit.Node) *kit.Node { return kit.ScreenOf(a) }

// AreaRegionOf is the area's child of a region type ("window" for main).
func AreaRegionOf(a *kit.Node, region string) *kit.Node {
	if a == nil {
		return nil
	}
	return kit.AreaRegion(a, region)
}

// AreaFull is "", "maximized" or "focus".
func AreaFull(a *kit.Node) string {
	if a == nil {
		return ""
	}
	v, _ := kit.GetStr(a, "full")
	return v
}

// MaximizeArea enters Ctrl+Space maximized mode.
func MaximizeArea(a *kit.Node) {
	if a != nil {
		kit.SetStr(a, "full", "maximized")
	}
}

// FocusArea enters Ctrl+Alt+Space focus mode.
func FocusArea(a *kit.Node) {
	if a != nil {
		kit.SetStr(a, "full", "focus")
	}
}

// RestoreArea leaves maximized/focus mode.
func RestoreArea(a *kit.Node) {
	if a != nil {
		kit.SetStr(a, "full", "")
	}
}

// RegionName is the node's region type, "" when it is not a region.
func RegionName(n *kit.Node) string { return regionStr(n, "region") }

// RegionSide is the region's side name.
func RegionSide(n *kit.Node) string { return regionStr(n, "side") }

// RegionHotkey is the region's toggle key.
func RegionHotkey(n *kit.Node) string { return regionStr(n, "hotkey") }

// RegionSize is the region's size across its area.
func RegionSize(n *kit.Node) int { return int(regionNum(n, "size")) }

// RegionHidden reports whether the user hid the region.
func RegionHidden(n *kit.Node) bool { return regionNum(n, "hidden") != 0 }

// RegionOverlap reports whether the region floats over the main view.
func RegionOverlap(n *kit.Node) bool { return regionNum(n, "overlap") != 0 }

// RegionResizable reports whether the user may drag the region.
func RegionResizable(n *kit.Node) bool { return regionNum(n, "resizable") != 0 }

// RegionMaxSize is the region's user-resize limit, 0 for none.
func RegionMaxSize(n *kit.Node) int { return int(regionNum(n, "maxsize")) }

func regionStr(n *kit.Node, key string) string {
	if n == nil {
		return ""
	}
	v, _ := kit.GetStr(n, key)
	return v
}

func regionNum(n *kit.Node, key string) float64 {
	if n == nil {
		return 0
	}
	return kit.GetNum(n, key)
}

func setResize(n *kit.Node, cb func(size int, hidden bool)) {
	if n == nil || cb == nil {
		return
	}
	fn := func(_ *kit.Node, size int, hidden bool) { cb(size, hidden) }
	if h, ok := n.RefOf().(*handler); ok && h != nil {
		h.resize = fn
		return
	}
	attach(n, &handler{resize: fn})
}

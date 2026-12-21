// SPDX-License-Identifier: GPL-3.0-or-later

// Package screenmodel shares the geometry and editing state of screens and areas.
package screenmodel

import (
	"github.com/emad-elsaid/rasm"
)

// Region names identify the parts of an editor area.
const (
	RegionHeader  = "header"
	RegionToolbar = "toolbar"
	RegionSidebar = "sidebar"
	RegionFooter  = "footer"
	RegionWindow  = "window"
)

// AddAreas installs templates in visual order, splitting each successive area.
func AddAreas[T rasm.Widget](s *Screen, axis int, factor float32, areas []T) {
	if axis != AxisH {
		axis = AxisV
	}

	if factor <= 0 || factor >= 1 {
		factor = 0.5
	}

	// rasm factors run from the left, and from the bottom for AxisH
	splitFactor := factor
	if axis == AxisH {
		splitFactor = 1 - factor
	}

	newIsFirst := splitFactor <= 0.5
	if axis == AxisH {
		newIsFirst = splitFactor > 0.5
	}

	var current *Area

	for _, child := range areas {
		tpl := AreaOf(child)
		if tpl == nil {
			continue
		}

		if current == nil {
			s.Add(tpl)

			current = tpl

			continue
		}

		next := current.split(axis, splitFactor)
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
		a := s.newArea(editor)
		a.SetFill(true)
		s.Add(a)

		return a
	}

	a := s.area(len(s.Kids)-1).split(axis, factor)
	if a != nil {
		a.SetEditor(editor)
	}

	return a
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
func ApplyRegion(child rasm.Widget, o RegionOpts) rasm.Widget {
	node := rasm.BaseOf(child)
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

	for _, c := range append([]*rasm.Base(nil), tpl.Kids...) {
		dst.Add(c)
	}
}

// AreaScreen is the screen the area is on, or nil.
func AreaScreen(a *Area) *Screen {
	return a.screen()
}

// AreaRegionOf is the area's child of a region type ("window" for main).
func AreaRegionOf(a *Area, region string) rasm.Widget {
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

func setResize(n *rasm.Base, cb func(size int, hidden bool)) {
	if n == nil || cb == nil {
		return
	}

	fn := func(_ rasm.Widget, size int, hidden bool) { cb(size, hidden) }
	rasm.On(n, rasm.Handlers{Resize: fn})
}

// The node property model (port of kit/intern/kit_core.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "unicode/utf8"

// -- the property model ------------------------------------------------------

// flagProp is g_flag_props: a bool property over a node flag.
type flagProp struct {
	key      string
	flag     int
	relayout bool
}

var flagProps = []flagProp{
	{"visible", NFVisible, true}, {"enabled", NFEnabled, false},
	{"align", NFAlign, true}, {"emboss", NFEmboss, false},
	{"vertical", NFVertical, true}, {"icon_only", NFIconOnly, true},
	{"collapsed", NFCollapsed, true}, {"integer", NFInteger, false},
	{"pinned", NFPinned, true},
	{"live", NFLive, false}, {"alpha", NFAlpha, false},
	{"square", NFSquare, false}, {"directory", NFDirectory, false},
	{"line", NFLine, false}, {"bold", NFBold, true},
	{"events", NFEvents, false}, {"nopropagate", NFNopropagate, true},
	{"viewevents", NFViewEvents, false}, {"noscrollbar", NFNoScrollbar, true},
	{"opaque", NFOpaque, false},
	{"html", NFHTML, true},
	{"bare", NFBare, false},
	{"active_default", NFActiveDefault, false},
	{"select", NFSelect, false},
}

// notifies is the C's notifies: keys that emit their own change.
func notifies(key string) bool {
	return key == "set_value"
}

// Btoi is b ? 1 : 0.
func Btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Btof is b ? 1 : 0 as a float.
func Btof(b bool) float64 {
	return float64(Btoi(b))
}

// SetPropNum is BK_set_num.
func SetPropNum(w Widget, key string, v float64) bool {
	n := baseOf(w)
	if n == nil {
		return false
	}
	if key == "" {
		return false
	}
	if !notifies(key) {
		stale(n)
	}
	return setNum(n, key, v)
}

func setNum(n *Node, key string, v float64) bool {
	if c, ok := n.Widget.(NumSetter); ok && c.SetNum(key, v) {
		return true
	}
	if r := regionSetNum(n, key, v); r != 0 { // an area's region: size, hidden ...
		return r > 0
	}
	if (key[0] == 'x' || key[0] == 'y') && viewSetNum(n, key, v) {
		return true
	}
	if key == "viewevents" && v != 0 { // the C counts the set, before the unchanged test
		viewWatchers++
	}

	for _, fp := range flagProps {
		if key == fp.key {
			on := v != 0
			if (n.Flags&fp.flag != 0) == on {
				return true
			}
			if on {
				n.Flags |= fp.flag
			} else {
				n.Flags &^= fp.flag
			}
			if fp.relayout {
				Relayout(n)
			}
			if key == "enabled" || key == "visible" {
				if ctx := n.Ctx(); ctx != nil && !on {
					ctx.forget(n)
				}
			}
			Invalidate(n)
			return true
		}
	}

	switch key {
	case "value":
		if n.Has(CapCurrent) { // BK_set_num: "value" is the active index for these
			n.Current = int(v)
			Relayout(n)
			Invalidate(n)
			return true
		}
		if n.Flags&NFDefaultSet == 0 { // the first value is the default
			n.Defval = v
			n.Flags |= NFDefaultSet
		}
		n.SetValueSilent(v)
		return true
	case "set_value": // the notifying setter
		n.SetValue(v)
		return true
	case "default":
		n.Defval = v
		n.Flags |= NFDefaultSet
		return true
	case "min":
		n.Vmin = v
		n.Flags |= NFHasMin
		return true
	case "max":
		n.Vmax = v
		n.Flags |= NFHasMax
		return true
	case "step":
		n.Step = v
		return true
	case "precision":
		n.Precision = int(v) // no clamp, as the C
		Invalidate(n)
		return true
	case "radius": // HTML look; has only when non-negative
		n.HasRadius = v >= 0
		n.Radius = float32(v)
		Invalidate(n)
		return true
	case "weight":
		n.Weight = float32(v)
		Relayout(n)
		return true
	case "fill":
		if v != 0 {
			n.Fill = 1
		} else {
			n.Fill = 0
		}
		Relayout(n)
		return true
	case "factor":
		n.Factor = v
		Relayout(n)
		Invalidate(n)
		return true
	case "spacing":
		n.Spacing = int(v)
		Relayout(n)
		return true
	case "padding":
		n.Padding = int(v)
		Relayout(n)
		return true
	case "columns":
		n.Columns = int(v)
		Relayout(n)
		return true
	case "rows":
		n.Rows = int(v)
		Relayout(n)
		return true
	case "height":
		n.HeightUnits = float32(v)
		Relayout(n)
		return true
	case "split":
		n.Split = float32(v)
		Relayout(n)
		return true
	case "scroll":
		n.Scroll = int(v)
		Relayout(n)
		Invalidate(n)
		return true
	case "scroll_x":
		n.ScrollX = int(v)
		Relayout(n)
		Invalidate(n)
		return true
	case "font_scale":
		n.FontScale = float32(v)
		Relayout(n)
		Invalidate(n)
		return true
	case "cursor": // < 0: back to the class cursor
		if v < 0 {
			n.CursorOverride = 0
		} else {
			n.CursorOverride = int(v) + 1
		}
		return true
	case "current":
		n.Current = int(v)
		Relayout(n)
		Invalidate(n)
		return true
	case "icon":
		n.Icon = int(v)
		Relayout(n)
		Invalidate(n)
		return true
	case "field_bg": // 0xAARRGGBB
		n.FieldBg = argbBytes(v)
		Invalidate(n)
		return true
	case "text_color": // 0xAARRGGBB
		n.TextColor = argbBytes(v)
		Invalidate(n)
		return true
	}
	return false
}

// GetPropNum is BK_get_num.
func GetPropNum(w Widget, key string) float64 {
	n := baseOf(w)
	if n == nil {
		return 0
	}
	if key == "" {
		return 0
	}
	if c, ok := n.Widget.(NumGetter); ok {
		if v, ok := c.GetNum(key); ok {
			return v
		}
	}
	if v, ok := regionGetNum(n, key); ok {
		return v
	}

	for _, fp := range flagProps {
		if key == fp.key {
			if n.Flags&fp.flag != 0 {
				return 1
			}
			return 0
		}
	}
	if key[0] == 'x' || key[0] == 'y' {
		if v, ok := viewGetNum(n, key); ok {
			return v
		}
	}

	switch key {
	case "value":
		if n.Has(CapCurrent) { // BK_get_num: tabs/sidetabs/sidebar keep it in current
			return float64(n.Current)
		}
		return n.Value
	case "default":
		return n.Defval
	case "min":
		return n.Vmin
	case "max":
		return n.Vmax
	case "step":
		return n.Step
	case "factor":
		return n.Factor
	case "weight":
		return float64(n.Weight)
	case "fill":
		return float64(n.Fill)
	case "scroll":
		return float64(n.Scroll)
	case "scroll_x":
		return float64(n.ScrollX)
	case "current":
		return float64(n.Current)
	case "height":
		return float64(n.HeightUnits)
	case "hot":
		return float64(n.Hot)
	case "editing":
		if n.Edit != nil || n.DragMode == 99 {
			return 1
		}
		return 0
	case "corners":
		return float64(n.Corners)
	case "radius":
		if n.HasRadius {
			return float64(n.Radius)
		}
		return -1
	}
	return 0
}

// SetPropStr is BK_set_str.
func SetPropStr(w Widget, key, v string) bool {
	n := baseOf(w)
	if n == nil {
		return false
	}
	if !notifies(key) {
		stale(n)
	}
	return setStr(n, key, v)
}

func setStr(n *Node, key, v string) bool {
	if c, ok := n.Widget.(StrSetter); ok && c.SetStr(key, v) {
		return true
	}
	if r := regionSetStr(n, key, v); r != 0 { // region, side, hotkey
		return r > 0
	}

	switch key {
	case "text", "title":
		n.Text = v
		Relayout(n)
		Invalidate(n)
		return true
	case "value":
		if c, ok := n.Widget.(StrSetter); ok && n.Has(CapMultilineInput) {
			return c.SetStr("value", v)
		}
		// string-valued nodes
		n.Text = v
		editFollowText(n)
		Invalidate(n)
		return true
	case "set_value":
		if n.Text != v {
			recordUndo(n, 1)
			n.Text = v
			editFollowText(n)
			stale(n)
			Changed(n)
		}
		return true
	case "label":
		n.Label = v
		Relayout(n)
		Invalidate(n)
		return true
	case "description":
		n.Desc = v
		return true
	case "placeholder":
		n.Placeholder = v
		Invalidate(n)
		return true
	case "mask": // one UTF-8 character, "" = plain
		n.Mask = 0
		if v != "" {
			n.Mask, _ = utf8.DecodeRuneInString(v)
		}
		if n.Edit != nil {
			n.Edit.Mask = n.Mask
		}
		Invalidate(n)
		return true
	case "suffix":
		n.Suffix = v
		Invalidate(n)
		return true
	case "category":
		n.Category = v
		Relayout(n)
		Invalidate(n)
		return true
	case "icon":
		n.Icon = IconsLookup(v)
		Relayout(n)
		Invalidate(n)
		return true
	case "icon_on":
		n.IconOn = IconsLookup(v)
		Invalidate(n)
		return true
	case "text_align":
		n.Align = strAlign(v)
		Invalidate(n)
		return true
	}
	return false
}

// GetPropStr is BK_get_str.
func GetPropStr(w Widget, key string) (string, bool) {
	n := baseOf(w)
	if n == nil {
		return "", false
	}
	if c, ok := n.Widget.(StrGetter); ok {
		if v, ok := c.GetStr(key); ok {
			return v, true
		}
	}
	if v, ok := regionGetStr(n, key); ok {
		return v, true
	}

	switch key {
	case "text", "title":
		return n.Text, true
	case "value":
		if c, ok := n.Widget.(StrGetter); ok && n.Has(CapMultilineInput) {
			return c.GetStr("value")
		}
		return n.Text, true
	case "label":
		return n.Label, true
	case "description":
		return n.Desc, true
	case "type":
		return n.Type(), true
	case "edit":
		if n.Edit != nil {
			return n.Edit.Text, true
		}
		return "", true
	}
	// placeholder, suffix and category are settable but not gettable in
	// the C, and "display" arrives with the number class
	return "", false
}

// SetPropColor is BK_set_color.
func SetPropColor(w Widget, key string, c [4]float32) bool {
	n := baseOf(w)
	if n == nil {
		return false
	}

	switch key {
	case "color", "value":
		v := c
		if n.Meta.Flags&ClsUnclamped == 0 { // the C keeps signed components for the normal ball
			for k := range v {
				v[k] = ClampF(c[k], 0, 1)
			}
		}
		n.Color = v
		Invalidate(n)
		return true
	case "bg": // fill the node's rect with Color (NFHasBG)
		n.Color = c
		if c[3] > 0 {
			n.Flags |= NFHasBG
		} else {
			n.Flags &^= NFHasBG
		}
		Invalidate(n)
		return true
	case "text_color":
		n.ColorText = rgbaBytes(c)
		n.HasColorText = true
		Invalidate(n)
		return true
	case "set_value": // the notifying setter, undo kind 2
		var v [4]float32
		for k := range v {
			v[k] = ClampF(c[k], 0, 1)
		}
		if v != n.Color {
			recordUndo(n, 2)
			n.Color = v
			Changed(n) // bk_changed: invalidate only, no relayout
		}
		return true
	}
	return false
}

// GetPropColor is BK_get_color.
func GetPropColor(w Widget, key string) ([4]float32, bool) {
	n := baseOf(w)
	if n == nil {
		return [4]float32{}, false
	}

	switch key {
	case "color", "value", "bg": // the C returns n->color for all three
		return n.Color, true
	case "text_color":
		if n.HasColorText {
			return RGBA(n.ColorText), true
		}
	}
	return [4]float32{}, false
}

// SetPropStrs is BK_set_strs: stale the node even when no key matches, as the
// C does before set_strs.
func SetPropStrs(w Widget, key string, v []string) bool {
	n := baseOf(w)
	if n == nil {
		return false
	}
	stale(n)
	if c, ok := n.Widget.(StringsSetter); ok && c.SetStrs(key, v) {
		return true
	}

	switch key {
	case "headers": // tree/table column headers
		n.Shortcuts.V = append([]string(nil), v...)
		Relayout(n)
		Invalidate(n)
		return true
	case "groups": // side tabs: "1" where a tab group starts
		n.Shortcuts.V = append([]string(nil), v...)
		Relayout(n)
		Invalidate(n)
		return true
	case "items":
		n.Items.V = append([]string(nil), v...)
		if int(n.Value) >= len(n.Items.V) {
			if len(n.Items.V) > 0 {
				n.Value = float64(len(n.Items.V) - 1)
			} else {
				n.Value = 0
			}
		}
		Relayout(n)
		Invalidate(n)
		return true
	case "icons":
		c, ok := n.Widget.(ItemIconProvider)
		if !ok {
			return false
		}
		c.SetItemIconNames(v)
		if c, ok := n.Widget.(IconObserver); ok {
			c.IconsChanged()
		} // a tree derives (off, on) pairs per toggle column
		Relayout(n)
		Invalidate(n)
		return true
	case "shortcuts":
		n.Shortcuts.V = append([]string(nil), v...)
		Invalidate(n)
		return true
	}
	return false
}

// PropStrsCount is BK_strs_count.
func PropStrsCount(w Widget, key string) int {
	n := baseOf(w)
	if n == nil {
		return 0
	}
	if c, ok := n.Widget.(StringsGetter); ok {
		if v, ok := c.GetStrs(key); ok {
			return len(v)
		}
	}

	switch key {
	case "items":
		return len(n.Items.V)
	case "icons":
		if c, ok := n.Widget.(ItemIconProvider); ok {
			return c.IconNameCount()
		}
		return 0
	case "shortcuts", "headers", "groups":
		return len(n.Shortcuts.V)
	}
	return 0
}

// PropStrsAt is BK_strs_get: one string of a list property, false when out of
// range. Headers and groups live in Shortcuts, as set_strs stores them.
func PropStrsAt(w Widget, key string, index int) (string, bool) {
	n := baseOf(w)
	if n == nil {
		return "", false
	}
	if c, ok := n.Widget.(StringsGetter); ok {
		if v, ok := c.GetStrs(key); ok {
			if index >= 0 && index < len(v) {
				return v[index], true
			}
			return "", false
		}
	}
	var v []string

	switch key {
	case "items":
		v = n.Items.V
	case "icons":
		if c, ok := n.Widget.(ItemIconProvider); ok {
			return c.IconNameAt(index)
		}
		return "", false
	case "shortcuts", "headers", "groups":
		v = n.Shortcuts.V
	}
	if index >= 0 && index < len(v) {
		return v[index], true
	}
	return "", false
}

// Region property hooks, installed by the screen plugin.
var (
	RegionSetNum func(n *Node, key string, v float64) int
	RegionGetNum func(n *Node, key string) (float64, bool)
	RegionSetStr func(n *Node, key, v string) int
	RegionGetStr func(n *Node, key string) (string, bool)
)

func regionSetNum(n *Node, key string, v float64) int {
	if RegionSetNum == nil {
		return 0
	}
	return RegionSetNum(n, key, v)
}

func regionGetNum(n *Node, key string) (float64, bool) {
	if RegionGetNum == nil {
		return 0, false
	}
	return RegionGetNum(n, key)
}

func regionSetStr(n *Node, key, v string) int {
	if RegionSetStr == nil {
		return 0
	}
	return RegionSetStr(n, key, v)
}

func regionGetStr(n *Node, key string) (string, bool) {
	if RegionGetStr == nil {
		return "", false
	}
	return RegionGetStr(n, key)
}

// SidebarTabsVisible is set by the screen plugin.
var SidebarTabsVisible func(n *Node) bool

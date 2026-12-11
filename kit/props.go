// Typed property setters. They delegate to the property layer so the
// relayout/invalidate/undo rules stay exactly the C's, and give Go code
// a checked call instead of a property-name string.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Text and identity.
func (n *Node) SetText(s string)        { SetPropStr(n, "text", s) }
func (n *Node) SetTitle(s string)       { SetPropStr(n, "title", s) }
func (n *Node) SetLabel(s string)       { SetPropStr(n, "label", s) }
func (n *Node) SetDescription(s string) { SetPropStr(n, "description", s) }
func (n *Node) SetPlaceholder(s string) { SetPropStr(n, "placeholder", s) }
func (n *Node) SetSuffix(s string)      { SetPropStr(n, "suffix", s) }
func (n *Node) SetCategory(s string)    { SetPropStr(n, "category", s) }
func (n *Node) SetMask(s string)        { SetPropStr(n, "mask", s) }
func (n *Node) SetTextAlign(a string)   { SetPropStr(n, "text_align", a) }

// Icons, by registry name or id.
func (n *Node) SetIconName(name string)   { SetPropStr(n, "icon", name) }
func (n *Node) SetIconOnName(name string) { SetPropStr(n, "icon_on", name) }
func (n *Node) SetIcon(id int)            { SetPropNum(n, "icon", float64(id)) }
func (n *Node) SetIconOn(id int)          { SetPropNum(n, "icon_on", float64(id)) }

// Numbers and factors.
func (n *Node) SetWeight(w float32)    { SetPropNum(n, "weight", float64(w)) }
func (n *Node) SetFill(on bool)        { SetPropNum(n, "fill", Btof(on)) }
func (n *Node) SetFactor(f float64)    { SetPropNum(n, "factor", f) }
func (n *Node) SetMin(v float64)       { SetPropNum(n, "min", v) }
func (n *Node) SetMax(v float64)       { SetPropNum(n, "max", v) }
func (n *Node) SetDefault(v float64)   { SetPropNum(n, "default", v) }
func (n *Node) SetStep(v float64)      { SetPropNum(n, "step", v) }
func (n *Node) SetPrecision(p int)     { SetPropNum(n, "precision", float64(p)) }
func (n *Node) SetSpacing(px int)      { SetPropNum(n, "spacing", float64(px)) }
func (n *Node) SetPadding(px int)      { SetPropNum(n, "padding", float64(px)) }
func (n *Node) SetColumns(c int)       { SetPropNum(n, "columns", float64(c)) }
func (n *Node) SetRows(r int)          { SetPropNum(n, "rows", float64(r)) }
func (n *Node) SetTile(t float32)      { SetPropNum(n, "tile", float64(t)) }
func (n *Node) SetHeight(u float32)    { SetPropNum(n, "height", float64(u)) }
func (n *Node) SetSplit(f float32)     { SetPropNum(n, "split", float64(f)) }
func (n *Node) SetScroll(px int)       { SetPropNum(n, "scroll", float64(px)) }
func (n *Node) SetScrollX(px int)      { SetPropNum(n, "scroll_x", float64(px)) }
func (n *Node) SetCurrent(i int)       { SetPropNum(n, "current", float64(i)) }
func (n *Node) SetFontScale(s float32) { SetPropNum(n, "font_scale", float64(s)) }
func (n *Node) SetRadius(r float32)    { SetPropNum(n, "radius", float64(r)) }
func (n *Node) SetSelMode(m int)       { SetPropNum(n, "selmode", float64(m)) }
func (n *Node) SetCursor(c int)        { SetPropNum(n, "cursor", float64(c)) }
func (n *Node) SetAlpha(on bool)       { SetPropNum(n, "alpha", Btof(on)) }

// Flags.
func (n *Node) SetVisible(on bool)       { SetPropNum(n, "visible", Btof(on)) }
func (n *Node) SetEnabled(on bool)       { SetPropNum(n, "enabled", Btof(on)) }
func (n *Node) SetAlign(on bool)         { SetPropNum(n, "align", Btof(on)) }
func (n *Node) SetEmboss(on bool)        { SetPropNum(n, "emboss", Btof(on)) }
func (n *Node) SetVertical(on bool)      { SetPropNum(n, "vertical", Btof(on)) }
func (n *Node) SetIconOnly(on bool)      { SetPropNum(n, "icon_only", Btof(on)) }
func (n *Node) SetCollapsed(on bool)     { SetPropNum(n, "collapsed", Btof(on)) }
func (n *Node) SetInteger(on bool)       { SetPropNum(n, "integer", Btof(on)) }
func (n *Node) SetPinned(on bool)        { SetPropNum(n, "pinned", Btof(on)) }
func (n *Node) SetLive(on bool)          { SetPropNum(n, "live", Btof(on)) }
func (n *Node) SetSquare(on bool)        { SetPropNum(n, "square", Btof(on)) }
func (n *Node) SetDirectory(on bool)     { SetPropNum(n, "directory", Btof(on)) }
func (n *Node) SetLine(on bool)          { SetPropNum(n, "line", Btof(on)) }
func (n *Node) SetBold(on bool)          { SetPropNum(n, "bold", Btof(on)) }
func (n *Node) SetEvents(on bool)        { SetPropNum(n, "events", Btof(on)) }
func (n *Node) SetNoPropagate(on bool)   { SetPropNum(n, "nopropagate", Btof(on)) }
func (n *Node) SetViewEvents(on bool)    { SetPropNum(n, "viewevents", Btof(on)) }
func (n *Node) SetNoScrollbar(on bool)   { SetPropNum(n, "noscrollbar", Btof(on)) }
func (n *Node) SetOpaque(on bool)        { SetPropNum(n, "opaque", Btof(on)) }
func (n *Node) SetHTML(on bool)          { SetPropNum(n, "html", Btof(on)) }
func (n *Node) SetBare(on bool)          { SetPropNum(n, "bare", Btof(on)) }
func (n *Node) SetActiveDefault(on bool) { SetPropNum(n, "active_default", Btof(on)) }
func (n *Node) SetSelect(on bool)        { SetPropNum(n, "select", Btof(on)) }

// Lists.
func (n *Node) SetItems(v []string)     { SetPropStrs(n, "items", v) }
func (n *Node) SetIconNames(v []string) { SetPropStrs(n, "icons", v) }
func (n *Node) SetShortcuts(v []string) { SetPropStrs(n, "shortcuts", v) }
func (n *Node) SetHeaders(v []string)   { SetPropStrs(n, "headers", v) }
func (n *Node) SetGroups(v []string)    { SetPropStrs(n, "groups", v) }

// Colors.
func (n *Node) SetColor(c [4]float32) { SetPropColor(n, "color", c) }
func (n *Node) SetBG(c [4]float32)    { SetPropColor(n, "bg", c) }
func (n *Node) SetTextColorF(c Color) { SetPropColor(n, "text_color", [4]float32(c)) }

// SetValueInitial is the C's "value" property: the first assignment also
// becomes the default, and tabs/sidetabs/sidebar keep it as the active
// tab index.
func (n *Node) SetValueInitial(v float64) { SetPropNum(n, "value", v) }

// Notifying value setters (the C's "set_value").
func (n *Node) SetValueString(s string) { SetPropStr(n, "set_value", s) }
func (n *Node) SetValueColor(c Color)   { SetPropColor(n, "set_value", [4]float32(c)) }

// SetTextValue sets the string value property (a text field's text, a
// textarea's contents).
func (n *Node) SetTextValue(s string) { SetPropStr(n, "value", s) }

// Typed getters for the generic properties.
func (n *Node) TextValue() string {
	s, _ := GetPropStr(n, "value")
	return s
}

func (n *Node) ColorValue() Color {
	c, _ := GetPropColor(n, "color")
	return Color(c)
}

func (n *Node) HeightValue() float64 { return GetPropNum(n, "height") }
func (n *Node) ScrollPos() int       { return int(GetPropNum(n, "scroll")) }

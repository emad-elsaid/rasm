// Typed property setters. They delegate to the property layer so the
// relayout/invalidate/undo rules stay exactly the C's, and give Go code
// a checked call instead of a property-name string.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// Text and identity.
func (n *Node) SetText(s string)        { setPropStr(n, "text", s) }
func (n *Node) SetTitle(s string)       { setPropStr(n, "title", s) }
func (n *Node) SetLabel(s string)       { setPropStr(n, "label", s) }
func (n *Node) SetDescription(s string) { setPropStr(n, "description", s) }
func (n *Node) SetPlaceholder(s string) { setPropStr(n, "placeholder", s) }
func (n *Node) SetSuffix(s string)      { setPropStr(n, "suffix", s) }
func (n *Node) SetCategory(s string)    { setPropStr(n, "category", s) }
func (n *Node) SetMask(s string)        { setPropStr(n, "mask", s) }
func (n *Node) SetTextAlign(a string)   { setPropStr(n, "text_align", a) }

// Icons, by registry name or id.
func (n *Node) SetIconName(name string)   { setPropStr(n, "icon", name) }
func (n *Node) SetIconOnName(name string) { setPropStr(n, "icon_on", name) }
func (n *Node) SetIcon(id int)            { setPropNum(n, "icon", float64(id)) }
func (n *Node) SetIconOn(id int)          { setPropNum(n, "icon_on", float64(id)) }

// Numbers and factors.
func (n *Node) SetWeight(w float32)    { setPropNum(n, "weight", float64(w)) }
func (n *Node) SetFill(on bool)        { setPropNum(n, "fill", boolNum(on)) }
func (n *Node) SetFactor(f float64)    { setPropNum(n, "factor", f) }
func (n *Node) SetMin(v float64)       { setPropNum(n, "min", v) }
func (n *Node) SetMax(v float64)       { setPropNum(n, "max", v) }
func (n *Node) SetDefault(v float64)   { setPropNum(n, "default", v) }
func (n *Node) SetStep(v float64)      { setPropNum(n, "step", v) }
func (n *Node) SetPrecision(p int)     { setPropNum(n, "precision", float64(p)) }
func (n *Node) SetSpacing(px int)      { setPropNum(n, "spacing", float64(px)) }
func (n *Node) SetPadding(px int)      { setPropNum(n, "padding", float64(px)) }
func (n *Node) SetColumns(c int)       { setPropNum(n, "columns", float64(c)) }
func (n *Node) SetRows(r int)          { setPropNum(n, "rows", float64(r)) }
func (n *Node) SetTile(t float32)      { setPropNum(n, "tile", float64(t)) }
func (n *Node) SetHeight(u float32)    { setPropNum(n, "height", float64(u)) }
func (n *Node) SetSplit(f float32)     { setPropNum(n, "split", float64(f)) }
func (n *Node) SetScroll(px int)       { setPropNum(n, "scroll", float64(px)) }
func (n *Node) SetScrollX(px int)      { setPropNum(n, "scroll_x", float64(px)) }
func (n *Node) SetCurrent(i int)       { setPropNum(n, "current", float64(i)) }
func (n *Node) SetFontScale(s float32) { setPropNum(n, "font_scale", float64(s)) }
func (n *Node) SetRadius(r float32)    { setPropNum(n, "radius", float64(r)) }
func (n *Node) SetSelMode(m int)       { setPropNum(n, "selmode", float64(m)) }
func (n *Node) SetCursor(c int)        { setPropNum(n, "cursor", float64(c)) }
func (n *Node) SetAlpha(on bool)       { setPropNum(n, "alpha", boolNum(on)) }

// Flags.
func (n *Node) SetVisible(on bool)       { setPropNum(n, "visible", boolNum(on)) }
func (n *Node) SetEnabled(on bool)       { setPropNum(n, "enabled", boolNum(on)) }
func (n *Node) SetAlign(on bool)         { setPropNum(n, "align", boolNum(on)) }
func (n *Node) SetEmboss(on bool)        { setPropNum(n, "emboss", boolNum(on)) }
func (n *Node) SetVertical(on bool)      { setPropNum(n, "vertical", boolNum(on)) }
func (n *Node) SetIconOnly(on bool)      { setPropNum(n, "icon_only", boolNum(on)) }
func (n *Node) SetCollapsed(on bool)     { setPropNum(n, "collapsed", boolNum(on)) }
func (n *Node) SetInteger(on bool)       { setPropNum(n, "integer", boolNum(on)) }
func (n *Node) SetPinned(on bool)        { setPropNum(n, "pinned", boolNum(on)) }
func (n *Node) SetLive(on bool)          { setPropNum(n, "live", boolNum(on)) }
func (n *Node) SetSquare(on bool)        { setPropNum(n, "square", boolNum(on)) }
func (n *Node) SetDirectory(on bool)     { setPropNum(n, "directory", boolNum(on)) }
func (n *Node) SetLine(on bool)          { setPropNum(n, "line", boolNum(on)) }
func (n *Node) SetBold(on bool)          { setPropNum(n, "bold", boolNum(on)) }
func (n *Node) SetEvents(on bool)        { setPropNum(n, "events", boolNum(on)) }
func (n *Node) SetNoPropagate(on bool)   { setPropNum(n, "nopropagate", boolNum(on)) }
func (n *Node) SetViewEvents(on bool)    { setPropNum(n, "viewevents", boolNum(on)) }
func (n *Node) SetNoScrollbar(on bool)   { setPropNum(n, "noscrollbar", boolNum(on)) }
func (n *Node) SetOpaque(on bool)        { setPropNum(n, "opaque", boolNum(on)) }
func (n *Node) SetHTML(on bool)          { setPropNum(n, "html", boolNum(on)) }
func (n *Node) SetBare(on bool)          { setPropNum(n, "bare", boolNum(on)) }
func (n *Node) SetActiveDefault(on bool) { setPropNum(n, "active_default", boolNum(on)) }
func (n *Node) SetSelect(on bool)        { setPropNum(n, "select", boolNum(on)) }

// Lists.
func (n *Node) SetItems(v []string)     { setPropStrs(n, "items", v) }
func (n *Node) SetIconNames(v []string) { setPropStrs(n, "icons", v) }
func (n *Node) SetShortcuts(v []string) { setPropStrs(n, "shortcuts", v) }
func (n *Node) SetHeaders(v []string)   { setPropStrs(n, "headers", v) }
func (n *Node) SetGroups(v []string)    { setPropStrs(n, "groups", v) }

// Colors.
func (n *Node) SetColor(c [4]float32) { setPropColor(n, "color", c) }
func (n *Node) SetBG(c [4]float32)    { setPropColor(n, "bg", c) }
func (n *Node) SetTextColorF(c Color) { setPropColor(n, "text_color", [4]float32(c)) }

// SetValueInitial is the C's "value" property: the first assignment also
// becomes the default, and tabs/sidetabs/sidebar keep it as the active
// tab index.
func (n *Node) SetValueInitial(v float64) { setPropNum(n, "value", v) }

// Notifying value setters (the C's "set_value").
func (n *Node) SetValueString(s string) { setPropStr(n, "set_value", s) }
func (n *Node) SetValueColor(c Color)   { setPropColor(n, "set_value", [4]float32(c)) }

// SetTextValue sets the string value property (a text field's text, a
// textarea's contents).
func (n *Node) SetTextValue(s string) { setPropStr(n, "value", s) }

// Typed getters for the generic properties.
func (n *Node) TextValue() string {
	s, _ := getPropStr(n, "value")
	return s
}

func (n *Node) ColorValue() Color {
	c, _ := getPropColor(n, "color")
	return Color(c)
}

func (n *Node) HeightValue() float64 { return getPropNum(n, "height") }
func (n *Node) ScrollPos() int       { return int(getPropNum(n, "scroll")) }

// Typed property setters. They delegate to the property layer so the
// relayout/invalidate/undo rules stay exactly the C's, and give Go code
// a checked call instead of a property-name string.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// Text and identity.
func (n *Node) SetText(s string)        { SetStr(n, "text", s) }
func (n *Node) SetTitle(s string)       { SetStr(n, "title", s) }
func (n *Node) SetLabel(s string)       { SetStr(n, "label", s) }
func (n *Node) SetDescription(s string) { SetStr(n, "description", s) }
func (n *Node) SetPlaceholder(s string) { SetStr(n, "placeholder", s) }
func (n *Node) SetSuffix(s string)      { SetStr(n, "suffix", s) }
func (n *Node) SetCategory(s string)    { SetStr(n, "category", s) }
func (n *Node) SetMask(s string)        { SetStr(n, "mask", s) }
func (n *Node) SetTextAlign(a string)   { SetStr(n, "text_align", a) }

// Icons, by registry name or id.
func (n *Node) SetIconName(name string)   { SetStr(n, "icon", name) }
func (n *Node) SetIconOnName(name string) { SetStr(n, "icon_on", name) }
func (n *Node) SetIcon(id int)            { SetNum(n, "icon", float64(id)) }
func (n *Node) SetIconOn(id int)          { SetNum(n, "icon_on", float64(id)) }

// Numbers and factors.
func (n *Node) SetWeight(w float32)    { SetNum(n, "weight", float64(w)) }
func (n *Node) SetFill(on bool)        { SetNum(n, "fill", boolNum(on)) }
func (n *Node) SetFactor(f float64)    { SetNum(n, "factor", f) }
func (n *Node) SetMin(v float64)       { SetNum(n, "min", v) }
func (n *Node) SetMax(v float64)       { SetNum(n, "max", v) }
func (n *Node) SetDefault(v float64)   { SetNum(n, "default", v) }
func (n *Node) SetStep(v float64)      { SetNum(n, "step", v) }
func (n *Node) SetPrecision(p int)     { SetNum(n, "precision", float64(p)) }
func (n *Node) SetSpacing(px int)      { SetNum(n, "spacing", float64(px)) }
func (n *Node) SetPadding(px int)      { SetNum(n, "padding", float64(px)) }
func (n *Node) SetColumns(c int)       { SetNum(n, "columns", float64(c)) }
func (n *Node) SetRows(r int)          { SetNum(n, "rows", float64(r)) }
func (n *Node) SetTile(t float32)      { SetNum(n, "tile", float64(t)) }
func (n *Node) SetHeight(u float32)    { SetNum(n, "height", float64(u)) }
func (n *Node) SetSplit(f float32)     { SetNum(n, "split", float64(f)) }
func (n *Node) SetScroll(px int)       { SetNum(n, "scroll", float64(px)) }
func (n *Node) SetScrollX(px int)      { SetNum(n, "scroll_x", float64(px)) }
func (n *Node) SetCurrent(i int)       { SetNum(n, "current", float64(i)) }
func (n *Node) SetFontScale(s float32) { SetNum(n, "font_scale", float64(s)) }
func (n *Node) SetRadius(r float32)    { SetNum(n, "radius", float64(r)) }
func (n *Node) SetSelMode(m int)       { SetNum(n, "selmode", float64(m)) }
func (n *Node) SetCursor(c int)        { SetNum(n, "cursor", float64(c)) }
func (n *Node) SetAlpha(on bool)       { SetNum(n, "alpha", boolNum(on)) }

// Flags.
func (n *Node) SetVisible(on bool)       { SetNum(n, "visible", boolNum(on)) }
func (n *Node) SetEnabled(on bool)       { SetNum(n, "enabled", boolNum(on)) }
func (n *Node) SetAlign(on bool)         { SetNum(n, "align", boolNum(on)) }
func (n *Node) SetEmboss(on bool)        { SetNum(n, "emboss", boolNum(on)) }
func (n *Node) SetVertical(on bool)      { SetNum(n, "vertical", boolNum(on)) }
func (n *Node) SetIconOnly(on bool)      { SetNum(n, "icon_only", boolNum(on)) }
func (n *Node) SetCollapsed(on bool)     { SetNum(n, "collapsed", boolNum(on)) }
func (n *Node) SetInteger(on bool)       { SetNum(n, "integer", boolNum(on)) }
func (n *Node) SetPinned(on bool)        { SetNum(n, "pinned", boolNum(on)) }
func (n *Node) SetLive(on bool)          { SetNum(n, "live", boolNum(on)) }
func (n *Node) SetSquare(on bool)        { SetNum(n, "square", boolNum(on)) }
func (n *Node) SetDirectory(on bool)     { SetNum(n, "directory", boolNum(on)) }
func (n *Node) SetLine(on bool)          { SetNum(n, "line", boolNum(on)) }
func (n *Node) SetBold(on bool)          { SetNum(n, "bold", boolNum(on)) }
func (n *Node) SetEvents(on bool)        { SetNum(n, "events", boolNum(on)) }
func (n *Node) SetNoPropagate(on bool)   { SetNum(n, "nopropagate", boolNum(on)) }
func (n *Node) SetViewEvents(on bool)    { SetNum(n, "viewevents", boolNum(on)) }
func (n *Node) SetNoScrollbar(on bool)   { SetNum(n, "noscrollbar", boolNum(on)) }
func (n *Node) SetOpaque(on bool)        { SetNum(n, "opaque", boolNum(on)) }
func (n *Node) SetHTML(on bool)          { SetNum(n, "html", boolNum(on)) }
func (n *Node) SetBare(on bool)          { SetNum(n, "bare", boolNum(on)) }
func (n *Node) SetActiveDefault(on bool) { SetNum(n, "active_default", boolNum(on)) }
func (n *Node) SetSelect(on bool)        { SetNum(n, "select", boolNum(on)) }

// Lists.
func (n *Node) SetItems(v []string)     { SetStrs(n, "items", v) }
func (n *Node) SetIconNames(v []string) { SetStrs(n, "icons", v) }
func (n *Node) SetShortcuts(v []string) { SetStrs(n, "shortcuts", v) }
func (n *Node) SetHeaders(v []string)   { SetStrs(n, "headers", v) }
func (n *Node) SetGroups(v []string)    { SetStrs(n, "groups", v) }

// Colors.
func (n *Node) SetColor(c [4]float32)      { SetColor(n, "color", c) }
func (n *Node) SetBG(c [4]float32)         { SetColor(n, "bg", c) }
func (n *Node) SetTextColorF(c [4]float32) { SetColor(n, "text_color", c) }

// SetValueInitial is the C's "value" property: the first assignment also
// becomes the default, and tabs/sidetabs/sidebar keep it as the active
// tab index.
func (n *Node) SetValueInitial(v float64) { SetNum(n, "value", v) }

// Notifying value setters (the C's "set_value").
func (n *Node) SetValueString(s string)    { SetStr(n, "set_value", s) }
func (n *Node) SetValueColor(c [4]float32) { SetColor(n, "set_value", c) }

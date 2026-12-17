// Typed property setters. They delegate to the property layer so the
// relayout/invalidate/undo rules stay exactly the C's, and give Go code
// a checked call instead of a property-name string.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// SetText replaces the displayed text and requests layout.
func (n *Node) SetText(s string) {
	SetPropStr(n, "text", s)
}

// SetTitle sets the title using the same text storage as SetText.
func (n *Node) SetTitle(s string) {
	SetPropStr(n, "title", s)
}

// SetLabel changes the widget label and requests layout.
func (n *Node) SetLabel(s string) {
	SetPropStr(n, "label", s)
}

// SetDescription supplies the text shown in the widget's tooltip.
func (n *Node) SetDescription(s string) {
	SetPropStr(n, "description", s)
}

// SetPlaceholder sets the hint displayed when a field is empty.
func (n *Node) SetPlaceholder(s string) {
	SetPropStr(n, "placeholder", s)
}

// SetSuffix sets the text appended to the displayed value.
func (n *Node) SetSuffix(s string) {
	SetPropStr(n, "suffix", s)
}

// SetCategory changes the category used to group the widget.
func (n *Node) SetCategory(s string) {
	SetPropStr(n, "category", s)
}

// SetMask displays the first rune of s in place of each character; an empty string restores plain text.
func (n *Node) SetMask(s string) {
	SetPropStr(n, "mask", s)
}

// SetTextAlign accepts "center" or "right" and otherwise aligns text to the left.
func (n *Node) SetTextAlign(a string) {
	SetPropStr(n, "text_align", a)
}

// SetIconName looks up the normal icon by registry name.
func (n *Node) SetIconName(name string) {
	SetPropStr(n, "icon", name)
}

// SetIconOnName looks up the icon shown in the on state by registry name.
func (n *Node) SetIconOnName(name string) {
	SetPropStr(n, "icon_on", name)
}

// SetIcon selects the normal icon by numeric ID.
func (n *Node) SetIcon(id int) {
	SetPropNum(n, "icon", float64(id))
}

// SetIconOn selects the on-state icon by numeric ID.
func (n *Node) SetIconOn(id int) {
	n.IconOn = id
	Invalidate(n)
}

// SetWeight sets the relative share of available layout space.
func (n *Node) SetWeight(w float32) {
	SetPropNum(n, "weight", float64(w))
}

// SetFill controls whether the widget fills its allotted space.
func (n *Node) SetFill(on bool) {
	SetPropNum(n, "fill", Btof(on))
}

// SetFactor updates the widget's numeric factor.
func (n *Node) SetFactor(f float64) {
	SetPropNum(n, "factor", f)
}

// SetMin sets the lower bound for numeric input.
func (n *Node) SetMin(v float64) {
	SetPropNum(n, "min", v)
}

// SetMax sets the upper bound for numeric input.
func (n *Node) SetMax(v float64) {
	SetPropNum(n, "max", v)
}

// SetDefault sets the value restored by a reset.
func (n *Node) SetDefault(v float64) {
	SetPropNum(n, "default", v)
}

// SetStep sets the increment used for numeric adjustments.
func (n *Node) SetStep(v float64) {
	SetPropNum(n, "step", v)
}

// SetPrecision sets the number of decimal places displayed.
func (n *Node) SetPrecision(p int) {
	SetPropNum(n, "precision", float64(p))
}

// SetSpacing sets the gap between children in pixels.
func (n *Node) SetSpacing(px int) {
	SetPropNum(n, "spacing", float64(px))
}

// SetPadding sets the inset around children in pixels.
func (n *Node) SetPadding(px int) {
	SetPropNum(n, "padding", float64(px))
}

// SetColumns sets the requested column count.
func (n *Node) SetColumns(c int) {
	SetPropNum(n, "columns", float64(c))
}

// SetRows sets the requested row count.
func (n *Node) SetRows(r int) {
	SetPropNum(n, "rows", float64(r))
}

// SetTile sets the tile size for a grid view.
func (n *Node) SetTile(t float32) {
	SetPropNum(n, "tile", float64(t))
}

// SetHeight sets the requested height in widget units.
func (n *Node) SetHeight(u float32) {
	SetPropNum(n, "height", float64(u))
}

// SetSplit sets the fraction of space allocated to the first side of a split.
func (n *Node) SetSplit(f float32) {
	SetPropNum(n, "split", float64(f))
}

// SetScroll sets the vertical scroll offset in pixels.
func (n *Node) SetScroll(px int) {
	SetPropNum(n, "scroll", float64(px))
}

// SetScrollX sets the horizontal scroll offset in pixels.
func (n *Node) SetScrollX(px int) {
	SetPropNum(n, "scroll_x", float64(px))
}

// SetCurrent selects the active item by index.
func (n *Node) SetCurrent(i int) {
	SetPropNum(n, "current", float64(i))
}

// SetFontScale scales text relative to the default font size.
func (n *Node) SetFontScale(s float32) {
	SetPropNum(n, "font_scale", float64(s))
}

// SetRadius overrides the corner radius; a negative value restores the default.
func (n *Node) SetRadius(r float32) {
	SetPropNum(n, "radius", float64(r))
}

// SetSelMode sets the widget's selection policy.
func (n *Node) SetSelMode(m int) {
	SetPropNum(n, "selmode", float64(m))
}

// SetCursor overrides the hover cursor; a negative value restores the widget default.
func (n *Node) SetCursor(c int) {
	SetPropNum(n, "cursor", float64(c))
}

// SetAlpha controls whether the widget exposes the alpha channel.
func (n *Node) SetAlpha(on bool) {
	SetPropNum(n, "alpha", Btof(on))
}

// SetVisible includes or excludes the widget from layout and drawing.
func (n *Node) SetVisible(on bool) {
	SetPropNum(n, "visible", Btof(on))
}

// SetEnabled controls whether the widget accepts interaction.
func (n *Node) SetEnabled(on bool) {
	SetPropNum(n, "enabled", Btof(on))
}

// SetAlign joins adjacent controls into an aligned group.
func (n *Node) SetAlign(on bool) {
	SetPropNum(n, "align", Btof(on))
}

// SetEmboss toggles the raised or recessed control background.
func (n *Node) SetEmboss(on bool) {
	SetPropNum(n, "emboss", Btof(on))
}

// SetVertical switches between vertical and horizontal layout.
func (n *Node) SetVertical(on bool) {
	SetPropNum(n, "vertical", Btof(on))
}

// SetIconOnly hides the label while keeping the icon visible.
func (n *Node) SetIconOnly(on bool) {
	SetPropNum(n, "icon_only", Btof(on))
}

// SetCollapsed hides or reveals collapsible content.
func (n *Node) SetCollapsed(on bool) {
	SetPropNum(n, "collapsed", Btof(on))
}

// SetInteger switches numeric input to whole values.
func (n *Node) SetInteger(on bool) {
	SetPropNum(n, "integer", Btof(on))
}

// SetPinned changes the panel's pinned state.
func (n *Node) SetPinned(on bool) {
	SetPropNum(n, "pinned", Btof(on))
}

// SetLive controls whether text edits emit changes before confirmation.
func (n *Node) SetLive(on bool) {
	SetPropNum(n, "live", Btof(on))
}

// SetSquare requests a square color picker for a swatch.
func (n *Node) SetSquare(on bool) {
	SetPropNum(n, "square", Btof(on))
}

// SetDirectory marks the widget as a directory selector.
func (n *Node) SetDirectory(on bool) {
	SetPropNum(n, "directory", Btof(on))
}

// SetLine controls whether a separator draws a line or only adds space.
func (n *Node) SetLine(on bool) {
	SetPropNum(n, "line", Btof(on))
}

// SetBold toggles bold text and requests layout.
func (n *Node) SetBold(on bool) {
	SetPropNum(n, "bold", Btof(on))
}

// SetEvents enables direct input and configuration events on the node.
func (n *Node) SetEvents(on bool) {
	SetPropNum(n, "events", Btof(on))
}

// SetNoPropagate prevents child sizes from determining the frame's natural size.
func (n *Node) SetNoPropagate(on bool) {
	SetPropNum(n, "nopropagate", Btof(on))
}

// SetViewEvents requests notifications when the visible range changes.
func (n *Node) SetViewEvents(on bool) {
	SetPropNum(n, "viewevents", Btof(on))
}

// SetNoScrollbar hides the scrollbar and reclaims its layout space.
func (n *Node) SetNoScrollbar(on bool) {
	SetPropNum(n, "noscrollbar", Btof(on))
}

// SetOpaque lets the renderer skip clearing the background behind an opaque root.
func (n *Node) SetOpaque(on bool) {
	SetPropNum(n, "opaque", Btof(on))
}

// SetHTML requests browser-style interaction and appearance.
func (n *Node) SetHTML(on bool) {
	SetPropNum(n, "html", Btof(on))
}

// SetBare toggles the widget's bare appearance flag.
func (n *Node) SetBare(on bool) {
	SetPropNum(n, "bare", Btof(on))
}

// SetActiveDefault marks the widget as the default action.
func (n *Node) SetActiveDefault(on bool) {
	SetPropNum(n, "active_default", Btof(on))
}

// SetSelect toggles the selected appearance.
func (n *Node) SetSelect(on bool) {
	SetPropNum(n, "select", Btof(on))
}

// SetItems replaces the ordered list of item labels.
func (n *Node) SetItems(v []string) {
	SetPropStrs(n, "items", v)
}

// SetIconNames assigns icons by registry name in item order.
func (n *Node) SetIconNames(v []string) {
	SetPropStrs(n, "icons", v)
}

// SetShortcuts assigns shortcut labels in item order.
func (n *Node) SetShortcuts(v []string) {
	SetPropStrs(n, "shortcuts", v)
}

// SetHeaders replaces the column headings.
func (n *Node) SetHeaders(v []string) {
	SetPropStrs(n, "headers", v)
}

// SetGroups marks each side tab that starts a group with "1".
func (n *Node) SetGroups(v []string) {
	SetPropStrs(n, "groups", v)
}

// SetColor sets the widget's RGBA color.
func (n *Node) SetColor(c [4]float32) {
	SetPropColor(n, "color", c)
}

// SetBG sets the background RGBA color.
func (n *Node) SetBG(c [4]float32) {
	SetPropColor(n, "bg", c)
}

// SetTextColorF overrides the text color with RGBA components.
func (n *Node) SetTextColorF(c Color) {
	SetPropColor(n, "text_color", [4]float32(c))
}

// SetValueInitial sets the numeric value and uses the first assignment as the reset default.
func (n *Node) SetValueInitial(v float64) {
	SetPropNum(n, "value", v)
}

// SetValueString sets the string value and notifies listeners on change.
func (n *Node) SetValueString(s string) {
	SetPropStr(n, "set_value", s)
}

// SetValueColor sets the color value through the notifying property.
func (n *Node) SetValueColor(c Color) {
	SetPropColor(n, "set_value", [4]float32(c))
}

// SetTextValue replaces the text value without sending a change notification.
func (n *Node) SetTextValue(s string) {
	SetPropStr(n, "value", s)
}

// TextValue returns the string value or an empty string if unavailable.
func (n *Node) TextValue() string {
	s, _ := GetPropStr(n, "value")

	return s
}

// ColorValue returns the widget's RGBA color or zero if unavailable.
func (n *Node) ColorValue() Color {
	c, _ := GetPropColor(n, "color")

	return Color(c)
}

// HeightValue returns the requested height in widget units, not the allocated pixel height.
func (n *Node) HeightValue() float64 {
	return GetPropNum(n, "height")
}

// ScrollPos returns the vertical scroll offset in pixels.
func (n *Node) ScrollPos() int {
	return int(GetPropNum(n, "scroll"))
}

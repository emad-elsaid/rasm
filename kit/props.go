// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "unicode/utf8"

// SetText replaces the displayed text and requests layout.
func (v *Caption) SetText(s string) {
	n := v.owner
	n.Stale()
	v.Text = s
	Relayout(n)
	Invalidate(n)
}

// SetLabel changes the widget label and requests layout.
func (v *LabelText) SetLabel(s string) {
	n := v.owner
	n.Stale()
	v.Label = s
	Relayout(n)
	Invalidate(n)
}

// SetDescription supplies the text shown in the widget's tooltip.
func (n *Base) SetDescription(s string) {
	n.Stale()
	n.Desc = s
}

// SetPlaceholder sets the hint displayed when a field is empty.
func (v *FieldStyle) SetPlaceholder(s string) {
	n := v.owner
	n.Stale()
	v.Placeholder = s
	Invalidate(n)
}

// SetSuffix sets the text appended to the displayed value.
func (v *NumericRange) SetSuffix(s string) {
	n := v.owner
	n.Stale()
	v.Suffix = s
	Invalidate(n)
}

// SetMask displays the first rune of s in place of each character; an empty string restores plain text.
func (v *FieldStyle) SetMask(s string) {
	n := v.owner
	n.Stale()
	v.Mask = 0
	if s != "" {
		v.Mask, _ = utf8.DecodeRuneInString(s)
	}
	if edit := activeEdit(n); edit != nil {
		edit.Mask = v.Mask
	}
	Invalidate(n)
}

// SetTextAlign selects AlignLeft, AlignCenter or AlignRight.
func (v *Label) SetTextAlign(a int) {
	n := &v.Base
	n.Stale()
	v.Align = a
	Invalidate(n)
}

// SetIconName looks up the normal icon by registry name.
func (v *LeadingIcon) SetIconName(name string) {
	v.SetIcon(IconsLookup(name))
}

// SetIcon selects the normal icon by numeric ID.
func (v *LeadingIcon) SetIcon(id int) {
	n := v.owner
	n.Stale()
	v.Icon = id
	Relayout(n)
	Invalidate(n)
}

// SetWeight sets the relative share of available layout space.
func (n *Base) SetWeight(w float32) {
	n.Stale()
	n.Weight = w
	Relayout(n)
}

// SetFill controls whether the widget fills its allotted space.
func (n *Base) SetFill(on bool) {
	n.Stale()
	n.Fill = Btoi(on)
	Relayout(n)
}

// SetFactor updates the widget's numeric factor.
func (v *FactorValue) SetFactor(f float64) {
	n := v.owner
	n.Stale()
	v.Factor = f
	Relayout(n)
	Invalidate(n)
}

// SetMin sets the lower bound for numeric input.
func (v *ValueRange) SetMin(value float64) {
	n := v.owner
	n.Stale()
	v.Vmin = value
	v.HasMin = true
}

// SetMax sets the upper bound for numeric input.
func (v *ValueRange) SetMax(value float64) {
	n := v.owner
	n.Stale()
	v.Vmax = value
	v.HasMax = true
}

// SetDefault sets the value restored by a reset.
func (v *Scalar) SetDefault(value float64) {
	n := v.owner
	n.Stale()
	v.Defval = value
	v.defaultSet = true
}

// SetStep sets the increment used for numeric adjustments.
func (v *NumericRange) SetStep(value float64) {
	n := v.owner
	n.Stale()
	v.Step = value
}

// SetPrecision sets the number of decimal places displayed.
func (v *NumericRange) SetPrecision(p int) {
	n := v.owner
	n.Stale()
	v.Precision = p
	Invalidate(n)
}

// SetSpacing sets the gap between children in pixels.
func (v *StackLayout) SetSpacing(px int) {
	n := v.owner
	n.Stale()
	v.Spacing = px
	Relayout(n)
}

// SetPadding sets the inset around children in pixels.
func (v *StackLayout) SetPadding(px int) {
	n := v.owner
	n.Stale()
	v.Padding = px
	Relayout(n)
}

// SetColumns sets the requested column count.
func (v *Grid) SetColumns(c int) {
	n := &v.Base
	n.Stale()
	v.Columns = c
	Relayout(n)
}

// SetRows sets the requested row count.
func (v *RowCount) SetRows(r int) {
	n := v.owner
	n.Stale()
	v.Rows = r
	Relayout(n)
}

// SetHeight sets the requested height in widget units.
func (n *Base) SetHeight(u float32) {
	n.Stale()
	n.HeightUnits = u
	Relayout(n)
}

// SetScroll sets the vertical scroll offset in pixels.
func (v *VerticalScroll) SetScroll(px int) {
	n := v.owner
	n.Stale()
	v.Scroll = px
	Relayout(n)
	Invalidate(n)
}

// SetScrollX sets the horizontal scroll offset in pixels.
func (v *HorizontalScroll) SetScrollX(px int) {
	n := v.owner
	n.Stale()
	v.ScrollX = px
	Relayout(n)
	Invalidate(n)
}

// SetCurrent selects the active item by index.
func (v *Selection) SetCurrent(i int) {
	n := v.owner
	n.Stale()
	v.Current = i
	Relayout(n)
	Invalidate(n)
}

// SetFontScale scales text relative to the default font size.
func (n *Base) SetFontScale(s float32) {
	n.Stale()
	n.FontScale = s
	Relayout(n)
	Invalidate(n)
}

// SetRadius overrides the corner radius; a negative value restores the default.
func (n *Base) SetRadius(r float32) {
	n.Stale()
	n.HasRadius = r >= 0
	n.Radius = r
	Invalidate(n)
}

// SetCursor overrides the hover cursor; a negative value restores the widget default.
func (n *Base) SetCursor(c int) {
	n.Stale()
	n.CursorOverride = max(c+1, 0)
}

// SetVisible includes or excludes the widget from layout and drawing.
func (n *Base) SetVisible(on bool) {
	n.setInteractive(&n.visible, on, true)
}

// SetEnabled controls whether the widget accepts interaction.
func (n *Base) SetEnabled(on bool) {
	n.setInteractive(&n.enabled, on, false)
}

// SetAlign joins adjacent controls into an aligned group.
func (v *StackLayout) SetAlign(on bool) {
	n := v.owner
	n.updateStyle(&v.Align, on, true)
}

// SetEmboss toggles the raised or recessed control background.
func (v *Relief) SetEmboss(on bool) {
	n := v.owner
	n.updateStyle(&v.Emboss, on, false)
}

// SetCollapsed hides or reveals collapsible content.
func (v *Disclosure) SetCollapsed(on bool) {
	n := v.owner
	n.updateStyle(&v.Collapsed, on, true)
}

// SetInteger switches numeric input to whole values.
func (v *NumericRange) SetInteger(on bool) {
	n := v.owner
	n.updateStyle(&v.Integer, on, false)
}

// SetLive controls whether text edits emit changes before confirmation.
func (v *FieldStyle) SetLive(on bool) {
	n := v.owner
	n.updateStyle(&v.Live, on, false)
}

// SetLine controls whether a separator draws a line or only adds space.
func (v *Separator) SetLine(on bool) {
	n := &v.Base
	n.updateStyle(&v.Line, on, false)
}

// SetBold toggles bold text and requests layout.
func (v *Label) SetBold(on bool) {
	n := &v.Base
	n.updateStyle(&v.Bold, on, true)
}

// SetEvents enables direct input and configuration events on the node.
func (n *Base) SetEvents(on bool) {
	n.updateStyle(&n.events, on, false)
}

// SetNoPropagate prevents child sizes from determining the frame's natural size.
func (n *Frame) SetNoPropagate(on bool) {
	n.updateStyle(&n.NoPropagate, on, true)
}

// SetViewEvents requests notifications when the visible range changes.
func (n *Base) SetViewEvents(on bool) {
	n.Stale()
	if on == n.ViewEventsEnabled() {
		return
	}
	if on {
		viewWatchers++
		n.viewSeen = new([4]float32)
	} else {
		n.viewSeen = nil
	}
	n.Invalidate()
}

// SetItems replaces the ordered list of item labels.
func (v *ChoiceItems) SetItems(value []string) {
	n := v.owner
	n.Stale()
	v.Items = append([]string(nil), value...)
	if s, ok := n.Widget.(interface{ clampItems(int) }); ok {
		s.clampItems(len(value))
	}
	Relayout(n)
	Invalidate(n)
}

// SetIconNames assigns icons by registry name in item order.
func (v *IconItems) SetIconNames(value []string) {
	n := v.owner
	n.Stale()
	v.SetItemIconNames(value)
	if c, ok := n.Widget.(IconObserver); ok {
		c.IconsChanged()
	}
	Relayout(n)
	Invalidate(n)
}

// SetColor sets the widget's RGBA color.
func (v *ColorField) SetColor(c [4]float32) {
	n := v.owner
	if n.Meta.Flags&ClsUnclamped == 0 {
		for i := range c {
			c[i] = ClampF(c[i], 0, 1)
		}
	}
	v.Color = c
	Invalidate(n)
}

// SetBG sets the background RGBA color.
func (v *Background) SetBG(c [4]float32) {
	n := v.owner
	v.BG = c
	v.HasBG = c[3] > 0
	Invalidate(n)
}

// SetTextColorF overrides the text color with RGBA components.
func (v *TextTint) SetTextColorF(c Color) {
	n := v.owner
	v.ColorText = rgbaBytes(c)
	v.HasColorText = true
	Invalidate(n)
}

// SetValueInitial sets the numeric value and uses the first assignment as the reset default.
func (v *Scalar) SetValueInitial(value float64) {
	n := v.owner
	n.Stale()
	if !v.defaultSet {
		v.SetDefault(value)
	}
	v.SetValueSilent(value)
}

// SetValueString sets the string value and notifies listeners on change.
func (v *TextInput) SetValueString(s string) {
	n := v.owner
	if v.Text == s {
		return
	}
	recordUndo(n, 1)
	v.Text = s
	v.followEdit()
	n.Stale()
	Changed(n)
}

// SetValueColor clamps RGBA and notifies listeners on change.
func (v *ColorField) SetValueColor(c Color) {
	n := v.owner

	for i := range c {
		c[i] = ClampF(c[i], 0, 1)
	}
	if v.Color == c {
		return
	}
	recordUndo(n, 2)
	v.Color = c
	Changed(n)
}

// SetTextValue replaces the text value without sending a change notification.
func (v *TextInput) SetTextValue(s string) {
	n := v.owner
	n.Stale()
	v.Text = s
	v.followEdit()
	Invalidate(n)
}

// TextValue returns the string value or an empty string if unavailable.
func (v *TextInput) TextValue() string {
	return v.Text
}

// ColorValue returns the widget's RGBA color or zero if unavailable.
func (v *ColorField) ColorValue() Color {
	return v.Color
}

// HeightValue returns the requested height in widget units, not the allocated pixel height.
func (n *Base) HeightValue() float64 {
	return float64(n.HeightUnits)
}

// ScrollPos returns the vertical scroll offset in pixels.
func (v *VerticalScroll) ScrollPos() int {
	return v.Scroll
}

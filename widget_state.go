// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"math"
	"strconv"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/icons"
)

// ValueRange constrains a scalar to optional lower and upper limits.
type ValueRange struct {
	Scalar
	HasMin, HasMax bool
	Vmin, Vmax     float64
}

// NumericRange adds stepping, rounding and formatting to a bounded value.
type NumericRange struct {
	ValueRange
	Integer   bool
	Step      float64
	Precision int
	Suffix    string
}

// DisplayText returns the visible caption.
func (v *Caption) DisplayText() string {
	return v.Text
}

// SetText replaces the displayed text and requests layout.
func (v *Caption) SetText(s string) {
	n := v.owner
	n.Stale()

	v.Text = s

	Relayout(n)
	Invalidate(n)
}

// DisplayText returns the current contents of a single-line field.
func (v *TextInput) DisplayText() string {
	return v.Text
}

// SetValueString sets the string value and notifies listeners on change.
func (v *TextInput) SetValueString(s string) {
	n := v.owner
	if v.Text == s {
		return
	}

	recordUndoImpl(n, 1)

	v.Text = s
	v.followEdit()
	n.Stale()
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

func (v *TextInput) followEdit() {
	editor := nodeEditing(v.owner)
	if editor == nil {
		return
	}

	old := editor.Edit
	if old == nil || old.Text == v.Text {
		return
	}

	fresh := NewTextEdit(v.Text, false)

	fresh.Mask = old.Mask
	fresh.Caret = min(old.Caret, fresh.Len)
	fresh.Anchor = -1
	editor.Edit = fresh
}

// LabelValue returns the label beside the control.
func (v *LabelText) LabelValue() string {
	return v.Label
}

// SetLabel changes the widget label and requests layout.
func (v *LabelText) SetLabel(s string) {
	n := v.owner
	n.Stale()

	v.Label = s

	Relayout(n)
	Invalidate(n)
}

// Embossed reports whether the button draws a raised background.
func (v *Relief) Embossed() bool {
	return v.Emboss
}

// InputStyle returns the placeholder and password mask.
func (v *FieldStyle) InputStyle() (placeholder string, mask rune) {
	return v.Placeholder, v.Mask
}

// SetPlaceholder sets the hint displayed when a field is empty.
func (v *FieldStyle) SetPlaceholder(s string) {
	n := v.owner
	n.Stale()

	v.Placeholder = s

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

// SetLive controls whether text edits emit changes before confirmation.
func (v *FieldStyle) SetLive(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Live, on, false)
}

// ScalarValue returns the current numeric value.
func (v *Scalar) ScalarValue() float64 {
	return v.Value
}

// SetDefault sets the value restored by a reset.
func (v *Scalar) SetDefault(value float64) {
	n := v.owner
	n.Stale()

	v.Defval = value
	v.defaultSet = true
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

// ClampValue applies the widget's bounds and rounding rules.
func (s *Scalar) ClampValue(v float64) float64 {
	if c, ok := s.owner.Widget.(interface{ clamp(float64) float64 }); ok {
		return c.clamp(v)
	}

	return v
}

// SetValueSilent clamps and stores the value, requesting layout and redraw without notification.
func (s *Scalar) SetValueSilent(v float64) {
	n := s.owner

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	s.Value = v

	Relayout(n)
	Invalidate(n)
}

// SetValue clamps the value and requests layout and notification only on change.
func (s *Scalar) SetValue(v float64) {
	n := s.owner

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	if !s.NoUndo {
		recordUndoImpl(n, UndoNumber)
	}

	s.Value = v

	Relayout(n)
	Changed(n)
}

func (s *Scalar) clampItems(count int) {
	if int(s.Value) >= count {
		s.Value = float64(max(0, count-1))
	}
}

// Bounds reports limits, increment and which limits are active.
func (v *NumericRange) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return v.Vmin, v.Vmax, v.Step, v.HasMin, v.HasMax
}

// ActiveEdit returns the active single-line editor, if any.
func (v *Editing) ActiveEdit() *TextEdit {
	return v.Edit
}

// SelectingText reports whether a single-line edit is active.
func (v *Editing) SelectingText() bool {
	return v.Edit != nil
}

// ReverseSelection makes the fixed endpoint the moving caret.
func (v *Editing) ReverseSelection() {
	if te := v.Edit; te != nil && te.Anchor >= 0 {
		te.Anchor, te.Caret = te.Caret, te.Anchor
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (v *Editing) CollapseSelection() {
	if v.Edit != nil {
		v.Edit.Anchor = -1
	}
}

// HoveredIndex returns the hovered item or -1.
func (v *HoverIndex) HoveredIndex() int {
	return v.Hot
}

// IsCollapsed reports whether content is folded.
func (v *Disclosure) IsCollapsed() bool {
	return v.Collapsed
}

// SetCollapsed hides or reveals collapsible content.
func (v *Disclosure) SetCollapsed(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Collapsed, on, true)
}

// StackState shares layout settings with row and column algorithms.
func (v *StackLayout) StackState() *StackLayout {
	return v
}

// SelectedIndex returns the active page index.
func (v *Selection) SelectedIndex() int {
	return v.Current
}

// SetCurrent selects the active item by index.
func (v *Selection) SetCurrent(i int) {
	n := v.owner
	n.Stale()

	v.Current = i

	Relayout(n)
	Invalidate(n)
}

// FactorAmount returns the size factor.
func (v *FactorValue) FactorAmount() float64 {
	return v.Factor
}

// SetFactor updates the widget's numeric factor.
func (v *FactorValue) SetFactor(f float64) {
	n := v.owner
	n.Stale()

	v.Factor = f

	Relayout(n)
	Invalidate(n)
}

// BackgroundColor returns the background fill.
func (v *Background) BackgroundColor() [4]float32 {
	return v.BG
}

// SetBG sets the background RGBA color.
func (v *Background) SetBG(c [4]float32) {
	n := v.owner

	v.BG = c
	v.HasBG = c[3] > 0

	Invalidate(n)
}

// FormatNumber formats a value using the field's integer and precision settings.
func (r *NumericRange) FormatNumber(v float64) string {
	if r.Integer {
		return strconv.Itoa(int(math.Floor(v + 0.5)))
	}

	prec := r.Precision
	if prec <= 6 {
		prec = core.CalcFloatPrecision(prec, v)
	}

	return strconv.FormatFloat(v, 'f', prec, 64)
}

// SetSuffix sets the text appended to the displayed value.
func (v *NumericRange) SetSuffix(s string) {
	n := v.owner
	n.Stale()

	v.Suffix = s

	Invalidate(n)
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

// SetInteger switches numeric input to whole values.
func (v *NumericRange) SetInteger(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Integer, on, false)
}

func (r *NumericRange) attachTo(n *Base) {
	r.owner = n
	r.Precision = cmp.Or(r.Precision, 3)
	r.Step = cmp.Or(r.Step, 0.1)
	r.Vmax = cmp.Or(r.Vmax, 1)
}

func (r *NumericRange) clamp(v float64) float64 {
	v = r.ValueRange.clamp(v)
	if r.Integer {
		v = math.Floor(v + 0.5)
	}

	return v
}

// ChoiceItems stores ordered item labels.
type ChoiceItems struct {
	component
	Items []string
}

// FieldStyle holds the presentation and password mask of a text input.
type FieldStyle struct {
	Live bool
	component
	Placeholder string
	Mask        rune
}

// VerticalScroll stores the vertical position in the widget's own units.
type VerticalScroll struct {
	component
	Scroll int
}

// HorizontalScroll stores a horizontal offset in pixels.
type HorizontalScroll struct {
	component
	ScrollX int
}

// FactorValue supplies the factor property for separators, scrollbars and progress bars.
type FactorValue struct {
	component
	Factor float64
}

// Caption stores displayed text on non-editable widgets.
type Caption struct {
	component
	Text string
}

// LabelText supplies a label beside a control's value.
type LabelText struct {
	component
	Label string
}

// LeadingIcon draws an icon alongside text.
type LeadingIcon struct {
	component
	Icon icons.Icon
}

// Relief controls the raised background on buttons and toggles.
type Relief struct {
	component
	Emboss bool
}

// TextTint overrides the theme's foreground color.
type TextTint struct {
	component
	ColorText    [4]uint8
	HasColorText bool
}

// ChangeHook runs composite wiring before dispatching a value change.
type ChangeHook struct{ OnChange func() }

func (c *ChangeHook) beforeChange() {
	if c.OnChange != nil {
		c.OnChange()
	}
}

// Scalar tracks a numeric or boolean value and its reset target.
type Scalar struct {
	ChangeHook
	NoUndo     bool // The owner manages its own edit history.
	defaultSet bool
	component
	Value, Defval float64
}

// TextInput stores an editable single-line text value.
type TextInput struct {
	ChangeHook
	Text string
	component
}

// ColorField owns a selectable color or vector.
type ColorField struct {
	ChangeHook
	component
	Color [4]float32
}

// StackLayout controls child gaps and container insets.
type StackLayout struct {
	Align bool
	component
	Spacing, Padding int
}

// RowCount sizes a viewport in rows.
type RowCount struct {
	component
	Rows int
}

// Selection tracks the active page of a tab or sidebar.
type Selection struct {
	component
	Current int
}

// Disclosure controls whether a panel or graph node shows its contents.
type Disclosure struct {
	Collapsed bool
	component
}

// Background supplies an optional fill behind a widget's content.
type Background struct {
	HasBG bool
	component
	BG [4]float32
}

// Editing holds the live single-line editor for a field or a row rename.
type Editing struct{ Edit *TextEdit }

// HoverIndex records the hovered sub-item, with -1 meaning none.
type HoverIndex struct{ Hot int }

// Component is a reusable widget part initialized by its owning constructor.
type Component interface{ attachTo(*Base) }

type component struct{ owner *Base }

// OwnerBase returns the widget base bound by InitBase.
func (c *component) OwnerBase() *Base {
	return c.owner
}

func (c *component) attachTo(n *Base) {
	c.owner = n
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

// SetValueColor clamps RGBA and notifies listeners on change.
func (v *ColorField) SetValueColor(c Color) {
	n := v.owner

	for i := range c {
		c[i] = ClampF(c[i], 0, 1)
	}

	if v.Color == c {
		return
	}

	recordUndoImpl(n, 2)

	v.Color = c

	Changed(n)
}

// ColorValue returns the widget's RGBA color or zero if unavailable.
func (v *ColorField) ColorValue() Color {
	return v.Color
}

func (v *ColorField) attachTo(n *Base) {
	v.owner = n
	if v.Color == [4]float32{} {
		v.Color[3] = 1
	}
}

// Gap returns the gap in pixels, using theme spacing unless overridden.
func (s *StackLayout) Gap(row bool) int {
	if s.Align {
		return 0
	}

	if s.Spacing >= 0 {
		return s.Spacing
	}

	rd := RendererOf(s.owner)
	if row || s.owner.Has(CapSplit) {
		return rd.SpaceX()
	}

	return rd.SpaceY()
}

// JoinCorners rounds only the exposed ends of an aligned stack.
func (s *StackLayout) JoinCorners(i, count, first, last int) int {
	if !s.Align || count == 1 {
		return s.owner.Corners
	}

	c := 0
	if i == 0 {
		c |= first
	}

	if i == count-1 {
		c |= last
	}

	return c & s.owner.Corners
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

// SetAlign joins adjacent controls into an aligned group.
func (v *StackLayout) SetAlign(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Align, on, true)
}

func (v *StackLayout) attachTo(n *Base) {
	v.owner = n
	v.Spacing = cmp.Or(v.Spacing, -1)
}

// SetRows sets the requested row count.
func (v *RowCount) SetRows(r int) {
	n := v.owner
	n.Stale()

	v.Rows = r

	Relayout(n)
}

func (v *RowCount) attachTo(n *Base) {
	v.owner = n
	v.Rows = cmp.Or(v.Rows, 5)
}

// SetEmboss toggles the raised or recessed control background.
func (v *Relief) SetEmboss(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Emboss, on, false)
}

func (v *Relief) attachTo(n *Base) {
	v.owner = n
	v.Emboss = true
}

func (v *HoverIndex) attachTo(_ *Base) {
	v.Hot = cmp.Or(v.Hot, -1)
}

func (v *Editing) editingState() *Editing {
	return v
}

func collapsed(n *Base) bool {
	c, ok := n.owner().(interface{ IsCollapsed() bool })

	return ok && c.IsCollapsed()
}

func htmlMode(n *Base) bool {
	c, ok := n.owner().(interface{ HTMLMode() bool })

	return ok && c.HTMLMode()
}

func activeEdit(n *Base) *TextEdit {
	if c, ok := n.owner().(interface{ ActiveEdit() *TextEdit }); ok {
		return c.ActiveEdit()
	}

	return nil
}

func nodeEditing(n *Base) *Editing {
	if c, ok := n.owner().(interface{ editingState() *Editing }); ok {
		return c.editingState()
	}

	return nil
}

func clearEdit(n *Base) {
	if editor := nodeEditing(n); editor != nil {
		editor.Edit = nil
	}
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

// ItemText returns the item at index i or an empty string outside the list.
func (n *ChoiceItems) ItemText(i int) string {
	if n == nil {
		return ""
	}

	items := n.Items
	if i >= 0 && i < len(items) {
		return items[i]
	}

	return ""
}

// ItemIcon asks the widget for an item's icon or returns the zero icon without a provider.
func (n *ChoiceItems) ItemIcon(i int) icons.Icon {
	if n != nil {
		if w, ok := n.owner.Widget.(ItemIconProvider); ok {
			return w.ItemIconAt(i)
		}
	}

	return icons.Icon{}
}

// SetScrollX sets the horizontal scroll offset in pixels.
func (v *HorizontalScroll) SetScrollX(px int) {
	n := v.owner
	n.Stale()

	v.ScrollX = px

	Relayout(n)
	Invalidate(n)
}

// SetIcon selects the normal icon for the widget.
func (v *LeadingIcon) SetIcon(id icons.Icon) {
	n := v.owner
	n.Stale()

	v.Icon = id

	Relayout(n)
	Invalidate(n)
}

// SetTextColorF overrides the text color with RGBA components.
func (v *TextTint) SetTextColorF(c Color) {
	n := v.owner

	v.ColorText = rgbaBytes(c)
	v.HasColorText = true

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

func (r *ValueRange) clamp(v float64) float64 {
	if r.HasMin && v < r.Vmin {
		v = r.Vmin
	}

	if r.HasMax && v > r.Vmax {
		v = r.Vmax
	}

	return v
}

// SetScroll sets the vertical scroll offset in pixels.
func (v *VerticalScroll) SetScroll(px int) {
	n := v.owner
	n.Stale()

	v.Scroll = px

	Relayout(n)
	Invalidate(n)
}

// ScrollPos returns the vertical scroll offset in pixels.
func (v *VerticalScroll) ScrollPos() int {
	return v.Scroll
}

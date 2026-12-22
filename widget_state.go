// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"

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

// DisplayText returns the current contents of a single-line field.
func (v *TextInput) DisplayText() string {
	return v.Text
}

// LabelValue returns the label beside the control.
func (v *LabelText) LabelValue() string {
	return v.Label
}

// Embossed reports whether the button draws a raised background.
func (v *Relief) Embossed() bool {
	return v.Emboss
}

// InputStyle returns the placeholder and password mask.
func (v *FieldStyle) InputStyle() (placeholder string, mask rune) {
	return v.Placeholder, v.Mask
}

// ScalarValue returns the current numeric value.
func (v *Scalar) ScalarValue() float64 {
	return v.Value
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

// StackState shares layout settings with row and column algorithms.
func (v *StackLayout) StackState() *StackLayout {
	return v
}

// SelectedIndex returns the active page index.
func (v *Selection) SelectedIndex() int {
	return v.Current
}

// FactorAmount returns the size factor.
func (v *FactorValue) FactorAmount() float64 {
	return v.Factor
}

// BackgroundColor returns the background fill.
func (v *Background) BackgroundColor() [4]float32 {
	return v.BG
}

func (r *NumericRange) attachTo(n *Base) {
	r.owner = n
	r.Precision = cmp.Or(r.Precision, 3)
	r.Step = cmp.Or(r.Step, 0.1)
	r.Vmax = cmp.Or(r.Vmax, 1)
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

func (v *ColorField) attachTo(n *Base) {
	v.owner = n
	if v.Color == [4]float32{} {
		v.Color[3] = 1
	}
}

func (v *StackLayout) attachTo(n *Base) {
	v.owner = n
	v.Spacing = cmp.Or(v.Spacing, -1)
}

func (v *RowCount) attachTo(n *Base) {
	v.owner = n
	v.Rows = cmp.Or(v.Rows, 5)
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

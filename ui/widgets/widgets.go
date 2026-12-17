// Leaf components: labels, separators, progress, buttons, booleans,
// numbers, text, choices, colors, meters, scrollbars and canvases.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	core "github.com/emad-elsaid/bui-go/ui/core"

	exprcore "github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// EvalNumber is the upstream eval_number: Blender-style number
// input such as "2*pi", "1/3 + 2^2" or "sqrt(2)". It reports false when
// the text is not an expression or its result is not finite.
func EvalNumber(text string) (float64, bool) {
	e, err := exprcore.ParseExpr(text, nil)
	if err != nil {
		return 0, false
	}
	v, status := e.Eval(nil)
	if status != exprcore.EvalSuccess || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}

	return v, true
}

// LabelOpts is Label.
type LabelOpts struct {
	core.Opts
	Icon  string
	Align core.Align
	Color *core.Color
	Bold  bool
}

// Label is static text, optionally with an icon.
func Label(text string, options ...LabelOpts) *kit.Node {
	o := core.OneOption(options)
	n := kit.NewLabel().BaseWidget()
	o.Apply(n)
	n.SetText(text)
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Align != "" && o.Align != core.AlignLeft {
		n.SetTextAlign(string(o.Align))
	}
	if o.Color != nil {
		c := [4]float32(*o.Color)
		n.SetTextColorF(c)
	}
	if o.Bold {
		n.SetBold(true)
	}

	return n
}

// SeparatorOpts is Separator.
type SeparatorOpts struct {
	core.Opts
	Factor *float64 // widget units; nil keeps 0.5
	Line   bool
}

// Separator is vertical space, optionally with a line.
func Separator(options ...SeparatorOpts) *kit.Node {
	o := core.OneOption(options)
	n := kit.NewSeparator().BaseWidget()
	o.Apply(n)
	if o.Factor != nil {
		n.SetFactor(*o.Factor)
	}
	if o.Line {
		n.SetLine(true)
	}

	return n
}

// Spacer is empty space that takes its weight share of a row.
func Spacer(options ...core.Opts) *kit.Node {
	o := core.OneOption(options)
	n := kit.NewSeparator().BaseWidget()
	o.Apply(n)
	n.SetFactor(1)

	return n
}

// ProgressOpts is Progress.
type ProgressOpts struct {
	core.Opts
	Text string
}

// Progress is a progress bar; value is clamped to 0..1 by the kit's
// drawing, as upstream.
func Progress(value float64, options ...ProgressOpts) *kit.Node {
	o := core.OneOption(options)
	n := meter.NewProgress().BaseWidget()
	o.Apply(n)
	n.SetFactor(value)
	if o.Text != "" {
		n.SetText(o.Text)
	}

	return n
}

// ButtonOpts is Button.
type ButtonOpts struct {
	core.Opts
	Icon    string
	Flat    bool // no emboss
	OnClick func()
}

// Button is an operator button; OnClick runs when it is released over.
func Button(text string, options ...ButtonOpts) *kit.Node {
	o := core.OneOption(options)
	n := controls.NewButton().BaseWidget()
	o.Apply(n)
	n.SetText(text)
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Flat {
		n.SetEmboss(false)
	}
	emitClick(n, o.OnClick)

	return n
}

// IconButtonOpts is IconButton.
type IconButtonOpts struct {
	core.Opts
	Emboss  bool // the upstream default is flat
	OnClick func()
}

// IconButton is an icon-only button, flat unless Emboss.
func IconButton(icon string, options ...IconButtonOpts) *kit.Node {
	o := core.OneOption(options)
	n := controls.NewButton().BaseWidget()
	o.Apply(n)
	if icon != "" {
		n.SetIconName(icon)
	}
	if !o.Emboss {
		n.SetEmboss(false)
	}
	emitClick(n, o.OnClick)

	return n
}

// CheckOpts is Checkbox, Toggle and Decorator.
type CheckOpts struct {
	core.Opts
	Icon     string // Toggle
	IconOn   string // Toggle's icon while on
	Flat     bool   // Toggle without emboss
	Default  *bool  // reset value; nil uses value
	OnChange func(value bool)
}

// Checkbox is an option box.
func Checkbox(label string, value bool, options ...CheckOpts) *kit.Node {
	o := core.OneOption(options)

	return boolNode(controls.NewCheckbox, label, value, o)
}

// Toggle is a button that stays pressed.
func Toggle(label string, value bool, options ...CheckOpts) *kit.Node {
	o := core.OneOption(options)

	return boolNode(controls.NewToggle, label, value, o)
}

// Decorator is Blender's keyframe dot.
func Decorator(value bool, options ...CheckOpts) *kit.Node {
	o := core.OneOption(options)

	return boolNode(controls.NewDecorator, "", value, o)
}

func boolNode[T kit.Widget](typ func() T, label string, value bool, o CheckOpts) *kit.Node {
	n := typ().BaseWidget()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.IconOn != "" {
		n.SetIconOnName(o.IconOn)
	}
	if o.Flat {
		n.SetEmboss(false)
	}
	n.SetValueInitial(core.OnOff(value))
	def := value
	if o.Default != nil {
		def = *o.Default
	}
	n.SetDefault(core.OnOff(def))
	if o.OnChange != nil {
		cb := o.OnChange
		core.On(n, core.Handlers{Change: func(n *kit.Node) { cb(n.Value != 0) }})
	}

	return n
}

// NumberOpts is NumberField and NumberSlider.
type NumberOpts struct {
	core.Opts
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64
	Suffix    string
	OnChange  func(value float64)
}

// NumberField is Blender's scrubbable number field.
func NumberField(label string, value float64, options ...NumberOpts) *kit.Node {
	o := core.OneOption(options)

	return numberNode(number.NewNumber, label, value, o)
}

// Int is NumberField for a Go int: the field starts integer (step 1,
// precision 0), as upstream infers from an int value.
func Int(label string, value int, options ...NumberOpts) *kit.Node {
	o := core.OneOption(options)
	o.Integer = true

	return NumberField(label, float64(value), o)
}

// Num is NumberField for an int or a float64: an int value starts an
// integer field, as upstream infers from an int value.
func Num[T int | float64](label string, value T, options ...NumberOpts) *kit.Node {
	o := core.OneOption(options)
	if _, ok := any(value).(int); ok {
		o.Integer = true
	}

	return NumberField(label, float64(value), o)
}

// NumberSlider is a number field that fills with its value.
func NumberSlider(label string, value float64, options ...NumberOpts) *kit.Node {
	o := core.OneOption(options)
	lo, hi := 0.0, 1.0
	if o.Min != nil {
		lo = *o.Min
	}
	if o.Max != nil {
		hi = *o.Max
	}
	o.Min, o.Max = &lo, &hi

	return numberNode(number.NewSlider, label, value, o)
}

func numberNode[T kit.Widget](typ func() T, label string, value float64, o NumberOpts) *kit.Node {
	n := typ().BaseWidget()
	o.Apply(n)
	if o.Integer {
		n.SetInteger(true)
	}
	if o.Min != nil {
		n.SetMin(*o.Min)
	}
	if o.Max != nil {
		n.SetMax(*o.Max)
	}
	step := 0.1
	if o.Integer {
		step = 1
	}
	if o.Step != nil {
		step = *o.Step
	}
	n.SetStep(step)
	precision := 3
	if o.Integer {
		precision = 0
	}
	if o.Precision != nil {
		precision = *o.Precision
	}
	n.SetPrecision(precision)
	if o.Suffix != "" {
		n.SetSuffix(o.Suffix)
	}
	if label != "" {
		n.SetLabel(label)
	}
	n.SetValueInitial(value)
	def := value
	if o.Default != nil {
		def = *o.Default
	}
	n.SetDefault(def)
	if o.OnChange != nil {
		cb := o.OnChange
		core.On(n, core.Handlers{Change: func(n *kit.Node) { cb(n.Value) }})
	}

	return n
}

// TextOpts is TextField, SearchField and HotkeyField.
type TextOpts struct {
	core.Opts
	Placeholder string
	Icon        string
	Live        bool
	OnChange    func(value string)
}

// TextField is a single-line text field.
func TextField(label, value string, options ...TextOpts) *kit.Node {
	o := core.OneOption(options)

	return textNode(func() *kit.Node { return text.NewText().BaseWidget() }, label, value, o)
}

// SearchField is Blender's search box.
func SearchField(value string, options ...TextOpts) *kit.Node {
	o := core.OneOption(options)
	n := textNode(func() *kit.Node { return text.NewSearch().BaseWidget() }, "", value, o)
	if o.Placeholder == "" { // the kit search box defaults to "Search"
		n.SetPlaceholder("")
	}

	return n
}

// HotkeyCapturing is upstream's HotkeyField.capturing.
func HotkeyCapturing(n *kit.Node) bool {
	return n != nil && n.DragMode == 99
}

// HotkeyField is a key binding captured by a click then a combination.
func HotkeyField(label, value string, options ...TextOpts) *kit.Node {
	o := core.OneOption(options)

	return textNode(func() *kit.Node { return text.NewHotkey().BaseWidget() }, label, value, o)
}

func textNode(typ func() *kit.Node, label, value string, o TextOpts) *kit.Node {
	n := typ()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Placeholder != "" {
		n.SetPlaceholder(o.Placeholder)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Live {
		n.SetLive(true)
	}
	n.SetTextValue(value)
	if o.OnChange != nil {
		cb := o.OnChange
		core.On(n, core.Handlers{Change: func(n *kit.Node) {
			s := n.TextValue()
			cb(s)
		}})
	}

	return n
}

// TextAreaOpts is TextArea.
type TextAreaOpts struct {
	core.Opts
	Rows     int // natural height in lines; 0 keeps the kit's 8
	OnChange func(value string)
}

// TextArea is multi-line text.
func TextArea(value string, options ...TextAreaOpts) *kit.Node {
	o := core.OneOption(options)
	n := text.NewTextarea().BaseWidget()
	o.Apply(n)
	if o.Rows > 0 {
		n.SetRows(o.Rows)
	}
	n.SetTextValue(value)
	if o.OnChange != nil {
		cb := o.OnChange
		core.On(n, core.Handlers{Change: func(n *kit.Node) {
			s := n.TextValue()
			cb(s)
		}})
	}

	return n
}

// ChoiceOpts is Dropdown and EnumRow.
type ChoiceOpts struct {
	core.Opts
	Icons    []string // parallel to the items; "" leaves an item iconless
	OnChange func(value string)
}

// DropdownOpts is Dropdown.
type DropdownOpts struct {
	ChoiceOpts
	IconOnly bool
}

// Dropdown is an enum menu button; value is the selected item text.
func Dropdown(label string, items []string, value string, options ...DropdownOpts) *kit.Node {
	o := core.OneOption(options)
	n := choiceNode(func() *kit.Node { return menus.NewDropdown().BaseWidget() }, label, items, value, o.ChoiceOpts)
	if o.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

// EnumOpts is EnumRow.
type EnumOpts struct {
	ChoiceOpts
	Vertical bool
	IconOnly bool
}

// EnumRow is an expanded enum: joined radio buttons.
func EnumRow(label string, items []string, value string, options ...EnumOpts) *kit.Node {
	o := core.OneOption(options)
	n := choiceNode(func() *kit.Node { return menus.NewEnum().BaseWidget() }, label, items, value, o.ChoiceOpts)
	if o.Vertical {
		n.SetVertical(true)
	}
	if o.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

func choiceNode(typ func() *kit.Node, label string, items []string, value string, o ChoiceOpts) *kit.Node {
	n := typ()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	n.SetItems(items)
	if len(o.Icons) > 0 {
		n.SetIconNames(o.Icons)
	}
	if value == "" {
		n.SetValueInitial(-1)
	} else {
		for i, it := range items {
			if it == value {
				n.SetValueInitial(float64(i))
				break
			}
		}
	}
	n.SetDefault(n.Value)
	if o.OnChange != nil {
		cb := o.OnChange
		core.On(n, core.Handlers{Change: func(n *kit.Node) {
			i := int(n.Value)
			if i >= 0 && i < len(n.Items.V) {
				cb(n.Items.V[i])
			} else {
				cb("")
			}
		}})
	}

	return n
}

// SwatchOpts is ColorSwatch.
type SwatchOpts struct {
	core.Opts
	Picker   string // "circle" (default) or "square"
	NoAlpha  bool
	OnChange func(value core.Color)
}

// ColorSwatch is an RGBA color field; a click opens the color picker.
func ColorSwatch(label string, value core.Color, options ...SwatchOpts) *kit.Node {
	o := core.OneOption(options)
	// Upstream's default is white when the argument is omitted; Go always
	// takes the value, so a transparent black stays transparent.
	n := colorpicker.NewSwatch().BaseWidget()
	o.Apply(n)
	if label != "" {
		n.SetLabel(label)
	}
	if o.Picker == "square" {
		n.SetSquare(true)
	}
	if o.NoAlpha {
		n.SetAlpha(false)
	}
	n.SetColor([4]float32(value))
	if o.OnChange != nil {
		cb := o.OnChange
		core.On(n, core.Handlers{Change: func(n *kit.Node) {
			c := n.ColorValue()
			cb(core.Color(c))
		}})
	}

	return n
}

// MeterOpts is Meter.
type MeterOpts struct {
	core.Opts
	Min, Max           *float64
	Low, High, Optimum *float64
}

// Meter is a progress bar with HTML's low/high/optimum gauge.
func Meter(value float64, options ...MeterOpts) *kit.Node {
	o := core.OneOption(options)
	n := meter.NewMeter().BaseWidget()
	o.Apply(n)
	if o.Min != nil {
		n.SetMin(*o.Min)
	}
	if o.Max != nil {
		n.SetMax(*o.Max)
	}
	if o.Low != nil {
		meter.MeterSetLow(n, *o.Low)
	}
	if o.High != nil {
		meter.MeterSetHigh(n, *o.High)
	}
	if o.Optimum != nil {
		meter.MeterSetOptimum(n, *o.Optimum)
	}
	n.SetValueInitial(value)

	return n
}

// ScrollbarOpts is Scrollbar.
type ScrollbarOpts struct {
	core.Opts
	Horizontal  bool
	First, Last float64 // Tk's first/last fractions, 0 leaves the kit default
}

// Scrollbar is the stand-alone Tk-style scrollbar.
func Scrollbar(options ...ScrollbarOpts) *kit.Node {
	o := core.OneOption(options)
	n := kit.NewScrollbar().BaseWidget()
	o.Apply(n)
	if o.Horizontal {
		n.SetVertical(false)
	}
	if o.First != 0 {
		meter.MeterSetFirst(n, o.First)
	}
	if o.Last != 0 {
		meter.MeterSetLast(n, o.Last)
	}

	return n
}

// Canvas is the kit's display-list canvas; use kit.CanvasAddItem to fill
// it.
func Canvas(options ...core.Opts) *kit.Node {
	o := core.OneOption(options)
	n := kit.NewCanvas().BaseWidget()
	o.Apply(n)

	return n
}

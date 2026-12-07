// Leaf components: labels, separators, progress, buttons, booleans,
// numbers, text, choices, colors, meters, scrollbars and canvases.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"math"

	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

// EvalNumber is the Python binding's eval_number: Blender-style number
// input such as "2*pi", "1/3 + 2^2" or "sqrt(2)". It reports false when
// the text is not an expression or its result is not finite.
func EvalNumber(text string) (float64, bool) {
	e := core.ParseExpr(text, nil)
	if !e.IsValid() {
		return 0, false
	}
	v, status := e.Eval(nil)
	if status != core.EvalSuccess || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}
	return v, true
}

// LabelOpts is Label.
type LabelOpts struct {
	Opts
	Icon  string
	Align Align
	Color *Color
	Bold  bool
}

// Label is static text, optionally with an icon.
func Label(text string, o LabelOpts) *kit.Node {
	n := kit.NewNode("label")
	o.Opts.apply(n)
	kit.SetStr(n, "text", text)
	if o.Icon != "" {
		kit.SetStr(n, "icon", o.Icon)
	}
	if o.Align != "" && o.Align != AlignLeft {
		kit.SetStr(n, "text_align", string(o.Align))
	}
	if o.Color != nil {
		c := [4]float32(*o.Color)
		kit.SetColor(n, "text_color", c)
	}
	if o.Bold {
		kit.SetNum(n, "bold", 1)
	}
	return n
}

// SeparatorOpts is Separator.
type SeparatorOpts struct {
	Opts
	Factor *float64 // widget units; nil keeps 0.5
	Line   bool
}

// Separator is vertical space, optionally with a line.
func Separator(o SeparatorOpts) *kit.Node {
	n := kit.NewNode("separator")
	o.Opts.apply(n)
	if o.Factor != nil {
		kit.SetNum(n, "factor", *o.Factor)
	}
	if o.Line {
		kit.SetNum(n, "line", 1)
	}
	return n
}

// Spacer is empty space that takes its weight share of a row.
func Spacer(o Opts) *kit.Node {
	n := kit.NewNode("separator")
	o.apply(n)
	kit.SetNum(n, "factor", 1)
	return n
}

// ProgressOpts is Progress.
type ProgressOpts struct {
	Opts
	Text string
}

// Progress is a progress bar; value is clamped to 0..1 by the kit's
// drawing, as upstream.
func Progress(value float64, o ProgressOpts) *kit.Node {
	n := kit.NewNode("progress")
	o.Opts.apply(n)
	kit.SetNum(n, "factor", value)
	if o.Text != "" {
		kit.SetStr(n, "text", o.Text)
	}
	return n
}

// ButtonOpts is Button.
type ButtonOpts struct {
	Opts
	Icon    string
	Flat    bool // no emboss
	OnClick func()
}

// Button is an operator button; OnClick runs when it is released over.
func Button(text string, o ButtonOpts) *kit.Node {
	n := kit.NewNode("button")
	o.Opts.apply(n)
	kit.SetStr(n, "text", text)
	if o.Icon != "" {
		kit.SetStr(n, "icon", o.Icon)
	}
	if o.Flat {
		kit.SetNum(n, "emboss", 0)
	}
	emitClick(n, o.OnClick)
	return n
}

// IconButtonOpts is IconButton.
type IconButtonOpts struct {
	Opts
	Emboss  bool // the Python default is flat
	OnClick func()
}

// IconButton is an icon-only button, flat unless Emboss.
func IconButton(icon string, o IconButtonOpts) *kit.Node {
	n := kit.NewNode("button")
	o.Opts.apply(n)
	if icon != "" {
		kit.SetStr(n, "icon", icon)
	}
	if !o.Emboss {
		kit.SetNum(n, "emboss", 0)
	}
	emitClick(n, o.OnClick)
	return n
}

// CheckOpts is Checkbox, Toggle and Decorator.
type CheckOpts struct {
	Opts
	Icon     string // Toggle
	IconOn   string // Toggle's icon while on
	Flat     bool   // Toggle without emboss
	Default  *bool  // reset value; nil uses value
	OnChange func(value bool)
}

// Checkbox is an option box.
func Checkbox(label string, value bool, o CheckOpts) *kit.Node {
	return boolNode("checkbox", label, value, o)
}

// Toggle is a button that stays pressed.
func Toggle(label string, value bool, o CheckOpts) *kit.Node {
	return boolNode("toggle", label, value, o)
}

// Decorator is Blender's keyframe dot.
func Decorator(value bool, o CheckOpts) *kit.Node {
	return boolNode("decorator", "", value, o)
}

func boolNode(typ, label string, value bool, o CheckOpts) *kit.Node {
	n := kit.NewNode(typ)
	o.Opts.apply(n)
	if label != "" {
		kit.SetStr(n, "label", label)
	}
	if o.Icon != "" {
		kit.SetStr(n, "icon", o.Icon)
	}
	if o.IconOn != "" {
		kit.SetStr(n, "icon_on", o.IconOn)
	}
	if o.Flat {
		kit.SetNum(n, "emboss", 0)
	}
	kit.SetNum(n, "value", onOff(value))
	def := value
	if o.Default != nil {
		def = *o.Default
	}
	kit.SetNum(n, "default", onOff(def))
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) { cb(n.Value != 0) }})
	}
	return n
}

// NumberOpts is NumberField and NumberSlider.
type NumberOpts struct {
	Opts
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64
	Suffix    string
	OnChange  func(value float64)
}

// NumberField is Blender's scrubbable number field.
func NumberField(label string, value float64, o NumberOpts) *kit.Node {
	return numberNode("number", label, value, o)
}

// Int is NumberField for a Go int: the field starts integer (step 1,
// precision 0), the Python binding's inference from isinstance(value, int).
func Int(label string, value int, o NumberOpts) *kit.Node {
	o.Integer = true
	return NumberField(label, float64(value), o)
}

// Num is NumberField for an int or a float64: an int value starts an
// integer field, as Python's isinstance(value, int) inference does.
func Num[T int | float64](label string, value T, o NumberOpts) *kit.Node {
	if _, ok := any(value).(int); ok {
		o.Integer = true
	}
	return NumberField(label, float64(value), o)
}

// NumberSlider is a number field that fills with its value.
func NumberSlider(label string, value float64, o NumberOpts) *kit.Node {
	lo, hi := 0.0, 1.0
	if o.Min != nil {
		lo = *o.Min
	}
	if o.Max != nil {
		hi = *o.Max
	}
	o.Min, o.Max = &lo, &hi
	return numberNode("slider", label, value, o)
}

func numberNode(typ, label string, value float64, o NumberOpts) *kit.Node {
	n := kit.NewNode(typ)
	o.Opts.apply(n)
	if o.Integer {
		kit.SetNum(n, "integer", 1)
	}
	if o.Min != nil {
		kit.SetNum(n, "min", *o.Min)
	}
	if o.Max != nil {
		kit.SetNum(n, "max", *o.Max)
	}
	step := 0.1
	if o.Integer {
		step = 1
	}
	if o.Step != nil {
		step = *o.Step
	}
	kit.SetNum(n, "step", step)
	precision := 3
	if o.Integer {
		precision = 0
	}
	if o.Precision != nil {
		precision = *o.Precision
	}
	kit.SetNum(n, "precision", float64(precision))
	if o.Suffix != "" {
		kit.SetStr(n, "suffix", o.Suffix)
	}
	if label != "" {
		kit.SetStr(n, "label", label)
	}
	kit.SetNum(n, "value", value)
	def := value
	if o.Default != nil {
		def = *o.Default
	}
	kit.SetNum(n, "default", def)
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) { cb(n.Value) }})
	}
	return n
}

// TextOpts is TextField, SearchField and HotkeyField.
type TextOpts struct {
	Opts
	Placeholder string
	Icon        string
	Live        bool
	OnChange    func(value string)
}

// TextField is a single-line text field.
func TextField(label, value string, o TextOpts) *kit.Node {
	return textNode("text", label, value, o)
}

// SearchField is Blender's search box.
func SearchField(value string, o TextOpts) *kit.Node {
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	return textNode("search", "", value, o)
}

// HotkeyCapturing is Python's HotkeyField.capturing.
func HotkeyCapturing(n *kit.Node) bool { return n != nil && n.DragMode == 99 }

// HotkeyField is a key binding captured by a click then a combination.
func HotkeyField(label, value string, o TextOpts) *kit.Node {
	return textNode("hotkey", label, value, o)
}

func textNode(typ, label, value string, o TextOpts) *kit.Node {
	n := kit.NewNode(typ)
	o.Opts.apply(n)
	if label != "" {
		kit.SetStr(n, "label", label)
	}
	if o.Placeholder != "" {
		kit.SetStr(n, "placeholder", o.Placeholder)
	}
	if o.Icon != "" {
		kit.SetStr(n, "icon", o.Icon)
	}
	if o.Live {
		kit.SetNum(n, "live", 1)
	}
	kit.SetStr(n, "value", value)
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) {
			s, _ := kit.GetStr(n, "value")
			cb(s)
		}})
	}
	return n
}

// TextAreaOpts is TextArea.
type TextAreaOpts struct {
	Opts
	Rows     int // natural height in lines; 0 keeps the kit's 8
	OnChange func(value string)
}

// TextArea is multi-line text.
func TextArea(value string, o TextAreaOpts) *kit.Node {
	n := kit.NewNode("textarea")
	o.Opts.apply(n)
	if o.Rows > 0 {
		kit.SetNum(n, "rows", float64(o.Rows))
	}
	kit.SetStr(n, "value", value)
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) {
			s, _ := kit.GetStr(n, "value")
			cb(s)
		}})
	}
	return n
}

// ChoiceOpts is Dropdown and EnumRow.
type ChoiceOpts struct {
	Opts
	Icons    []string // parallel to the items; "" leaves an item iconless
	OnChange func(value string)
}

// DropdownOpts is Dropdown.
type DropdownOpts struct {
	ChoiceOpts
	IconOnly bool
}

// Dropdown is an enum menu button; value is the selected item text.
func Dropdown(label string, items []string, value string, o DropdownOpts) *kit.Node {
	n := choiceNode("dropdown", label, items, value, o.ChoiceOpts)
	if o.IconOnly {
		kit.SetNum(n, "icon_only", 1)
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
func EnumRow(label string, items []string, value string, o EnumOpts) *kit.Node {
	n := choiceNode("enum", label, items, value, o.ChoiceOpts)
	if o.Vertical {
		kit.SetNum(n, "vertical", 1)
	}
	if o.IconOnly {
		kit.SetNum(n, "icon_only", 1)
	}
	return n
}

func choiceNode(typ, label string, items []string, value string, o ChoiceOpts) *kit.Node {
	n := kit.NewNode(typ)
	o.Opts.apply(n)
	if label != "" {
		kit.SetStr(n, "label", label)
	}
	kit.SetStrs(n, "items", items)
	if len(o.Icons) > 0 {
		kit.SetStrs(n, "icons", o.Icons)
	}
	if value != "" {
		for i, it := range items {
			if it == value {
				kit.SetNum(n, "value", float64(i))
				break
			}
		}
	}
	kit.SetNum(n, "default", n.Value)
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) {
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
	Opts
	Picker   string // "circle" (default) or "square"
	NoAlpha  bool
	OnChange func(value Color)
}

// ColorSwatch is an RGBA color field; a click opens the color picker.
func ColorSwatch(label string, value Color, o SwatchOpts) *kit.Node {
	// Python's default is white when the argument is omitted; Go always
	// takes the value, so a transparent black stays transparent.
	n := kit.NewNode("swatch")
	o.Opts.apply(n)
	if label != "" {
		kit.SetStr(n, "label", label)
	}
	if o.Picker == "square" {
		kit.SetNum(n, "square", 1)
	}
	if o.NoAlpha {
		kit.SetNum(n, "alpha", 0)
	}
	kit.SetColor(n, "color", [4]float32(value))
	if o.OnChange != nil {
		cb := o.OnChange
		attach(n, &handler{change: func(n *kit.Node) {
			c, _ := kit.GetColor(n, "color")
			cb(Color(c))
		}})
	}
	return n
}

// MeterOpts is Meter.
type MeterOpts struct {
	Opts
	Min, Max           *float64
	Low, High, Optimum *float64
}

// Meter is a progress bar with HTML's low/high/optimum gauge.
func Meter(value float64, o MeterOpts) *kit.Node {
	n := kit.NewNode("meter")
	o.Opts.apply(n)
	if o.Min != nil {
		kit.SetNum(n, "min", *o.Min)
	}
	if o.Max != nil {
		kit.SetNum(n, "max", *o.Max)
	}
	if o.Low != nil {
		kit.SetNum(n, "low", *o.Low)
	}
	if o.High != nil {
		kit.SetNum(n, "high", *o.High)
	}
	if o.Optimum != nil {
		kit.SetNum(n, "optimum", *o.Optimum)
	}
	kit.SetNum(n, "value", value)
	return n
}

// ScrollbarOpts is Scrollbar.
type ScrollbarOpts struct {
	Opts
	Horizontal  bool
	First, Last float64 // Tk's first/last fractions, 0 leaves the kit default
}

// Scrollbar is the stand-alone Tk-style scrollbar.
func Scrollbar(o ScrollbarOpts) *kit.Node {
	n := kit.NewNode("scrollbar")
	o.Opts.apply(n)
	if o.Horizontal {
		kit.SetNum(n, "vertical", 0)
	}
	if o.First != 0 {
		kit.SetNum(n, "first", o.First)
	}
	if o.Last != 0 {
		kit.SetNum(n, "last", o.Last)
	}
	return n
}

// Canvas is the kit's display-list canvas; use kit.CanvasAddItem to fill
// it.
func Canvas(o Opts) *kit.Node {
	n := kit.NewNode("canvas")
	o.apply(n)
	return n
}

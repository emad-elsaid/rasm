// SPDX-License-Identifier: GPL-3.0-or-later

// Package column stacks children vertically.
package column

import (
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
)

// Column stacks visible children vertically.
type Column struct {
	Vector bool
	rasm.Base
	rasm.StackLayout
}

// New stacks children with options.
func New(o Opt, children ...rasm.Widget) *Column {
	return rasm.InitStack(&Column{}, o, children)
}

// WidgetInfo returns the column widget's class metadata.
func (*Column) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "column", Caps: rasm.CapColumn}
}

// Measure computes the natural size of the vertical stack.
func (w *Column) Measure(rd *rasm.Renderer) (float32, float32) {
	return Measure(rd, &w.Base, &w.StackLayout)
}

// Arrange stacks children within the column padding.
func (w *Column) Arrange(rd *rasm.Renderer) {
	Arrange(rd, &w.Base, &w.StackLayout)
}

type vectorComponent interface {
	rasm.Widget
	FormatNumber(float64) string
	ScalarValue() float64
	SetValue(float64)
}

// Key handles copy and paste for linked vector components.
func (n *Column) Key(e *rasm.InputEvent) int {
	if !n.Vector || e.Mods&(rasm.Ctrl|rasm.Alt) != (rasm.Ctrl|rasm.Alt) {
		return 0
	}

	components := make([]vectorComponent, len(n.Kids))
	for i, k := range n.Kids {
		component, ok := k.Widget.(vectorComponent)
		if !ok {
			return 0
		}

		components[i] = component
	}

	ctx := n.Ctx()

	if rasm.KeysymIs(e.Keysym, "c") {
		var b strings.Builder

		b.WriteByte('[')

		for i, k := range components {
			if i > 0 {
				b.WriteString(", ")
			}

			b.WriteString(k.FormatNumber(k.ScalarValue()))
		}

		b.WriteByte(']')

		if ctx != nil {
			ctx.ClipboardSet(b.String())
		}

		return 1
	}

	if rasm.KeysymIs(e.Keysym, "v") {
		if ctx == nil {
			return 1
		}

		s := ctx.ClipboardGet()
		vals := parseVector(s, len(components))

		if len(vals) == len(components) {
			for i, k := range components {
				k.SetValue(vals[i])
			}
		}

		return 1
	}

	return 0
}

// parseVector rejects extra components rather than pasting a partial vector.
func parseVector(s string, count int) []float64 {
	out := make([]float64, 0, count)

	for i := 0; i < len(s); {
		for i < len(s) && (s[i] == '[' || s[i] == '(' || s[i] == ' ' || s[i] == ',') {
			i++
		}

		if i >= len(s) || s[i] == ']' || s[i] == ')' {
			break
		}

		if len(out) == count {
			return nil
		}

		v, n, ok := floatPrefix(s[i:])
		if !ok {
			return nil
		}

		out = append(out, v)

		i += n
	}

	return out
}

// floatPrefix parses a leading decimal, hexadecimal, infinity or NaN value.
func floatPrefix(s string) (float64, int, bool) {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}

	rest := strings.ToLower(s[i:min(len(s), i+len("infinity"))])
	switch {
	case strings.HasPrefix(rest, "infinity"):
		v, _ := strconv.ParseFloat(s[:i]+"inf", 64)

		return v, i + len("infinity"), true
	case strings.HasPrefix(rest, "inf"):
		v, _ := strconv.ParseFloat(s[:i]+"inf", 64)

		return v, i + len("inf"), true
	case strings.HasPrefix(rest, "nan"):
		v, _ := strconv.ParseFloat(s[:i]+"nan", 64)

		return v, i + len("nan"), true
	}

	hex := strings.HasPrefix(rest, "0x")
	markers := "eE"

	if hex {
		i += 2

		markers = "pP"
	}

	end, ok := scanMantissa(s, i, hex)
	if !ok {
		return 0, 0, false
	}

	i = scanExponent(s, end, markers)

	number := s[:i]

	if hex && i == end {
		number += "p0" // ParseFloat requires an exponent for hexadecimal values.
	}

	v, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0, 0, false
	}

	return v, i, true
}

func scanMantissa(s string, i int, hex bool) (int, bool) {
	dot, digit := false, false

	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '.' && !dot:
			dot = true
		case c >= '0' && c <= '9', hex && isHexDigit(c):
			digit = true
		default:
			return i, digit
		}
	}

	return i, digit
}

func scanExponent(s string, i int, markers string) int {
	if i == len(s) || strings.IndexByte(markers, s[i]) < 0 {
		return i
	}

	j := i + 1
	if j < len(s) && (s[j] == '+' || s[j] == '-') {
		j++
	}

	start := j
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}

	if j == start {
		return i
	}

	return j
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// Measure sizes a padded vertical stack.
func Measure(rd *rasm.Renderer, n *rasm.Base, layout *rasm.StackLayout) (float32, float32) {
	gap, p := layout.Gap(rd, false), float32(layout.Padding)

	var w, h float32

	count := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		cw, ch := rasm.Natural(c, rd)

		w = max(w, cw)

		h += ch

		if count > 0 {
			h += gap
		}

		count++
	}

	return w + 2*p, h + 2*p
}

// Arrange shares spare vertical space between filling children.
func Arrange(rd *rasm.Renderer, n *rasm.Base, layout *rasm.StackLayout) {
	gap, p := layout.Gap(rd, false), float32(layout.Padding)
	// spare height goes to the children marked `fill`
	count, fills := 0, 0

	var used float32

	for _, c := range n.Kids {
		if c.Visible() {
			_, ch := rasm.Natural(c, rd)
			count++

			used += ch

			if c.Fill != 0 {
				fills++
			}
		}
	}

	r := n.LayoutRect

	var extra float32

	if fills > 0 {
		extra = max(0, r.H()-2*p-used-gap*float32(count-1)) / float32(fills)
	}

	y := r.Ymin + p
	k := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		c.Corners = layout.JoinCorners(k, count, rasm.CnrTL|rasm.CnrTR, rasm.CnrBL|rasm.CnrBR)

		_, ch := rasm.Natural(c, rd)

		if c.Fill != 0 && k == count-1 && extra > 0 {
			ch = max(0, r.Ymax-p-y)
		} else if c.Fill != 0 {
			ch += extra
		}

		rasm.Arrange(c, r.Xmin+p, y, r.W()-2*p, ch, rd)

		y += ch + gap
		k++
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// LabelOpts configures Label.
type LabelOpts struct {
	Opts
	Icon  string
	Align int
	Color *Color
	Bold  bool
}

// NewLabel creates static text, optionally with an icon.
func NewLabel(text string, options ...LabelOpts) *Label {
	o := OneOption(options)
	n := &Label{}
	InitBase(n, &n.ImageData, &n.Caption, &n.LeadingIcon, &n.TextTint)
	o.Apply(n)
	n.SetText(text)
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}

	switch o.Align {
	case AlignCenter:
		n.SetTextAlign(AlignCenter)
	case AlignRight:
		n.SetTextAlign(AlignRight)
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

// SeparatorOpts configures Separator.
type SeparatorOpts struct {
	Opts
	Factor *float64 // widget units; nil keeps 0.5
	Line   bool
}

// NewSeparator creates vertical space, optionally with a line.
func NewSeparator(options ...SeparatorOpts) *Separator {
	o := OneOption(options)
	n := &Separator{}
	InitBase(n, &n.FactorValue)
	n.Factor = 0.5
	o.Apply(n)
	if o.Factor != nil {
		n.SetFactor(*o.Factor)
	}
	if o.Line {
		n.SetLine(true)
	}

	return n
}

// NewSpacer creates empty space that takes its weight share of a row.
func NewSpacer(options ...Opts) *Separator {
	o := OneOption(options)
	n := &Separator{}
	InitBase(n, &n.FactorValue)
	n.Factor = 0.5
	o.Apply(n)
	n.SetFactor(1)

	return n
}

// ScrollbarOpts configures Scrollbar.
type ScrollbarOpts struct {
	Opts
	Horizontal  bool
	First, Last float64 // Tk's first/last fractions, 0 leaves the kit default
}

// NewScrollbar creates the stand-alone Tk-style scrollbar.
func NewScrollbar(options ...ScrollbarOpts) *Scrollbar {
	o := OneOption(options)
	n := &Scrollbar{}
	InitBase(n, &n.Scalar, &n.FactorValue)
	n.Vertical = true
	n.Factor = 1
	o.Apply(n)
	if o.Horizontal {
		n.SetVertical(false)
	}
	if o.First != 0 {
		n.SetFirst(o.First)
	}
	if o.Last != 0 {
		n.SetLast(o.Last)
	}

	return n
}

// NewCanvas creates a canvas for display-list items.
func NewCanvas(options ...Opts) *Canvas {
	o := OneOption(options)
	n := &Canvas{}
	InitBase(n, &n.Background, &n.VerticalScroll, &n.HorizontalScroll)
	o.Apply(n)

	return n
}

// ResetValue invokes the widget's reset action if it has one.
func ResetValue(w Widget) {
	n := BaseOf(w)
	if n == nil {
		return
	}
	if resetter, ok := n.Widget.(Resetter); ok {
		resetter.Reset()
	}
}

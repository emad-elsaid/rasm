// SPDX-License-Identifier: GPL-3.0-or-later

// Package enum provides segmented choice controls.
package enum

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Enum lays out mutually exclusive choices as adjoining segments.
type Enum struct {
	rasm.Base
	tooltip.Support
	menu.Choice

	labels   rasm.ChildList
	Hot      int
	Vertical bool
}

// Init binds the enum at its final address.
func (n *Enum) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, &n.Choice, &n.labels)

	n.Hot = -1
	n.Configure()
}

// HoveredIndex returns the hovered segment or -1.
func (n *Enum) HoveredIndex() int {
	return n.Hot
}

// SetVertical stacks the enum choices vertically.
func (n *Enum) SetVertical(on bool) {
	n.Stale()

	if n.Vertical == on {
		return
	}

	n.Vertical = on
	n.Relayout()
	n.Invalidate()
}

// Metadata exposes the choices as a radio group.
func (*Enum) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "enum",
		A11yRole: a11y.RoleRadioGroup,
		Flags:    rasm.FlagInteractive,
	}
}

// Layout measures equal-width horizontal segments or stacked rows.
func (n *Enum) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	labels := n.Items

	var widest float32

	for i := range labels {
		widest = max(widest, pickerEnumSegW(rd, n, i))
	}

	widest = scalar.Ceil(widest)
	if n.Vertical {
		return max(widest, pickerEnumLabelW(rd, n)),
			pickerEnumLabelH(rd, n) + float32(len(labels))*pickerEnumRowH(rd, n)
	}

	w := pickerEnumLabelW(rd, n) + float32(len(labels))*widest

	return w, max(pickerEnumRowH(rd, n), pickerEnumLabelH(rd, n))
}

// Placed recycles a caption for each item and the label.
func (n *Enum) Placed(*rasm.Renderer) {
	text.Recycle(&n.labels, len(n.Items)+1)
}

// PointerMove updates the hovered segment and invalidates on change.
func (n *Enum) PointerMove(e *input.Event) int {
	hot := pickerEnumSegAt(rasm.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		n.Invalidate()

		return 1
	}

	return 0
}

// Press selects the segment under the pointer.
func (n *Enum) Press(e *input.Event) int {
	if i := pickerEnumSegAt(rasm.RendererOf(n), n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}

	return 1
}

// Activate advances one choice without wrapping.
func (n *Enum) Activate() {
	n.StepBy(-1)
}

// Leave clears the segment highlight.
func (n *Enum) Leave() int {
	n.Hot = -1

	return 1
}

// DrawTree highlights the selected segment and any other hovered segment.
func (n *Enum) DrawTree(rd *rasm.Renderer) {
	if n.Label != "" {
		pickerEnumDrawLabel(rd, n)
	} else {
		rasm.As[*text.Text](n.labels.Child(0)).String = ""
	}

	align := rasm.AlignCenter
	firstC := n.Corners & (rasm.CnrTL | rasm.CnrBL)
	lastC := n.Corners & (rasm.CnrTR | rasm.CnrBR)

	if n.Vertical {
		align = rasm.AlignLeft
		firstC = rasm.CnrTL | rasm.CnrTR
		lastC = rasm.CnrBL | rasm.CnrBR
	}

	last := len(n.Items) - 1
	for i, label := range n.Items {
		s := pickerEnumSegment(rd, n, i)
		corners := 0

		if i == 0 {
			corners |= firstC
		}

		if i == last {
			corners |= lastC
		}

		st := 0
		if !n.Enabled() {
			st |= rasm.STDisabled
		}

		if int(n.Value) == i {
			st |= rasm.STSelect
		} else if n.Hovered() && i == n.Hot {
			st |= rasm.STHover
		}

		if n.Vertical && i != last {
			st |= rasm.STAlignDown
		}

		w := rd.ItemState(i, rasm.WidgetState(&rd.Theme.Radio, st), st)
		button.DrawBackground(rd, &w, s, st, corners)

		if n.IconOnly {
			label = ""
		}

		caption := rasm.As[*text.Text](n.labels.Child(i + 1))

		icon := n.ItemIcon(i)

		s = picture.DrawIcon(rd, s, icon, label, w.Text, picture.ChoiceAlpha(icon, st))
		caption.Paint(rd, s, label, w.Text, align, rd.Pad())
	}
}

func pickerEnumDrawLabel(rd *rasm.Renderer, n *Enum) {
	var lr image.Rectangle

	if n.Vertical {
		lr = rasm.Pixels(n.X, n.Y, n.W, scalar.IRound(pickerEnumLabelH(rd, n)))
	} else {
		lr = rasm.Pixels(n.X, n.Y, scalar.IRound(pickerEnumLabelW(rd, n)), n.H)
	}

	c := rd.Theme.Text
	if !n.Enabled() {
		colors.ScaleAlpha(0.5, &c)
	}

	rasm.As[*text.Text](n.labels.Child(0)).Paint(rd, lr, n.Label, c, rasm.AlignLeft, rd.Pad())
}

// A11yItem exposes a segment as a radio button with its screen bounds.
func (n *Enum) A11yItem(i int, r *a11y.Node) bool {
	labels := n.Items
	if i >= len(labels) {
		return false
	}

	s := pickerEnumSegment(rasm.RendererOf(n), n, i)

	r.ID = a11y.ItemID(&labels[0], i)
	r.Role = a11y.RoleRadio
	r.Name = labels[i]
	r.Flags = a11y.Checkable | a11y.Clickable

	if int(n.Value) == i {
		r.Flags |= a11y.Checked
	}

	r.X, r.Y, r.W, r.H = float32(s.Min.X), float32(s.Min.Y), float32(s.Dx()), float32(s.Dy())

	return true
}

// A11yDo selects the segment on an accessibility click.
func (n *Enum) A11yDo(item, action int) int {
	if item < 0 || action != a11y.Click {
		return 0
	}

	n.SetValue(float64(item))

	return 1
}

func pickerEnumLabelW(rd *rasm.Renderer, n *Enum) float32 {
	if n.Label != "" {
		padding := max(rd.LayoutPad(), float32(rd.Pad()))

		return scalar.Ceil(text.PlainWidth(rd, n.Label) + 2*padding)
	}

	return 0
}

func pickerEnumLabelH(rd *rasm.Renderer, n *Enum) float32 {
	if n.Label != "" {
		return rd.RowHeight()
	}

	return 0
}

func pickerEnumRowH(rd *rasm.Renderer, n *Enum) float32 {
	if !n.IconOnly && len(n.Items) > 0 {
		return rd.RowHeight()
	}

	return rd.LayoutUnit()
}

func pickerEnumSegW(rd *rasm.Renderer, n *Enum, i int) float32 {
	if n.IconOnly {
		return rd.LayoutUnit()
	}

	padding := max(rd.LayoutPad(), float32(rd.Pad()))

	return text.PlainWidth(rd, n.Items[i]) + picture.IconWidth(rd, n.ItemIcon(i), n.Items[i]) + 2*padding
}

func pickerEnumSegment(rd *rasm.Renderer, n *Enum, i int) image.Rectangle {
	if n.Vertical {
		y := float32(n.Y) + pickerEnumLabelH(rd, n) + float32(i)*pickerEnumRowH(rd, n)

		return rasm.R(float32(n.X), y, float32(n.W), pickerEnumRowH(rd, n)).Snap()
	}

	x0 := float32(n.X) + pickerEnumLabelW(rd, n)
	sw := (float32(n.X+n.W) - x0) / float32(max(1, len(n.Items)))
	a := scalar.IRound(x0 + float32(i)*sw)
	b := scalar.IRound(x0 + float32(i+1)*sw)

	return rasm.Pixels(a, n.Y, b-a, n.H)
}

func pickerEnumSegAt(rd *rasm.Renderer, n *Enum, x, y int) int {
	for i := range n.Items {
		if image.Pt(x, y).In(pickerEnumSegment(rd, n, i)) {
			return i
		}
	}

	return -1
}

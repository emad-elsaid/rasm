// SPDX-License-Identifier: GPL-3.0-or-later

// Package enum provides segmented choice controls.
package enum

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Enum lays out mutually exclusive choices as adjoining segments.
type Enum struct {
	rasm.Base
	labels rasm.ChildList
	tooltip.Support
	menu.Choice
	Hot      int
	Vertical bool
}

// New creates joined radio buttons.
func New(label string, items []string, value string, opt Opt) *Enum {
	n := &Enum{Hot: -1}
	rasm.InitBase(n, &n.Choice, &n.labels)
	n.SetTooltip(opt.Tooltip)
	n.Configure(label, items, value, menu.ChoiceOpts{Opt: opt.Opt, Icons: opt.Icons, OnChange: opt.OnChange})

	if opt.Vertical {
		n.SetVertical(true)
	}

	if opt.IconOnly {
		n.SetIconOnly(true)
	}

	return n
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

// WidgetInfo exposes the choices as a radio group.
func (*Enum) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "enum",
		A11yRole: a11y.RoleRadioGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsValue,
		Caps:     rasm.CapPopupOwner,
	}
}

// Measure sums horizontal segment widths or stacks unit-height rows.
func (n *Enum) Measure(rd *rasm.Renderer) (width, height float32) {
	labels := n.Items
	if n.Vertical {
		var widest float32

		if n.Label != "" {
			widest = text.PlainWidth(rd, n.Label)
		}

		for i := range labels {
			widest = max(widest, pickerEnumSegW(rd, n, i))
		}

		return widest, pickerEnumLabelH(rd, n) + float32(len(labels))*rd.LayoutUnit()
	}

	w := pickerEnumLabelW(rd, n)
	for i := range labels {
		w += pickerEnumSegW(rd, n, i)
	}

	return w, rd.LayoutUnit()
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

// Arrange assigns a caption to the title and each segment.
func (n *Enum) Arrange(rd *rasm.Renderer) {
	text.Recycle(rd, &n.labels, len(n.Items)+1)
}

// Draw highlights the selected segment and any other hovered segment.
func (n *Enum) Draw(rd *rasm.Renderer) {
	labels := n.Items
	rasm.As[*text.Text](n.labels.Child(0)).Clear()

	if n.Label != "" {
		pickerEnumDrawLabel(rd, n)
	}

	vertical := n.Vertical
	firstC := n.Corners & (rasm.CnrTL | rasm.CnrBL)
	lastC := n.Corners & (rasm.CnrTR | rasm.CnrBR)

	if vertical {
		firstC = rasm.CnrTL | rasm.CnrTR
		lastC = rasm.CnrBL | rasm.CnrBR
	}

	last := len(labels) - 1
	for i := range labels {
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

		if vertical && i != last {
			st |= rasm.STAlignDown
		}

		w := rd.ItemState(i, rasm.WidgetState(&rd.Theme.Radio, st), st)
		button.DrawBackground(rd, &w, s, st, corners)

		label := labels[i]
		if n.IconOnly {
			label = ""
		}

		align := rasm.AlignCenter
		if vertical {
			align = rasm.AlignLeft
		}

		rasm.As[*text.Text](n.labels.Child(i+1)).Choice(s, label, n.ItemIcon(i), w.Text, align, st)
	}
}

func pickerEnumDrawLabel(rd *rasm.Renderer, n *Enum) {
	var lr image.Rectangle

	if n.Vertical {
		lr = rasm.Pixels(n.X, n.Y, n.W, rasm.RendererOf(n).Unit())
	} else {
		lr = rasm.Pixels(n.X, n.Y, scalar.IRound(pickerEnumLabelW(rd, n)), n.H)
	}

	c := rd.Theme.Text
	if !n.Enabled() {
		c[3] /= 2
	}

	rasm.As[*text.Text](n.labels.Child(0)).Plain(lr, n.Label, c, rasm.AlignLeft, rd.Pad())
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
	if n.Label != "" && !n.Vertical {
		return text.PlainWidth(rd, n.Label) + 2*rd.LayoutPad()
	}

	return 0
}

func pickerEnumLabelH(rd *rasm.Renderer, n *Enum) float32 {
	if n.Label != "" && n.Vertical {
		return rd.LayoutUnit()
	}

	return 0
}

func pickerEnumSegW(rd *rasm.Renderer, n *Enum, i int) float32 {
	if n.IconOnly {
		return rd.LayoutUnit()
	}

	return text.Width(rd, n.Items[i], n.ItemIcon(i)) + 2*rd.LayoutPad()
}

func pickerEnumSegment(rd *rasm.Renderer, n *Enum, i int) image.Rectangle {
	if n.Vertical {
		y := float32(n.Y) + pickerEnumLabelH(rd, n) + float32(i)*rd.LayoutUnit()

		return rasm.R(float32(n.X), y, float32(n.W), rd.LayoutUnit()).Snap()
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

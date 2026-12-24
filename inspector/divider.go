// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
)

const defaultShare = 0.54

type divider struct {
	rasm.Base
	left, right *rasm.Base
	start       float32
}

func panes(left, right rasm.Widget) *row.Row {
	d := &divider{left: rasm.BaseOf(left), right: rasm.BaseOf(right)}
	rasm.InitBase(d)

	d.Meta.Name = "Pane divider"
	d.Meta.Flags = rasm.ClsInteractive
	d.Meta.Cursor = input.CursorEW
	d.Meta.DragCursor = input.CursorEW
	d.SetDescription("Drag to resize · Double-click to reset")

	group := row.New(row.Opt{Spacing: new(0), Items: []flex.Item{flex.Portion(1), {}}}, left, d, right)
	d.resize(defaultShare)

	return group
}

func (d *divider) Measure(rd *rasm.Renderer) (float32, float32) {
	return max(10, rd.LayoutUnit()/2), rd.LayoutUnit()
}

func (d *divider) Draw(rd *rasm.Renderer) {
	x, y := d.X+d.W/2, d.Y+d.H/2
	color := colors.RGBAAlpha(rd.Theme.Text, 0.22)

	if d.Hovered() || d.Pressed() {
		color = colors.RGBA(rd.Theme.Progress.Item)
		tint(rd, rasm.NodeRect(d), colors.RGBAAlpha(rd.Theme.Progress.Item, 0.18))
	}

	tint(rd, rasm.Pixels(x, d.Y, 1, d.H), color)
	tint(rd, rasm.Pixels(x-1, y-rd.Unit(), 3, rd.Unit()*2), color)
}

func (d *divider) Press(*input.Event) int {
	d.start = rasm.As[*row.Row](d.Parent).Item(d.left).Grow

	return 1
}

func (d *divider) Drag(e *input.Event) int {
	width := max(1, d.left.W+d.right.W)
	minimum := min(0.45, float32(14*rasm.RendererOf(d).Unit())/float32(width))
	share := d.start + float32(e.Dx)/float32(width)
	d.resize(max(minimum, min(1-minimum, share)))

	return 1
}

func (d *divider) Dbl(*input.Event) int {
	d.start = defaultShare
	d.resize(defaultShare)

	return 1
}

func (d *divider) Cancel() {
	d.resize(d.start)
}

func (d *divider) resize(share float32) {
	group := rasm.As[*row.Row](d.Parent)
	group.SetItem(d.left, flex.Portion(share))
	group.SetItem(d.right, flex.Portion(1-share))
}

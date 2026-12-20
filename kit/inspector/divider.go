// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

const defaultShare = 0.54

type divider struct {
	kit.Base
	left, right *kit.Base
	start       float32
}

func panes(left, right kit.Widget) *row.Row {
	d := &divider{left: kit.BaseOf(left), right: kit.BaseOf(right)}
	kit.InitBase(d)
	d.Meta.Name = "Pane divider"
	d.Meta.Flags = kit.ClsInteractive
	d.Meta.Cursor = kit.CursorEW
	d.Meta.DragCursor = kit.CursorEW
	d.SetDescription("Drag to resize · Double-click to reset")
	d.SetWeight(0)
	d.resize(defaultShare)

	return row.New(row.Opt{Spacing: new(0)}, left, d, right)
}

func (d *divider) Measure(rd *kit.Renderer) (int, int) {
	return max(10, rd.Unit()/2), rd.Unit()
}

func (d *divider) Draw(rd *kit.Renderer) {
	x, y := d.X+d.W/2, d.Y+d.H/2
	color := kit.RGBAAlpha(rd.Theme.Text, 0.22)
	if d.Hovered() || d.Pressed() {
		color = kit.RGBA(rd.Theme.Progress.Item)
		tint(rd, kit.NodeRect(d), kit.RGBAAlpha(rd.Theme.Progress.Item, 0.18))
	}
	tint(rd, kit.R(x, d.Y, 1, d.H), color)
	tint(rd, kit.R(x-1, y-rd.Unit(), 3, rd.Unit()*2), color)
}

func (d *divider) Press(*kit.InputEvent) int {
	d.start = d.left.Weight

	return 1
}

func (d *divider) Drag(e *kit.InputEvent) int {
	width := max(1, d.left.W+d.right.W)
	minimum := min(0.45, float32(14*kit.RendererOf(d).Unit())/float32(width))
	share := d.start + float32(e.Dx)/float32(width)
	d.resize(max(minimum, min(1-minimum, share)))

	return 1
}

func (d *divider) Dbl(*kit.InputEvent) int {
	d.start = defaultShare
	d.resize(defaultShare)

	return 1
}

func (d *divider) Cancel() {
	d.resize(d.start)
}

func (d *divider) resize(share float32) {
	d.left.SetWeight(share)
	d.right.SetWeight(1 - share)
}

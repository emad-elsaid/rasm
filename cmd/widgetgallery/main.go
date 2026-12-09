// Widget gallery: renders the kit's widget primitives and icons to a
// PNG, for visual verification of the drawing port.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"os"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	const W, H = 480, 360
	r := gpu.NewRaster(W, H)
	rd := kit.NewRenderer()
	rd.BeginFrame(r, W, H)
	th := kit.ActiveTheme()

	bg := [4]float32{0x1d / 255.0, 0x1d / 255.0, 0x1d / 255.0, 1}
	r.FillRect(0, 0, W, H, bg)

	// regular / hover / select buttons
	states := []int{0, kit.STHover, kit.STSelect}
	for i, st := range states {
		var w kit.WCol
		kit.WidgetState(&w, &th.Regular, st)
		rd.WidgetBut(&w, kit.Rect{Xmin: 20 + i*140, Ymin: 20, Xmax: 140 + i*140, Ymax: 48}, st, kit.CnrAll)
	}

	// number fields (one hovered) and a half slider
	var num kit.WCol
	kit.WidgetState(&num, &th.Num, 0)
	rn := kit.Rect{Xmin: 20, Ymin: 64, Xmax: 160, Ymax: 92}
	rd.WidgetNumbut(&num, &rn, 0, kit.CnrAll)
	rd.TextIn(rn, "1.25", th.Text, kit.AlignCenter, false)

	kit.WidgetState(&num, &th.Num, kit.STHover|kit.STHoverRight)
	rn2 := kit.Rect{Xmin: 180, Ymin: 64, Xmax: 320, Ymax: 92}
	rd.WidgetNumbut(&num, &rn2, kit.STHover|kit.STHoverRight, kit.CnrAll)
	rd.TextIn(rn2, "42", th.Text, kit.AlignCenter, false)

	var sl kit.WCol
	kit.WidgetState(&sl, &th.Numslider, 0)
	rs := kit.Rect{Xmin: 20, Ymin: 108, Xmax: 160, Ymax: 136}
	rd.WidgetNumslider(&sl, &rs, 0, kit.CnrAll, 0.5)
	rd.TextIn(rs, "0.50", th.Text, kit.AlignCenter, false)

	// progress, swatch (alpha), scrollbar
	var pr kit.WCol
	kit.WidgetState(&pr, &th.Progress, 0)
	rd.WidgetProgress(&pr, kit.Rect{Xmin: 180, Ymin: 108, Xmax: 320, Ymax: 136}, kit.CnrAll, 0.6)

	var sw kit.WCol
	kit.WidgetState(&sw, &th.Regular, 0)
	rd.WidgetSwatch(&sw, kit.Rect{Xmin: 340, Ymin: 108, Xmax: 380, Ymax: 136}, 0, kit.CnrAll,
		[4]float32{0.2, 0.5, 0.9, 0.5})

	var sc kit.WCol
	kit.WidgetState(&sc, &th.Scroll, 0)
	rd.WidgetScroll(&sc, kit.Rect{Xmin: 460, Ymin: 108, Xmax: 472, Ymax: 200},
		kit.Rect{Xmin: 460, Ymin: 120, Xmax: 472, Ymax: 160}, false)

	// option buttons (checked / indeterminate), tab, menu button
	var op kit.WCol
	for i, st := range []int{kit.STSelect, kit.STIndeterminate} {
		kit.WidgetState(&op, &th.Option, st)
		ro := kit.Rect{Xmin: 20 + i*110, Ymin: 150, Xmax: 120 + i*110, Ymax: 178}
		rd.WidgetOptionbut(&op, &ro, st)
		rd.TextIn(ro, "Option", th.Text, kit.AlignLeft, false)
	}

	var tb kit.WCol
	kit.WidgetState(&tb, &th.Tab, kit.STSelect)
	rd.WidgetTab(&tb, kit.Rect{Xmin: 260, Ymin: 150, Xmax: 340, Ymax: 178}, kit.STSelect, kit.CnrTL|kit.CnrTR)

	var mb kit.WCol
	kit.WidgetState(&mb, &th.Menu, 0)
	rm := kit.Rect{Xmin: 350, Ymin: 150, Xmax: 450, Ymax: 178}
	rd.WidgetMenubut(&mb, &rm, 0, kit.CnrAll)
	rd.TextIn(rm, "Menu", th.Text, kit.AlignLeft, false)

	// list items, one hovered
	var li kit.WCol
	for i, st := range []int{0, kit.STHover} {
		kit.WidgetStateMenuItem(&li, &th.ListItem, st)
		r := kit.Rect{Xmin: 20, Ymin: 192 + i*28, Xmax: 200, Ymax: 216 + i*28}
		rd.WidgetListItemBut(&li, r, st)
		rd.TextIn(r, "List row", li.Text, kit.AlignLeft, false)
	}

	// icons with labels
	names := []string{"TRASH", "CHECKMARK", "SCENE_DATA", "ADD", "ZOOM_IN", "SETTINGS"}
	for i, name := range names {
		x := 210 + (i%2)*120
		y := 178 + (i/2)*22
		id := kit.IconsLookup(name)
		rd.Icon(id, float32(x+10), float32(y+11), nil, 1, 0)
		rd.TextIn(kit.Rect{Xmin: x + 22, Ymin: y, Xmax: x + 118, Ymax: y + 22}, name, th.Text, kit.AlignLeft, false)
	}

	// text shadow and the menu underline
	rd.TextIn(kit.Rect{Xmin: 20, Ymin: 256, Xmax: 300, Ymax: 280}, "Text with the widget drop shadow", th.Text, kit.AlignLeft, false)
	rd.TextUnderline(0)
	rd.TextIn(kit.Rect{Xmin: 20, Ymin: 284, Xmax: 300, Ymax: 308}, "File", th.Text, kit.AlignLeft, false)
	rd.TextUnderline(-1)

	// menu back panel with a tooltip back below it
	rd.WidgetMenuBack(kit.Rect{Xmin: 330, Ymin: 250, Xmax: 460, Ymax: 306}, kit.CnrAll)
	rd.TextIn(kit.Rect{Xmin: 338, Ymin: 254, Xmax: 452, Ymax: 276}, "Menu", th.Text, kit.AlignLeft, false)
	rd.WidgetTooltipBack(kit.Rect{Xmin: 330, Ymin: 316, Xmax: 460, Ymax: 344})
	rd.TextIn(kit.Rect{Xmin: 338, Ymin: 320, Xmax: 452, Ymax: 340}, "Tooltip", th.Text, kit.AlignLeft, false)

	img := r.Image()
	f, err := os.Create("/tmp/opencode/widget-gallery.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
	fmt.Println("wrote /tmp/opencode/widget-gallery.png")
}

// Menu demo: a menubutton, a programmatically opened menu with a
// submenu, check boxes and a shortcut, a tooltip shown through the
// timer path, then a pie menu, on a real X11 window.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

func label(text string) *kit.Node {
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}
	return r.Pixels()[y*r.Width()+x]
}

func argb(c [4]uint8) uint32 {
	return uint32(c[3])<<24 | uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

// closeRGB: each color channel within d.
func closeRGB(a, b uint32, d int) bool {
	for s := uint(0); s < 24; s += 8 {
		x := int((a >> s) & 0xff)
		y := int((b >> s) & 0xff)
		if x-y > d || y-x > d {
			return false
		}
	}
	return true
}

func blueish(p uint32) bool { return int((p>>16)&0xff)+50 < int(p&0xff) }

func ink(r *gpu.Raster, x0, y0, x1, y1 int, bg uint32) int {
	n := 0
	for y := max(0, y0); y < min(y1, r.Height()); y++ {
		for x := max(0, x0); x < min(x1, r.Width()); x++ {
			if px(r, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func check(name string, ok bool) {
	if !ok {
		log.Fatalf("check failed: %s", name)
	}
	fmt.Printf("check %-44s ok\n", name)
}

func dumpPNG(win *kit.Window, path string) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, win.Raster().Image()); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s (%dx%d)\n", path, win.Raster().Width(), win.Raster().Height())
}

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	kit.SetAnimations(false)

	bar := kit.NewNode("menubar")
	file := kit.NewNode("menubutton")
	file.Text = "File"
	file.Weight = 0
	file.Desc = "Open the File menu\nCtrl+O"
	kit.SetMenubuttonItems(file, []kit.MenuItem{
		{Text: "New", Shortcut: "Ctrl+N", Checked: -1, Enabled: 1},
		{Text: "Open...", Shortcut: "Ctrl+O", Checked: -1, Enabled: 1},
	})
	edit := kit.NewNode("menubutton")
	edit.Text = "Edit"
	edit.Weight = 0
	kit.SetMenubuttonItems(edit, []kit.MenuItem{{Text: "Undo", Shortcut: "Ctrl+Z", Checked: -1, Enabled: 1}})
	bar.Add(file)
	bar.Add(edit)
	root.Add(bar)

	// blank space so the tooltip sits above the panel title
	spacer := kit.NewNode("separator")
	spacer.Factor = 3.5
	root.Add(spacer)

	panel := kit.NewNode("panel")
	panel.Text = "Menus and tooltips"
	body := panel.Ext.(*kit.Node)
	body.Add(label("The File menu is opened programmatically; Auto Save is the current item,"))
	body.Add(label("Open... is hovered. The tooltip is laid out by the timer path."))
	body.Add(label("A pie menu replaces the view for the second capture."))
	root.Add(panel)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win := kit.NewWindow(ctx, "BUI Go menu demo", 560, 420)
	if win == nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, *kit.Window) bool { return true },
	})
	win.Show()
	kit.Active = kit.Draw{R: win.Raster()}
	win.RenderNow() // layout: the menubutton gets its rect

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, kit.Scale(), kit.Unit())

	menu := kit.OpenMenu(ctx, file, []kit.MenuItem{
		{Text: "New", Icon: kit.IconsLookup("PLUS"), Shortcut: "Ctrl+N", Checked: -1, Enabled: 1},
		{Text: "Open...", Icon: kit.IconsLookup("FILE_FOLDER"), Shortcut: "Ctrl+O", Checked: -1, Enabled: 1},
		{Text: "-"},
		{Text: "Auto Save", Checked: 1, Enabled: 1},
		{Text: "Locked", Checked: 0, Enabled: 0},
		{Text: "-"},
		{Text: "Export", Checked: -1, Enabled: 1, Sub: []kit.MenuItem{
			{Text: "glTF", Checked: -1, Enabled: 1},
			{Text: "OBJ", Checked: -1, Enabled: 1},
		}},
		{Text: "Quit", Shortcut: "Ctrl+Q", Checked: -1, Enabled: 1},
	}, "File", "Auto Save", 300, 90)
	menu.Hot = 1 // Open... hovered; Auto Save stays the current item

	ctx.Hover = file
	ctx.TipNode = file
	ctx.TipX, ctx.TipY = file.X+file.W/2, file.Y+file.H/2
	ctx.TipShown = 0
	ctx.Timer(ctx.TipSerial)
	tip := ctx.TipRect

	// the tooltip's pixels before it is drawn (the first frame)
	beforeTip := px(win.Raster(), tip.Xmin+tip.W()/2, tip.Ymin+tip.H()/2)
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	menuBg := argb(theme.MenuBack.Inner)
	regionBg := argb(theme.RegionBg)
	gotBg := px(r, menu.X+menu.W/2, menu.Y+menu.H-4)
	check("menu is inside the window",
		menu.X >= 0 && menu.Y >= 0 && menu.X+menu.W <= W && menu.Y+menu.H <= H)
	check("menu back is the menu color", closeRGB(gotBg, menuBg, 4))
	check("menu back differs from the region", gotBg != regionBg)
	check("menu rows and text draw", ink(r, menu.X+2, menu.Y+2, menu.X+menu.W-2, menu.Y+menu.H-2, menuBg) > 200)

	cur := kit.MenuRowRect(menu, 3)
	curPx := px(r, cur.Xmin+6, cur.Ymin+cur.H()/2)
	hov := kit.MenuRowRect(menu, 1)
	hovPx := px(r, hov.Xmin+6, hov.Ymin+hov.H()/2)
	check("current item is highlighted", curPx != gotBg && blueish(curPx))
	check("hovered item differs from the menu back", hovPx != gotBg)
	fmt.Printf("  menu=%d,%d,%d,%d rows=%d current=%08x hover=%08x\n",
		menu.X, menu.Y, menu.W, menu.H, kit.MenuRowCount(menu), curPx, hovPx)

	check("tooltip rect is inside the window",
		tip.Xmin >= 0 && tip.Ymin >= 0 && tip.Xmax <= W && tip.Ymax <= H && tip.W() > 0)
	afterTip := px(r, tip.Xmin+tip.W()/2, tip.Ymin+tip.H()/2)
	check("tooltip is drawn over the frame", afterTip != beforeTip)
	check("tooltip text draws",
		ink(r, tip.Xmin, tip.Ymin, tip.Xmax, tip.Ymax, argb(theme.Tooltip.Inner)) > 10)
	fmt.Printf("  tip=%d,%d,%d,%d before=%08x after=%08x\n",
		tip.Xmin, tip.Ymin, tip.W(), tip.H(), beforeTip, afterTip)

	if *dump != "" {
		dumpPNG(win, *dump)
	}

	// -- pie menu ---------------------------------------------------
	ctx.ClosePopups()
	ctx.TipShown, ctx.TipNode, ctx.Hover = 0, nil, nil
	ctx.PointerX, ctx.PointerY = W/2, H/2
	pie := kit.OpenPie(ctx, []kit.MenuItem{
		{Text: "Delete", Checked: -1, Enabled: 1},
		{Text: "Duplicate", Checked: -1, Enabled: 1},
		{Text: "Extrude", Checked: -1, Enabled: 1},
		{Text: "Move", Checked: -1, Enabled: 1},
		{Text: "Rotate", Checked: -1, Enabled: 1},
		{Text: "Scale", Checked: -1, Enabled: 1},
		{Text: "Snap", Checked: -1, Enabled: 1},
		{Text: "Select", Checked: -1, Enabled: 1},
	}, "Mesh", kit.PlaceNone, kit.PlaceNone)
	ctx.Motion(W/2+60, H/2, 0) // the East sector and item
	win.RenderNow()

	r = win.Raster()
	cx, cy := W/2, H/2
	ring := int(16 * kit.Scale())
	east := px(r, cx+ring, cy)
	west := px(r, cx-ring, cy)
	check("pie rows grow outward",
		kit.MenuRowRect(pie, 1).Xmin > kit.MenuRowRect(pie, 0).Xmax &&
			kit.MenuRowRect(pie, 3).Ymin < kit.MenuRowRect(pie, 2).Ymin)
	check("pie pointer direction selects East", pie.Hot == 1)
	check("pie sector is highlighted", east != west && blueish(east))
	check("pie draws its ring and items", ink(r, 0, 0, W, H, argb(theme.RegionBg)) > 600)
	fmt.Printf("  pie center=%d,%d east=%08x west=%08x hot=%d rows=%d\n",
		cx, cy, east, west, pie.Hot, kit.MenuRowCount(pie))
	if *dump != "" {
		piePath := strings.TrimSuffix(*dump, ".png") + "-pie.png"
		dumpPNG(win, piePath)
	}

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d popups=%d\n", win.Frames(), ctx.PopupCount())
}

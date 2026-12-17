// Menu demo: a menubutton, a programmatically opened menu with a
// submenu, check boxes and a shortcut, a tooltip shown through the
// timer path, then a pie menu, on a real X11 window.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
)

// closeRGB: each color channel within d.
func blueish(p uint32) bool {
	return int((p>>16)&0xff)+50 < int(p&0xff)
}

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	kit.SetAnimations(false)

	file := buildMenuBar(root)
	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := host.NewWindow("BUI Go menu demo", ctx, 560, 420)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, kit.HostWindow) bool { return true },
	})
	win.Show()
	win.RenderNow() // layout: the menubutton gets its rect

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, kit.Scale(), kit.Unit())

	menu, tip, beforeTip := showMenu(ctx, file, win)
	checkMenu(win, menu, tip, beforeTip)
	if *dump != "" {
		demoutil.DumpPNG(win, *dump)
	}

	checkPie(win, ctx)
	if *dump != "" {
		piePath := strings.TrimSuffix(*dump, ".png") + "-pie.png"
		demoutil.DumpPNG(win, piePath)
	}

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d popups=%d\n", win.Frames(), ctx.PopupCount())
}

func buildMenuBar(root *kit.Node) *kit.Node {
	bar := menus.NewMenubar().BaseWidget()
	fileButton := menus.NewMenubutton()
	file := fileButton.BaseWidget()
	file.Text = "File"
	file.Weight = 0
	file.Desc = "Open the File menu\nCtrl+O"
	fileButton.SetMenuItems([]kit.MenuItem{
		{Text: "New", Shortcut: "Ctrl+N", Checked: -1, Enabled: 1},
		{Text: "Open...", Shortcut: "Ctrl+O", Checked: -1, Enabled: 1},
	})

	edit := menus.NewMenubutton()
	edit.Text = "Edit"
	edit.Weight = 0
	edit.SetMenuItems([]kit.MenuItem{{Text: "Undo", Shortcut: "Ctrl+Z", Checked: -1, Enabled: 1}})
	bar.Add(file)
	bar.Add(edit)
	root.Add(bar)

	// blank space so the tooltip sits above the panel title
	spacer := kit.NewSeparator().BaseWidget()
	spacer.Factor = 3.5
	root.Add(spacer)

	panel := panel.NewPanel().BaseWidget()
	panel.Text = "Menus and tooltips"
	body := panel.Body
	body.Add(demoutil.Label("The File menu is opened programmatically; Auto Save is the current item,"))
	body.Add(demoutil.Label("Open... is hovered. The tooltip is laid out by the timer path."))
	body.Add(demoutil.Label("A pie menu replaces the view for the second capture."))
	root.Add(panel)

	return file
}

func showMenu(ctx *kit.Context, file *kit.Node, win kit.HostWindow) (*kit.Node, kit.Rect, uint32) {
	menu := menus.OpenMenu(ctx, file, []kit.MenuItem{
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
	ctx.TooltipTimeout()
	tip := ctx.TipRect

	// the tooltip's pixels before it is drawn (the first frame)
	beforeTip := demoutil.Px(win.Raster(), tip.Xmin+tip.W()/2, tip.Ymin+tip.H()/2)
	win.RenderNow()

	return menu, tip, beforeTip
}

func checkMenu(win kit.HostWindow, menu *kit.Node, tip kit.Rect, beforeTip uint32) {
	W, H := win.GetSize()
	r := win.Raster()
	theme := kit.ActiveTheme()
	menuBg := demoutil.ARGB(theme.MenuBack.Inner)
	regionBg := demoutil.ARGB(theme.RegionBg)

	gotBg := demoutil.Px(r, menu.X+menu.W/2, menu.Y+menu.H-4)
	demoutil.Check("menu is inside the window",
		menu.X >= 0 && menu.Y >= 0 && menu.X+menu.W <= W && menu.Y+menu.H <= H)
	demoutil.Check("menu back is the menu color", demoutil.CloseRGB(gotBg, menuBg, 4))
	demoutil.Check("menu back differs from the region", gotBg != regionBg)
	demoutil.Check(
		"menu rows and text draw",
		demoutil.Ink(r, menu.X+2, menu.Y+2, menu.X+menu.W-2, menu.Y+menu.H-2, menuBg) > 200,
	)

	cur := menus.MenuRowRect(menu, 3)
	curPx := demoutil.Px(r, cur.Xmin+6, cur.Ymin+cur.H()/2)
	hov := menus.MenuRowRect(menu, 1)
	hovPx := demoutil.Px(r, hov.Xmin+6, hov.Ymin+hov.H()/2)
	demoutil.Check("current item is highlighted", curPx != gotBg && blueish(curPx))
	demoutil.Check("hovered item differs from the menu back", hovPx != gotBg)
	fmt.Printf("  menu=%d,%d,%d,%d rows=%d current=%08x hover=%08x\n",
		menu.X, menu.Y, menu.W, menu.H, menus.MenuRowCount(menu), curPx, hovPx)

	demoutil.Check("tooltip rect is inside the window",
		tip.Xmin >= 0 && tip.Ymin >= 0 && tip.Xmax <= W && tip.Ymax <= H && tip.W() > 0)
	afterTip := demoutil.Px(r, tip.Xmin+tip.W()/2, tip.Ymin+tip.H()/2)
	demoutil.Check("tooltip is drawn over the frame", afterTip != beforeTip)
	demoutil.Check("tooltip text draws",
		demoutil.Ink(r, tip.Xmin, tip.Ymin, tip.Xmax, tip.Ymax, demoutil.ARGB(theme.Tooltip.Inner)) > 10)
	fmt.Printf("  tip=%d,%d,%d,%d before=%08x after=%08x\n",
		tip.Xmin, tip.Ymin, tip.W(), tip.H(), beforeTip, afterTip)
}

func checkPie(win kit.HostWindow, ctx *kit.Context) {
	W, H := win.GetSize()
	theme := kit.ActiveTheme()
	ctx.ClosePopups()
	ctx.TipShown, ctx.TipNode, ctx.Hover = 0, nil, nil
	ctx.PointerX, ctx.PointerY = W/2, H/2
	pie := menus.OpenPie(ctx, []kit.MenuItem{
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

	r := win.Raster()
	cx, cy := W/2, H/2
	ring := int(16 * kit.Scale())
	east := demoutil.Px(r, cx+ring, cy)
	west := demoutil.Px(r, cx-ring, cy)

	demoutil.Check("pie rows grow outward",
		menus.MenuRowRect(pie, 1).Xmin > menus.MenuRowRect(pie, 0).Xmax &&
			menus.MenuRowRect(pie, 3).Ymin < menus.MenuRowRect(pie, 2).Ymin)
	demoutil.Check("pie pointer direction selects East", pie.Hot == 1)
	demoutil.Check("pie sector is highlighted", east != west && blueish(east))
	demoutil.Check("pie draws its ring and items", demoutil.Ink(r, 0, 0, W, H, demoutil.ARGB(theme.RegionBg)) > 600)
	fmt.Printf("  pie center=%d,%d east=%08x west=%08x hot=%d rows=%d\n",
		cx, cy, east, west, pie.Hot, menus.MenuRowCount(pie))
}

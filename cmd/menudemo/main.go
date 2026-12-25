// SPDX-License-Identifier: GPL-3.0-or-later

// Command menudemo exercises nested menus, a timed tooltip and a pie menu in X11.
package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/pie"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

// closeRGB: each color channel within d.
func blueish(p uint32) bool {
	return int((p>>16)&0xff)+50 < int(p&0xff)
}

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()

	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)

	ctx.SetAnimations(false)

	file := buildMenuBar(root)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}

	win, err := host.NewWindow("Rasm menu demo", ctx, 560, 420)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()

	win.SetCallbacks(rasm.WindowCallbacks{
		OnClose: func(any, rasm.HostWindow) bool { return true },
	})
	win.Show()

	if err := win.RenderNow(); err != nil { // layout: the menubutton gets its rect
		log.Print(err)
	}

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, win.Renderer().Scale(), win.Renderer().Unit())

	menu, tip, beforeTip := showMenu(ctx, file.BaseWidget(), win)
	checkMenu(win, menu, tip, beforeTip)

	if *dump != "" {
		demoutil.DumpPNG(win, *dump)
	}

	checkPie(win, ctx)

	if *dump != "" {
		piePath := strings.TrimSuffix(*dump, ".png") + "-pie.png"
		demoutil.DumpPNG(win, piePath)
	}

	if err := win.RunFor(*timeout); err != nil {
		log.Print(err)
	}

	fmt.Printf("live frames=%d popups=%d\n", win.Frames(), ctx.Popups.Len())
}

func buildMenuBar(root *column.Column) *menubutton.Menubutton {
	bar := menubar.New(menubar.Opt{})
	file := menubutton.New("", nil, menubutton.Opt{})

	file.Text = "File"

	file.SetTooltip(tooltip.Text("Open the File menu\nCtrl+O"))
	file.SetMenuItems([]menu.Item{
		{Text: "New", Shortcut: "Ctrl+N"},
		{Text: "Open...", Shortcut: "Ctrl+O"},
	})

	edit := menubutton.New("", nil, menubutton.Opt{})

	edit.Text = "Edit"

	edit.SetMenuItems([]menu.Item{{Text: "Undo", Shortcut: "Ctrl+Z"}})
	bar.Add(file)
	bar.Add(edit)
	root.Add(bar)

	// blank space so the tooltip sits above the panel title
	spacer := separator.New(separator.Opt{})

	spacer.Factor = 3.5
	root.Add(spacer)

	panel := panel.New("", panel.Opt{})

	panel.Text = "Menus and tooltips"

	body := panel.Body
	body.Add(label.New("The File menu is opened programmatically; Auto Save is the current item,", label.Opt{}))
	body.Add(label.New("Open... is hovered. The tooltip is laid out by the timer path.", label.Opt{}))
	body.Add(label.New("A pie menu replaces the view for the second capture.", label.Opt{}))
	root.Add(panel)

	return file
}

func showMenu(ctx *rasm.Context, file *rasm.Base, win rasm.HostWindow) (*menu.Menu, image.Rectangle, uint32) {
	menuWidget := menu.New([]rasm.MenuItem{
		{Text: "New", Icon: icons.Plus(), Shortcut: "Ctrl+N", Checked: -1, Enabled: 1},
		{Text: "Open...", Icon: icons.FileFolder(), Shortcut: "Ctrl+O", Checked: -1, Enabled: 1},
		{Text: "-"},
		{Text: "Auto Save", Checked: 1, Enabled: 1},
		{Text: "Locked", Checked: 0, Enabled: 0},
		{Text: "-"},
		{Text: "Export", Checked: -1, Enabled: 1, Sub: []rasm.MenuItem{
			{Text: "glTF", Checked: -1, Enabled: 1},
			{Text: "OBJ", Checked: -1, Enabled: 1},
		}},
		{Text: "Quit", Shortcut: "Ctrl+Q", Checked: -1, Enabled: 1},
	}, menu.Opt{Title: "File", Current: "Auto Save"})

	menuWidget.Placement().AtX, menuWidget.Placement().AtY = 300, 90
	ctx.Popups.Open(menuWidget, file, nil)

	menuWidget.Hot = 1 // Open... hovered; Auto Save stays the current item

	ctx.Hover = file
	ctx.PointerX, ctx.PointerY = file.X+file.W/2, file.Y+file.H/2
	tooltip.Show(ctx)

	tip := tooltip.Rect(ctx)

	// the tooltip's pixels before it is drawn (the first frame)
	beforeTip := demoutil.Px(win.Raster(), tip.Min.X+tip.Dx()/2, tip.Min.Y+tip.Dy()/2)
	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	return menuWidget, tip, beforeTip
}

func checkMenu(win rasm.HostWindow, menuWidget *menu.Menu, tip image.Rectangle, beforeTip uint32) {
	W, H := win.GetSize()
	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	menuBg := demoutil.ARGB(theme.MenuBack.Inner)
	regionBg := demoutil.ARGB(theme.RegionBg)

	gotBg := demoutil.Px(r, menuWidget.X+menuWidget.W/2, menuWidget.Y+menuWidget.H-4)
	demoutil.Check("menu is inside the window",
		menuWidget.X >= 0 && menuWidget.Y >= 0 && menuWidget.X+menuWidget.W <= W && menuWidget.Y+menuWidget.H <= H)
	demoutil.Check("menu back is the menu color", demoutil.CloseRGB(gotBg, menuBg, 4))
	demoutil.Check("menu back differs from the region", gotBg != regionBg)
	demoutil.Check(
		"menu rows and text draw",
		demoutil.Ink(
			r,
			menuWidget.X+2,
			menuWidget.Y+2,
			menuWidget.X+menuWidget.W-2,
			menuWidget.Y+menuWidget.H-2,
			menuBg,
		) > 200,
	)

	cur := menu.RowRect(menuWidget, 3)
	curPx := demoutil.Px(r, cur.Min.X+6, cur.Min.Y+cur.Dy()/2)
	hov := menu.RowRect(menuWidget, 1)
	hovPx := demoutil.Px(r, hov.Min.X+6, hov.Min.Y+hov.Dy()/2)

	demoutil.Check("current item is highlighted", curPx != gotBg && blueish(curPx))
	demoutil.Check("hovered item differs from the menu back", hovPx != gotBg)
	fmt.Printf("  menu=%d,%d,%d,%d rows=%d current=%08x hover=%08x\n",
		menuWidget.X, menuWidget.Y, menuWidget.W, menuWidget.H, menu.RowCount(menuWidget), curPx, hovPx)

	demoutil.Check("tooltip rect is inside the window",
		tip.Min.X >= 0 && tip.Min.Y >= 0 && tip.Max.X <= W && tip.Max.Y <= H && tip.Dx() > 0)

	afterTip := demoutil.Px(r, tip.Min.X+tip.Dx()/2, tip.Min.Y+tip.Dy()/2)
	demoutil.Check("tooltip is drawn over the frame", afterTip != beforeTip)
	demoutil.Check("tooltip text draws",
		demoutil.Ink(r, tip.Min.X, tip.Min.Y, tip.Max.X, tip.Max.Y, demoutil.ARGB(theme.Tooltip.Inner)) > 10)
	fmt.Printf("  tip=%d,%d,%d,%d before=%08x after=%08x\n",
		tip.Min.X, tip.Min.Y, tip.Dx(), tip.Dy(), beforeTip, afterTip)
}

func checkPie(win rasm.HostWindow, ctx *rasm.Context) {
	W, H := win.GetSize()
	theme := win.Renderer().ThemeSnapshot()

	ctx.Popups.CloseAll()
	ctx.DismissHover()

	ctx.Hover = nil
	ctx.PointerX, ctx.PointerY = W/2, H/2

	pieWidget := pie.New(ctx, []rasm.MenuItem{
		{Text: "Delete", Checked: -1, Enabled: 1},
		{Text: "Duplicate", Checked: -1, Enabled: 1},
		{Text: "Extrude", Checked: -1, Enabled: 1},
		{Text: "Move", Checked: -1, Enabled: 1},
		{Text: "Rotate", Checked: -1, Enabled: 1},
		{Text: "Scale", Checked: -1, Enabled: 1},
		{Text: "Snap", Checked: -1, Enabled: 1},
		{Text: "Select", Checked: -1, Enabled: 1},
	}, pie.Opt{Title: "Mesh"})
	ctx.Popups.Open(pieWidget, ctx.Root, nil)
	ctx.AnimBegin(pieWidget)
	ctx.Motion(W/2+60, H/2, 0) // the East sector and item

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	r := win.Raster()
	cx, cy := W/2, H/2
	ring := int(16 * ctx.Scale())
	east := demoutil.Px(r, cx+ring, cy)
	west := demoutil.Px(r, cx-ring, cy)

	demoutil.Check("pie rows grow outward",
		menu.RowRect(pieWidget, 1).Min.X > menu.RowRect(pieWidget, 0).Max.X &&
			menu.RowRect(pieWidget, 3).Min.Y < menu.RowRect(pieWidget, 2).Min.Y)
	demoutil.Check("pie pointer direction selects East", pieWidget.Hot == 1)
	demoutil.Check("pie sector is highlighted", east != west && blueish(east))
	demoutil.Check("pie draws its ring and items", demoutil.Ink(r, 0, 0, W, H, demoutil.ARGB(theme.RegionBg)) > 600)
	fmt.Printf("  pie center=%d,%d east=%08x west=%08x hot=%d rows=%d\n",
		cx, cy, east, west, pieWidget.Hot, menu.RowCount(pieWidget))
}

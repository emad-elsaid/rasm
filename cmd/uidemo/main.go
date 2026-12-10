// UI demo: the kitdemo scene rebuilt entirely through the declarative
// ui package, in a live X11 window. Writes the raster and checks theme
// colours at known nodes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/ui"
)

func rgb(px uint32) (int, int, int) {
	return int((px >> 16) & 0xFF), int((px >> 8) & 0xFF), int(px & 0xFF)
}

func near(px uint32, want [4]uint8, tol int) bool {
	r, g, b := rgb(px)
	return abs(r-int(want[0])) <= tol && abs(g-int(want[1])) <= tol &&
		abs(b-int(want[2])) <= tol
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "/tmp/opencode/ui-demo.png", "write the rendered raster to this PNG")
	flag.Parse()

	const W, H = 480, 360
	kit.SetAnimations(false)

	fixed := ui.Opts{Fixed: true}
	zero, hundred := 0.0, 100.0

	pageA := ui.Column(ui.StackOpts{}, ui.Label("page A content", ui.LabelOpts{}))
	pageB := ui.Column(ui.StackOpts{}, ui.Label("page B content", ui.LabelOpts{}))
	tabs := ui.Tabs([]ui.Tab{
		{Title: "Tab A", Page: pageA},
		{Title: "Tab B", Page: pageB},
	}, ui.TabsOpts{})

	rows := ui.Column(ui.StackOpts{})
	for i := 0; i < 6; i++ {
		rows.Add(ui.Label(fmt.Sprintf("scroll row %d", i+1), ui.LabelOpts{}))
	}
	scroll := ui.ScrollView(rows, ui.ScrollOpts{Rows: ui.Ptr(3.0)})

	btn := ui.Button("Button", ui.ButtonOpts{Opts: fixed})
	cb := ui.Checkbox("Check", true, ui.CheckOpts{Opts: fixed})
	tg := ui.Toggle("Toggle", true, ui.CheckOpts{Opts: fixed})
	dec := ui.Decorator(true, ui.CheckOpts{Opts: fixed})
	leafRow := ui.Row(ui.StackOpts{}, btn, cb, tg, dec)

	progress := ui.Progress(0.6, ui.ProgressOpts{Text: "60%"})

	num := ui.NumberField("", 42, ui.NumberOpts{Opts: fixed, Min: &zero, Max: &hundred})
	slider := ui.NumberSlider("", 0.4, ui.NumberOpts{Opts: fixed})
	text := ui.TextField("", "Type here", ui.TextOpts{Opts: fixed})
	dropdown := ui.Dropdown("", []string{"Choice"}, "", ui.DropdownOpts{
		ChoiceOpts: ui.ChoiceOpts{Opts: fixed},
	})
	valueRow := ui.Row(ui.StackOpts{}, num, slider, text, dropdown)

	swatch := ui.ColorSwatch("Color", ui.Color{0.2, 0.5, 0.9, 0.6}, ui.SwatchOpts{Opts: fixed})
	swatchRow := ui.Row(ui.StackOpts{}, swatch)

	panel := ui.Panel("First Panel", ui.PanelOpts{},
		ui.Label("A label in the first panel", ui.LabelOpts{}),
		tabs,
		scroll,
		leafRow,
		progress,
		valueRow,
		swatchRow,
	)

	collapsed := ui.Panel("Collapsed", ui.PanelOpts{Collapsed: true},
		ui.Label("hidden body", ui.LabelOpts{}))

	sb := ui.Scrollbar(ui.ScrollbarOpts{Opts: fixed, First: 0.25, Last: 0.5})
	sbRow := ui.Row(ui.StackOpts{}, sb)

	root := ui.Column(ui.StackOpts{}, panel, collapsed, sbRow)
	ctx := kit.NewContext(root)
	ui.Bind(ctx)
	defer ui.Unbind(ctx)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := kit.NewWindow("BUI Go ui demo", ctx, W, H)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, kit.HostWindow) bool { return true },
	})
	win.Show()
	win.RenderNow()

	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, win.Raster().Image()); err != nil {
			log.Fatal(err)
		}
		f.Close()
	}

	fmt.Printf("panel=%d,%d,%d,%d collapsed=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d\n",
		panel.X, panel.Y, panel.W, panel.H, collapsed.X, collapsed.Y, collapsed.W, collapsed.H,
		tabs.X, tabs.Y, tabs.W, tabs.H, scroll.X, scroll.Y, scroll.W, scroll.H)
	fmt.Printf("button=%d,%d,%d,%d check=%d,%d,%d,%d toggle=%d,%d,%d,%d progress=%d,%d,%d,%d\n",
		btn.X, btn.Y, btn.W, btn.H, cb.X, cb.Y, cb.W, cb.H, tg.X, tg.Y, tg.W, tg.H,
		progress.X, progress.Y, progress.W, progress.H)
	fmt.Printf("number=%d,%d,%d,%d slider=%d,%d,%d,%d text=%d,%d,%d,%d dropdown=%d,%d,%d,%d\n",
		num.X, num.Y, num.W, num.H, slider.X, slider.Y, slider.W, slider.H,
		text.X, text.Y, text.W, text.H, dropdown.X, dropdown.Y, dropdown.W, dropdown.H)
	fmt.Printf("swatch=%d,%d,%d,%d scrollbar=%d,%d,%d,%d\n",
		swatch.X, swatch.Y, swatch.W, swatch.H, sb.X, sb.Y, sb.W, sb.H)

	th := kit.ActiveTheme()
	px := win.Raster().Pixels()
	width := win.Raster().Width()
	pixel := func(x, y int) uint32 { return px[y*width+x] }
	failed := 0
	check := func(name string, x, y int, want [4]uint8) {
		got := pixel(x, y)
		ok := near(got, want, 2)
		gr, gg, gb := rgb(got)
		fmt.Printf("check %-18s at %d,%d: %d,%d,%d want %d,%d,%d %v\n",
			name, x, y, gr, gg, gb, want[0], want[1], want[2], ok)
		if !ok {
			failed++
		}
	}

	check("region background", 5, H-20, th.RegionBg)
	check("panel header", panel.X+panel.W-kit.Unit()/2, panel.Y+5, th.PanelHeader)
	check("progress fill", progress.X+progress.W/4, progress.Y+progress.H/2, th.Progress.InnerSel)
	check("progress track", progress.X+progress.W*9/10, progress.Y+progress.H/2, th.Progress.Inner)
	check("checkbox selected", cb.X+kit.Unit()/2, cb.Y+cb.H/2, th.Option.InnerSel)

	lw := int(kit.NewRenderer().TextWidth("Color", false)) + 2*kit.Pad()
	swX := swatch.X + lw + (swatch.W-lw)/4
	c := [4]float32{0.2, 0.5, 0.9, 1}
	wantSwatch := [4]uint8{
		uint8(c[0]*255 + 0.5), uint8(c[1]*255 + 0.5), uint8(c[2]*255 + 0.5), 255,
	}
	check("swatch color", swX, swatch.Y+swatch.H/2, wantSwatch)

	sbY := sb.Y + 1 + int(0.375*float64(sb.H-3))
	check("scrollbar thumb", sb.X+sb.W/2, sbY, th.Scroll.Item)

	fmt.Printf("raster=%dx%d checks=%d failed=%d\n",
		win.Raster().Width(), win.Raster().Height(), 7, failed)
	if failed > 0 {
		log.Fatalf("%d pixel checks failed", failed)
	}
	if *dump != "" {
		fmt.Printf("wrote %s\n", *dump)
	}

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("closed frames=%d\n", win.Frames())
}

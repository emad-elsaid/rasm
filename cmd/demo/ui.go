// UI demo: the kit demo scene rebuilt entirely through the declarative
// ui package, in a live X11 window. Writes the raster and checks theme
// colours at known nodes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoscene"
	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	dropdownw "github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	progressw "github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	scrollw "github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	sliderw "github.com/emad-elsaid/bui-go/kit/widgets/slider"
	swatchw "github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	tabsw "github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
)

func uiDemo(timeout time.Duration, dump string) error {
	const W, H = 480, 360
	kit.SetAnimations(false)

	scene := buildUI()
	ctx := kit.NewContext(scene.Root)
	menu.Bind(ctx)
	defer kit.Unbind(ctx)

	if !host.Supported() {
		return errors.New("no X11 display (set DISPLAY)")
	}
	win, err := host.NewWindow("BUI Go ui demo", ctx, W, H)
	if err != nil {
		return errors.New("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, kit.HostWindow) bool { return true },
	})
	win.Show()
	win.RenderNow()

	if dump != "" {
		f, err := os.Create(dump)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		if err := png.Encode(f, win.Raster().Image()); err != nil {
			return err
		}
	}

	printLayout(scene)
	if err := checkUI(win, scene, H); err != nil {
		return err
	}
	if dump != "" {
		fmt.Printf("wrote %s\n", dump)
	}

	if timeout > 0 {
		win.RunFor(timeout)
	} else {
		win.Run()
	}
	fmt.Printf("closed frames=%d\n", win.Frames())

	return nil
}

func buildUI() demoscene.Scene {
	fixed := kit.Opt{Fixed: true}

	pageA := column.New(column.Opt{}, label.New("page A content", label.Opt{}))
	pageB := column.New(column.Opt{}, label.New("page B content", label.Opt{}))
	tabs := tabsw.New([]tabsw.Tab{
		{Title: "Tab A", Page: pageA},
		{Title: "Tab B", Page: pageB},
	}, tabsw.Opt{})

	rows := column.New(column.Opt{})
	for i := range 6 {
		rows.Add(label.New(fmt.Sprintf("scroll row %d", i+1), label.Opt{}))
	}
	scroll := scrollw.New(rows, scrollw.Opt{Rows: new(3.0)})

	btn := button.New("Button", button.Opt{Opt: fixed})
	cb := checkbox.New("Check", true, checkbox.Opt{Opt: fixed})
	tg := toggle.New("Toggle", true, toggle.Opt{Opt: fixed})
	dec := decorator.New(true, decorator.Opt{Opt: fixed})
	leafRow := row.New(row.Opt{}, btn, cb, tg, dec)

	progress := progressw.New(0.6, progressw.Opt{Text: "60%"})

	num := number.New("", 42, number.Opt{Opt: fixed, Min: new(0.0), Max: new(100.0)})
	slider := sliderw.New("", 0.4, sliderw.Opt{Opt: fixed})
	text := text.New("", "Type here", text.Opt{Opt: fixed})
	dropdown := dropdownw.New("", []string{"Choice"}, "Choice", dropdownw.Opt{
		Opt: fixed,
	})
	valueRow := row.New(row.Opt{}, num, slider, text, dropdown)

	swatch := swatchw.New("Color", kit.Color{0.2, 0.5, 0.9, 0.6}, swatchw.Opt{Opt: fixed})
	swatchRow := row.New(row.Opt{}, swatch)

	firstPanel := panel.New("First Panel", panel.Opt{}, label.New("A label in the first panel", label.Opt{}),
		tabs,
		scroll,
		leafRow,
		progress,
		valueRow,
		swatchRow,
	)

	collapsed := panel.New("Collapsed", panel.Opt{Collapsed: true},
		label.New("hidden body", label.Opt{}))

	sb := scrollbar.New(scrollbar.Opt{Opt: fixed, First: 0.25, Last: 0.5})
	sbRow := row.New(row.Opt{}, sb)

	root := column.New(column.Opt{}, firstPanel, collapsed, sbRow)

	return demoscene.Scene{
		Root:      root,
		Panel:     firstPanel,
		Tabs:      tabs,
		Scroll:    scroll,
		Button:    btn,
		Check:     cb,
		Toggle:    tg,
		Decorator: dec,
		Progress:  progress,
		Number:    num,
		Slider:    slider,
		Text:      text,
		Dropdown:  dropdown,
		Swatch:    swatch,
		Collapsed: collapsed,
		Scrollbar: sb,
	}
}

func printLayout(scene demoscene.Scene) {
	fmt.Printf(
		"panel=%d,%d,%d,%d collapsed=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d\n",
		scene.Panel.X,
		scene.Panel.Y,
		scene.Panel.W,
		scene.Panel.H,
		scene.Collapsed.X,
		scene.Collapsed.Y,
		scene.Collapsed.W,
		scene.Collapsed.H,
		scene.Tabs.X,
		scene.Tabs.Y,
		scene.Tabs.W,
		scene.Tabs.H,
		scene.Scroll.X,
		scene.Scroll.Y,
		scene.Scroll.W,
		scene.Scroll.H,
	)
	fmt.Printf(
		"button=%d,%d,%d,%d check=%d,%d,%d,%d toggle=%d,%d,%d,%d progress=%d,%d,%d,%d\n",
		scene.Button.X,
		scene.Button.Y,
		scene.Button.W,
		scene.Button.H,
		scene.Check.X,
		scene.Check.Y,
		scene.Check.W,
		scene.Check.H,
		scene.Toggle.X,
		scene.Toggle.Y,
		scene.Toggle.W,
		scene.Toggle.H,
		scene.Progress.X,
		scene.Progress.Y,
		scene.Progress.W,
		scene.Progress.H,
	)
	fmt.Printf(
		"number=%d,%d,%d,%d slider=%d,%d,%d,%d text=%d,%d,%d,%d dropdown=%d,%d,%d,%d\n",
		scene.Number.X,
		scene.Number.Y,
		scene.Number.W,
		scene.Number.H,
		scene.Slider.X,
		scene.Slider.Y,
		scene.Slider.W,
		scene.Slider.H,
		scene.Text.X,
		scene.Text.Y,
		scene.Text.W,
		scene.Text.H,
		scene.Dropdown.X,
		scene.Dropdown.Y,
		scene.Dropdown.W,
		scene.Dropdown.H,
	)
	fmt.Printf(
		"swatch=%d,%d,%d,%d scrollbar=%d,%d,%d,%d\n",
		scene.Swatch.X,
		scene.Swatch.Y,
		scene.Swatch.W,
		scene.Swatch.H,
		scene.Scrollbar.X,
		scene.Scrollbar.Y,
		scene.Scrollbar.W,
		scene.Scrollbar.H,
	)
}

func checkUI(win kit.HostWindow, scene demoscene.Scene, height int) error {
	th := kit.ActiveTheme()
	r := win.Raster()
	failed := 0
	check := func(name string, x, y int, want [4]uint8) {
		got := demoutil.Px(r, x, y)
		ok := demoutil.Near(got, want, 2)
		gr, gg, gb := demoutil.RGB(got)
		fmt.Printf("check %-18s at %d,%d: %d,%d,%d want %d,%d,%d %v\n",
			name, x, y, gr, gg, gb, want[0], want[1], want[2], ok)
		if !ok {
			failed++
		}
	}

	check("region background", 5, height-20, th.RegionBg)
	check("panel header", scene.Panel.X+scene.Panel.W-kit.Unit()/2, scene.Panel.Y+5, th.PanelHeader)
	check(
		"progress fill",
		scene.Progress.X+scene.Progress.W/4,
		scene.Progress.Y+scene.Progress.H/2,
		th.Progress.InnerSel,
	)
	check(
		"progress track",
		scene.Progress.X+scene.Progress.W*9/10,
		scene.Progress.Y+scene.Progress.H/2,
		th.Progress.Inner,
	)
	check("checkbox selected", scene.Check.X+kit.Unit()/2, scene.Check.Y+scene.Check.H/2, th.Option.InnerSel)

	lw := int(kit.NewRenderer().TextWidth("Color", false)) + 2*kit.Pad()
	swX := scene.Swatch.X + lw + (scene.Swatch.W-lw)/4
	c := [4]float32{0.2, 0.5, 0.9, 1}
	wantSwatch := [4]uint8{
		uint8(c[0]*255 + 0.5), uint8(c[1]*255 + 0.5), uint8(c[2]*255 + 0.5), 255,
	}
	check("swatch color", swX, scene.Swatch.Y+scene.Swatch.H/2, wantSwatch)

	sbY := scene.Scrollbar.Y + 1 + int(0.375*float64(scene.Scrollbar.H-3))
	check("scrollbar thumb", scene.Scrollbar.X+scene.Scrollbar.W/2, sbY, th.Scroll.Item)

	fmt.Printf("raster=%dx%d checks=%d failed=%d\n",
		win.Raster().Width(), win.Raster().Height(), 7, failed)
	if failed > 0 {
		return fmt.Errorf("%d pixel checks failed", failed)
	}

	return nil
}

// SPDX-License-Identifier: GPL-3.0-or-later

// UI demo: the toolkit demo scene rebuilt entirely through the declarative
// ui package, in a live X11 window. Writes the raster and checks theme
// colours at known nodes.

package main

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoscene"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func uiDemo(timeout time.Duration, dump string) error {
	const W, H = 480, 360

	scene := buildUI()
	ctx := rasm.NewContext(scene.Root)
	ctx.SetAnimations(false)
	menu.Bind(ctx)

	defer rasm.Unbind(ctx)

	if !host.Supported() {
		return errors.New("no X11 display (set DISPLAY)")
	}

	win, err := host.NewWindow("Rasm ui demo", ctx, W, H)
	if err != nil {
		return errors.New("cannot open an X11 window")
	}
	defer win.Free()

	win.SetCallbacks(rasm.WindowCallbacks{
		OnClose: func(any, rasm.HostWindow) bool { return true },
	})
	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	if dump != "" {
		if err := demoutil.DumpRaster(win.Raster(), dump); err != nil {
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

	if err := win.RunFor(timeout); err != nil {
		log.Print(err)
	}

	fmt.Printf("closed frames=%d\n", win.Frames())

	return nil
}

func buildUI() demoscene.Scene {
	tabView := buildTabs()
	scroller := buildScroll()

	btn := rasm.Init(&button.Button{String: "Button"})
	cb := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Check"}, Value: 1})
	tg := rasm.Init(&toggle.Toggle{Label: text.Text{String: "Toggle"}, Value: 1})
	dec := rasm.Init(&decorator.Decorator{Value: 1})
	leafRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{btn, cb, tg, dec}})

	progressWidget := rasm.Init(&progress.Progress{Factor: 0.6, String: "60%"})

	num := rasm.Init(&number.Number{Value: 42, Vmin: 0.0, HasMin: true, Vmax: 100.0, HasMax: true})
	sliderWidget := rasm.Init(&slider.Slider{Value: 0.4})
	field := rasm.Init(&textfield.TextField{Text: "Type here"})
	dropdownWidget := rasm.Init(&dropdown.Dropdown{Items: []string{"Choice"}, Initial: "Choice"})
	valueRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{num, sliderWidget, field, dropdownWidget}})

	swatchWidget := &swatch.Swatch{Label: text.Text{String: "Color"}, Color: colors.Color{0.2, 0.5, 0.9, 0.6}}
	swatchRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{swatchWidget}})

	firstPanel := rasm.Init(&panel.Panel{
		Title: text.Text{String: "First Panel"},
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "A label in the first panel"}),
			tabView, scroller, leafRow, progressWidget, valueRow, swatchRow,
		},
	})

	collapsed := rasm.Init(&panel.Panel{
		Title:     text.Text{String: "Collapsed"},
		Collapsed: true,
		Content:   []rasm.Widget{rasm.Init(&text.Text{String: "hidden body"})},
	})

	sb := rasm.Init(&scrollbar.Scrollbar{Value: 0.25, Factor: 0.5})
	sbRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{sb}})

	root := rasm.Init(&column.Column{Content: []rasm.Widget{firstPanel, collapsed, sbRow}})

	return demoscene.Scene{
		Root:      root,
		Panel:     firstPanel,
		Tabs:      tabView,
		Scroll:    scroller,
		Button:    btn,
		Check:     cb,
		Toggle:    tg,
		Decorator: dec,
		Progress:  progressWidget,
		Number:    num,
		Slider:    sliderWidget,
		Text:      field,
		Dropdown:  dropdownWidget,
		Swatch:    swatchWidget,
		Collapsed: collapsed,
		Scrollbar: sb,
	}
}

func buildTabs() *tabs.Tabs {
	pageA := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "page A content"})}})
	pageB := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "page B content"})}})

	return rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{Title: "Tab A", Page: pageA},
			{Title: "Tab B", Page: pageB},
		},
	})
}

func buildScroll() *scroll.Scroll {
	rows := rasm.Init(&column.Column{})
	for i := range 6 {
		rows.Add(rasm.Init(&text.Text{String: fmt.Sprintf("scroll row %d", i+1)}))
	}

	return rasm.Init(&scroll.Scroll{Content: rows, HeightUnits: 3.0})
}

func printLayout(scene demoscene.Scene) {
	fmt.Printf(
		"panel=%d,%d,%d,%d collapsed=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d\n",
		scene.Panel.Box().X, scene.Panel.Box().Y, scene.Panel.Box().W, scene.Panel.Box().H,
		scene.Collapsed.Box().X, scene.Collapsed.Box().Y, scene.Collapsed.Box().W, scene.Collapsed.Box().H,
		scene.Tabs.Box().X, scene.Tabs.Box().Y, scene.Tabs.Box().W, scene.Tabs.Box().H,
		scene.Scroll.Box().X, scene.Scroll.Box().Y, scene.Scroll.Box().W, scene.Scroll.Box().H,
	)
	fmt.Printf(
		"button=%d,%d,%d,%d check=%d,%d,%d,%d toggle=%d,%d,%d,%d progress=%d,%d,%d,%d\n",
		scene.Button.Box().X, scene.Button.Box().Y, scene.Button.Box().W, scene.Button.Box().H,
		scene.Check.Box().X, scene.Check.Box().Y, scene.Check.Box().W, scene.Check.Box().H,
		scene.Toggle.Box().X, scene.Toggle.Box().Y, scene.Toggle.Box().W, scene.Toggle.Box().H,
		scene.Progress.Box().X, scene.Progress.Box().Y, scene.Progress.Box().W, scene.Progress.Box().H,
	)
	fmt.Printf(
		"number=%d,%d,%d,%d slider=%d,%d,%d,%d text=%d,%d,%d,%d dropdown=%d,%d,%d,%d\n",
		scene.Number.Box().X, scene.Number.Box().Y, scene.Number.Box().W, scene.Number.Box().H,
		scene.Slider.Box().X, scene.Slider.Box().Y, scene.Slider.Box().W, scene.Slider.Box().H,
		scene.Text.Box().X, scene.Text.Box().Y, scene.Text.Box().W, scene.Text.Box().H,
		scene.Dropdown.Box().X, scene.Dropdown.Box().Y, scene.Dropdown.Box().W, scene.Dropdown.Box().H,
	)
	fmt.Printf(
		"swatch=%d,%d,%d,%d scrollbar=%d,%d,%d,%d\n",
		scene.Swatch.Box().X, scene.Swatch.Box().Y, scene.Swatch.Box().W, scene.Swatch.Box().H,
		scene.Scrollbar.Box().X, scene.Scrollbar.Box().Y, scene.Scrollbar.Box().W, scene.Scrollbar.Box().H,
	)
}

func checkUI(win rasm.HostWindow, scene demoscene.Scene, height int) error {
	th := win.Renderer().ThemeSnapshot()
	r := win.Raster()
	failed := 0
	check := func(name string, x, y int, want color.NRGBA) {
		got := demoutil.Px(r, x, y)
		ok := demoutil.Near(got, want, 2)
		gr, gg, gb := demoutil.RGB(got)
		fmt.Printf("check %-18s at %d,%d: %d,%d,%d want %d,%d,%d %v\n",
			name, x, y, gr, gg, gb, want.R, want.G, want.B, ok)

		if !ok {
			failed++
		}
	}

	check("region background", 5, height-20, th.RegionBg)
	check("panel header", scene.Panel.Box().X+scene.Panel.Box().W-rasm.Unit()/2, scene.Panel.Box().Y+5, th.PanelHeader)
	check(
		"progress fill",
		scene.Progress.Box().X+scene.Progress.Box().W/4,
		scene.Progress.Box().Y+scene.Progress.Box().H/2,
		th.Progress.InnerSel,
	)
	check(
		"progress track",
		scene.Progress.Box().X+scene.Progress.Box().W*9/10,
		scene.Progress.Box().Y+scene.Progress.Box().H/2,
		th.Progress.Inner,
	)
	check(
		"checkbox selected",
		scene.Check.Box().X+rasm.Unit()/2,
		scene.Check.Box().Y+scene.Check.Box().H/2,
		th.Option.InnerSel,
	)

	lw := int(rasm.NewRenderer().TextWidth("Color", false)) + 2*rasm.Pad()
	swX := scene.Swatch.Box().X + lw + (scene.Swatch.Box().W-lw)/4
	c := [4]float32{0.2, 0.5, 0.9, 1}
	wantSwatch := color.NRGBA{
		uint8(c[0]*255 + 0.5), uint8(c[1]*255 + 0.5), uint8(c[2]*255 + 0.5), 255,
	}
	check("swatch color", swX, scene.Swatch.Box().Y+scene.Swatch.Box().H/2, wantSwatch)

	sbY := scene.Scrollbar.Box().Y + 1 + int(0.375*float64(scene.Scrollbar.Box().H-3))
	check("scrollbar thumb", scene.Scrollbar.Box().X+scene.Scrollbar.Box().W/2, sbY, th.Scroll.Item)

	fmt.Printf("raster=%dx%d checks=%d failed=%d\n",
		win.Raster().Width(), win.Raster().Height(), 7, failed)

	if failed > 0 {
		return fmt.Errorf("%d pixel checks failed", failed)
	}

	return nil
}

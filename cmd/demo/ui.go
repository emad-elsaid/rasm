// SPDX-License-Identifier: GPL-3.0-or-later

// UI demo: the toolkit demo scene rebuilt entirely through the declarative
// ui package, in a live X11 window. Writes the raster and checks theme
// colours at known nodes.

package main

import (
	"errors"
	"fmt"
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

	btn := rasm.Init(&button.Button{Caption: text.Text{Text: "Button"}})
	cb := rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Check"}, Value: 1})
	tg := rasm.Init(&toggle.Toggle{Label: text.Text{Text: "Toggle"}, Value: 1})
	dec := rasm.Init(&decorator.Decorator{Value: 1})
	leafRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{btn, cb, tg, dec}})

	progressWidget := rasm.Init(&progress.Progress{Factor: 0.6, Caption: text.Text{Text: "60%"}})

	num := rasm.Init(&number.Number{Value: 42, Vmin: 0.0, HasMin: true, Vmax: 100.0, HasMax: true})
	sliderWidget := rasm.Init(&slider.Slider{Value: 0.4})
	field := rasm.Init(&textfield.TextField{Text: "Type here"})
	dropdownWidget := rasm.Init(&dropdown.Dropdown{Items: []string{"Choice"}, Initial: "Choice"})
	valueRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{num, sliderWidget, field, dropdownWidget}})

	swatchWidget := rasm.Init(&swatch.Swatch{Label: text.Text{Text: "Color"}, Color: colors.Color{0.2, 0.5, 0.9, 0.6}})
	swatchRow := rasm.Init(&flex.Flex{Content: []rasm.Widget{swatchWidget}})

	firstPanel := rasm.Init(&panel.Panel{
		Title: text.Text{Text: "First Panel"},
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "A label in the first panel"}),
			tabView, scroller, leafRow, progressWidget, valueRow, swatchRow,
		},
	})

	collapsed := rasm.Init(&panel.Panel{
		Title:     text.Text{Text: "Collapsed"},
		Collapsed: true,
		Content:   []rasm.Widget{rasm.Init(&text.Text{Text: "hidden body"})},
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
	pageA := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{Text: "page A content"})}})
	pageB := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{Text: "page B content"})}})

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
		rows.Add(rasm.Init(&text.Text{Text: fmt.Sprintf("scroll row %d", i+1)}))
	}

	return rasm.Init(&scroll.Scroll{Content: rows, HeightUnits: 3.0})
}

func printLayout(scene demoscene.Scene) {
	fmt.Printf(
		"panel=%d,%d,%d,%d collapsed=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d\n",
		scene.Panel.X, scene.Panel.Y, scene.Panel.W, scene.Panel.H,
		scene.Collapsed.X, scene.Collapsed.Y, scene.Collapsed.W, scene.Collapsed.H,
		scene.Tabs.X, scene.Tabs.Y, scene.Tabs.W, scene.Tabs.H,
		scene.Scroll.X, scene.Scroll.Y, scene.Scroll.W, scene.Scroll.H,
	)
	fmt.Printf(
		"button=%d,%d,%d,%d check=%d,%d,%d,%d toggle=%d,%d,%d,%d progress=%d,%d,%d,%d\n",
		scene.Button.X, scene.Button.Y, scene.Button.W, scene.Button.H,
		scene.Check.X, scene.Check.Y, scene.Check.W, scene.Check.H,
		scene.Toggle.X, scene.Toggle.Y, scene.Toggle.W, scene.Toggle.H,
		scene.Progress.X, scene.Progress.Y, scene.Progress.W, scene.Progress.H,
	)
	fmt.Printf(
		"number=%d,%d,%d,%d slider=%d,%d,%d,%d text=%d,%d,%d,%d dropdown=%d,%d,%d,%d\n",
		scene.Number.X, scene.Number.Y, scene.Number.W, scene.Number.H,
		scene.Slider.X, scene.Slider.Y, scene.Slider.W, scene.Slider.H,
		scene.Text.X, scene.Text.Y, scene.Text.W, scene.Text.H,
		scene.Dropdown.X, scene.Dropdown.Y, scene.Dropdown.W, scene.Dropdown.H,
	)
	fmt.Printf(
		"swatch=%d,%d,%d,%d scrollbar=%d,%d,%d,%d\n",
		scene.Swatch.X, scene.Swatch.Y, scene.Swatch.W, scene.Swatch.H,
		scene.Scrollbar.X, scene.Scrollbar.Y, scene.Scrollbar.W, scene.Scrollbar.H,
	)
}

func checkUI(win rasm.HostWindow, scene demoscene.Scene, height int) error {
	th := win.Renderer().ThemeSnapshot()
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
	check("panel header", scene.Panel.X+scene.Panel.W-rasm.Unit()/2, scene.Panel.Y+5, th.PanelHeader)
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
	check("checkbox selected", scene.Check.X+rasm.Unit()/2, scene.Check.Y+scene.Check.H/2, th.Option.InnerSel)

	lw := int(rasm.NewRenderer().TextWidth("Color", false)) + 2*rasm.Pad()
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

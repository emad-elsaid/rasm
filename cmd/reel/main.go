// SPDX-License-Identifier: GPL-3.0-or-later

// Command reel runs the interactive scenes from the zrowui launch video in Rasm.
package main

import (
	"flag"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
)

const (
	width  = 1200
	height = 740
	night  = 0x0d0e1c
	panel  = 0x1d1a33
	white  = 0xf6f3ff
	muted  = 0xadaac8
	coral  = 0xff916c
	mint   = 0x85e0b5
	gold   = 0xffce81
	violet = 0xad8afa
	pink   = 0xe36a9c
)

func main() {
	scene := flag.String("scene", "log", "log, cells, cards, counter, motion, shaders or studio")
	style := flag.String("style", "", "watch a counter style JSON file")
	dump := flag.String("dump", "", "render one headless frame to a PNG and exit")
	timeout := flag.Duration("timeout", 0, "close the window after this duration")

	flag.Parse()

	if err := run(*scene, *style, *dump, *timeout); err != nil {
		log.Fatal(err)
	}
}

func run(scene, style, dump string, timeout time.Duration) error {
	var trace rasm.Trace

	root, err := reel(scene, style, &trace)
	if err != nil {
		return err
	}

	a := app.New()
	defer a.Close()

	t := palette()
	win := a.NewWindowWith("Rasm • Reel", [2]int{width, height}, app.Opts{Theme: &t}, root)

	win.Ctx.Trace = &trace
	win.Ctx.OnRenderError = func(err error) { log.Print(err) }

	if dump != "" {
		var renderErr error

		win.Ctx.OnRenderError = func(err error) { renderErr = err }
		if _, err := win.Render(width, height, true); err != nil {
			return err
		}

		if renderErr != nil {
			return renderErr
		}

		return demoutil.DumpRaster(win.Raster, dump)
	}

	return a.RunFor(timeout)
}

func reel(scene, style string, trace *rasm.Trace) (*frame.Frame, error) {
	names := []string{"Log", "Cells", "Cards", "Counter", "Motion", "Shaders", "Studio"}
	index := slices.IndexFunc(names, func(s string) bool { return strings.EqualFold(s, scene) })

	if index < 0 {
		return nil, fmt.Errorf("unknown scene %q: choose %s", scene, strings.Join(names, ", "))
	}

	root := rasm.Init(&frame.Frame{})
	place(root, &sky{}, 0, 0, 1100, 600)
	place(root, label("rasm", 1.65, coral), 50, 15, 85, 32)

	var cells, cards frameTimes

	pages := []rasm.Widget{
		logPage(), gridPage(false, &cells), gridPage(true, &cards), counterPage(style),
		motionPage(), shaderPage(), studioPage(),
	}
	for _, page := range pages {
		place(root, page, 48, 62, 1004, 506)
	}

	switcher(root, names, index, 183, 15, 869, func(next int) {
		for i, page := range pages {
			rasm.BaseOf(page).SetVisible(i == next)
		}

		switch names[next] {
		case "Cells":
			trace.Phase = cells.phase
		case "Cards":
			trace.Phase = cards.phase
		default:
			trace.Phase = nil
		}
	})

	return root, nil
}

func palette() theme.Theme {
	t := theme.DarkTheme()

	t.NoTextShadow = true
	t.Regular = theme.WCol{
		Inner: rgb(0x282640).Bytes(), InnerSel: rgb(0x584576).Bytes(),
		Text: rgb(white).Bytes(), TextSel: rgb(white).Bytes(),
		Roundness: .75, BorderExtra: -1, NoEmboss: 1,
	}
	t.Numslider = t.Regular
	t.Numslider.Item = rgb(0x644d91).Bytes()
	t.Textfield.Inner = rgb(night).Bytes()

	return t
}

func rgb(hex int) colors.Color {
	return colors.RGBA([4]byte{byte(hex >> 16 & 255), byte(hex >> 8 & 255), byte(hex & 255), 255})
}

func mix(a, b colors.Color, t float32) colors.Color {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}

	return a
}

func surface(color int) *frame.Frame {
	return rasm.Init(&frame.Frame{BackgroundColor: rgb(color)})
}

// Each scene uses the same 1100 × 600 design space.
func place(parent *frame.Frame, child rasm.Widget, x, y, w, h float32) {
	parent.Add(child)
	parent.SetChildLayout(child, frame.Item{
		Manager: frame.GeomPlace, Relx: x / 1100, Rely: y / 600, Relwidth: w / 1100, Relheight: h / 600,
	})
}

func label(s string, scale float32, color int) *text.Text {
	ink := rgb(color)
	l := rasm.Init(&text.Text{String: s, Color: &ink, Bold: scale > 1.1})

	l.FontScale = scale

	return l
}

func action(s string, click func()) *button.Button {
	return rasm.Init(&button.Button{String: s, Bold: true, OnClick: click})
}

func switcher(parent *frame.Frame, names []string, selected int, x, y, width float32, show func(int)) {
	tabs := make([]*button.Button, len(names))
	selectTab := func(next int) {
		for i, tab := range tabs {
			tab.SetEmboss(next == i)
			tab.SetColor(rgb(muted))
		}

		tabs[next].SetColor(rgb(coral))
		show(next)
	}
	step := width / float32(len(names))

	for i, name := range names {
		tabs[i] = action(name, func() { selectTab(i) })
		place(parent, tabs[i], x+float32(i)*step, y, step-4, 34)
	}

	selectTab(selected)
}

func control(name string, value, low, high float64, change func(float64)) *slider.Slider {
	return rasm.Init(&slider.Slider{
		Label: text.Text{String: name}, Value: value, Defval: value, DefaultSet: true,
		Vmin: low, Vmax: high, Precision: 2, OnChange: change,
	})
}

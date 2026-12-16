// Window demo: the kit demo tree in a real X11 window; -timeout 0 waits for close.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
)

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	const W, H = 480, 360
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.ContextMenuOpener = menus.OpenMenu
	kit.SetAnimations(false)

	p1 := panel.NewPanel().BaseWidget()
	p1.Text = "First Panel"
	body := p1.Body
	body.Add(demoutil.Label("A label in the first panel"))

	tabs := panel.NewTabs().BaseWidget()
	tabs.Items.V = []string{"Tab A", "Tab B"}
	pageA := kit.NewColumn().BaseWidget()
	pageA.Add(demoutil.Label("page A content"))
	pageB := kit.NewColumn().BaseWidget()
	pageB.Add(demoutil.Label("page B content"))
	tabs.Add(pageA)
	tabs.Add(pageB)
	body.Add(tabs)

	sc := kit.NewScroll().BaseWidget()
	sc.Rows = 3
	tall := kit.NewColumn().BaseWidget()
	for i := 0; i < 6; i++ {
		tall.Add(demoutil.Label(fmt.Sprintf("scroll row %d", i+1)))
	}
	sc.Add(tall)
	body.Add(sc)

	leafRow := kit.NewRow().BaseWidget()
	btn := controls.NewButton().BaseWidget()
	btn.Text = "Button"
	btn.Weight = 0
	cb := controls.NewCheckbox().BaseWidget()
	cb.Label = "Check"
	cb.Value = 1
	cb.Weight = 0
	tg := controls.NewToggle().BaseWidget()
	tg.Label = "Toggle"
	tg.Value = 1
	tg.Weight = 0
	dec := controls.NewDecorator().BaseWidget()
	dec.Value = 1
	dec.Weight = 0
	leafRow.Add(btn)
	leafRow.Add(cb)
	leafRow.Add(tg)
	leafRow.Add(dec)
	body.Add(leafRow)

	pr := meter.NewProgress().BaseWidget()
	pr.Factor = 0.6
	pr.Text = "60%"
	body.Add(pr)

	valueRow := kit.NewRow().BaseWidget()
	num := number.NewNumber().BaseWidget()
	num.SetMin(0)
	num.SetMax(100)
	num.Value = 42
	num.Weight = 0
	sl := number.NewSlider().BaseWidget()
	sl.SetMin(0)
	sl.SetMax(1)
	sl.Value = 0.4
	sl.Weight = 0
	tx := text.NewText().BaseWidget()
	tx.Text = "Type here"
	tx.Weight = 0
	dd := menus.NewDropdown().BaseWidget()
	dd.Items.V = []string{"Choice"}
	dd.Weight = 0
	sw := colorpicker.NewSwatch().BaseWidget()
	sw.Label = "Color"
	sw.Color = [4]float32{0.2, 0.5, 0.9, 0.6}
	sw.Weight = 0
	valueRow.Add(num)
	valueRow.Add(sl)
	valueRow.Add(tx)
	valueRow.Add(dd)
	body.Add(valueRow)
	swRow := kit.NewRow().BaseWidget()
	swRow.Add(sw)
	body.Add(swRow)
	root.Add(p1)

	p2 := panel.NewPanel().BaseWidget()
	p2.Text = "Collapsed"
	p2.Flags |= kit.NFCollapsed
	p2.Body.Add(demoutil.Label("hidden body"))
	root.Add(p2)

	sb := kit.NewScrollbar().BaseWidget()
	sb.HeightUnits = 6
	sb.Weight = 0
	sb.Value, sb.Factor = 0.25, 0.5
	row := kit.NewRow().BaseWidget()
	row.Add(sb)
	root.Add(row)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := host.NewWindow("BUI Go window demo", ctx, W, H)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, kit.HostWindow) bool { return true },
		OnFocus: func(_ any, _ kit.HostWindow, active bool) {
			fmt.Printf("focus=%v\n", active)
		},
	})
	win.Show()
	win.RenderNow()
	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, win.Raster().Image()); err != nil {
			_ = f.Close()
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}
	px := win.Raster().Pixels()
	fmt.Printf("raster=%dx%d bg=%08x progress=%08x\n", win.Raster().Width(), win.Raster().Height(),
		px[10*win.Raster().Width()+10], px[196*win.Raster().Width()+200])

	w, h := win.GetSize()
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), w, h, win.Frames())
	fmt.Printf("panel1=%d,%d,%d,%d progress=%d,%d,%d,%d button=%d,%d,%d,%d\n",
		p1.X, p1.Y, p1.W, p1.H, pr.X, pr.Y, pr.W, pr.H,
		btn.X, btn.Y, btn.W, btn.H)

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("closed frames=%d\n", win.Frames())
}

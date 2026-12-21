// Window demo: the toolkit demo tree in a real X11 window; -timeout 0 waits for close.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoscene"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	const W, H = 480, 360

	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	rasm.SetAnimations(false)

	scene := demoscene.Build(root)

	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}

	win, err := host.NewWindow("Rasm window demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
	}
	defer win.Free()

	win.SetCallbacks(rasm.WindowCallbacks{
		OnClose: func(any, rasm.HostWindow) bool { return true },
		OnFocus: func(_ any, _ rasm.HostWindow, active bool) {
			fmt.Printf("focus=%v\n", active)
		},
	})
	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	if dump != "" {
		if err := demoutil.DumpRaster(win.Raster(), dump); err != nil {
			log.Print(err)

			return 1
		}
	}

	printScene(win, scene)

	if err := win.RunFor(timeout); err != nil {
		log.Print(err)
	}

	fmt.Printf("closed frames=%d\n", win.Frames())

	return 0
}

func printScene(win rasm.HostWindow, scene demoscene.Scene) {
	px := win.Raster().Pixels()
	fmt.Printf("raster=%dx%d bg=%08x progress=%08x\n", win.Raster().Width(), win.Raster().Height(),
		px[10*win.Raster().Width()+10], px[196*win.Raster().Width()+200])

	w, h := win.GetSize()
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), w, h, win.Frames())
	fmt.Printf(
		"panel1=%d,%d,%d,%d progress=%d,%d,%d,%d button=%d,%d,%d,%d\n",
		scene.Panel.X, scene.Panel.Y, scene.Panel.W, scene.Panel.H,
		scene.Progress.X, scene.Progress.Y, scene.Progress.W, scene.Progress.H,
		scene.Button.X, scene.Button.Y, scene.Button.W, scene.Button.H,
	)
}

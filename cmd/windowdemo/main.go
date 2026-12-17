// Window demo: the kit demo tree in a real X11 window; -timeout 0 waits for close.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoscene"
	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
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
	ctx := kit.NewContext(root)
	menu.Bind(ctx)
	kit.SetAnimations(false)

	scene := demoscene.Build(root)
	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}
	win, err := host.NewWindow("BUI Go window demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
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
	if dump != "" {
		if err := demoutil.DumpRaster(win.Raster(), dump); err != nil {
			log.Print(err)

			return 1
		}
	}
	px := win.Raster().Pixels()
	fmt.Printf("raster=%dx%d bg=%08x progress=%08x\n", win.Raster().Width(), win.Raster().Height(),
		px[10*win.Raster().Width()+10], px[196*win.Raster().Width()+200])

	w, h := win.GetSize()
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), w, h, win.Frames())
	fmt.Printf(
		"panel1=%d,%d,%d,%d progress=%d,%d,%d,%d button=%d,%d,%d,%d\n",
		scene.Panel.X,
		scene.Panel.Y,
		scene.Panel.W,
		scene.Panel.H,
		scene.Progress.X,
		scene.Progress.Y,
		scene.Progress.W,
		scene.Progress.H,
		scene.Button.X,
		scene.Button.Y,
		scene.Button.W,
		scene.Button.H,
	)

	if timeout > 0 {
		win.RunFor(timeout)
	} else {
		win.Run()
	}
	fmt.Printf("closed frames=%d\n", win.Frames())

	return 0
}

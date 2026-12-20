// Rasm demo: a real node tree rendered through Context.Render, for
// visual verification of the panel/tabs/scroll classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"log"
	"os"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoscene"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

func rasmDemo() {
	const W, H = 480, 360
	r := gpu.NewRaster(W, H)
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	rasm.SetAnimations(false)

	scene := demoscene.Build(root)
	if _, err := ctx.Render(r, W, H, true); err != nil {
		log.Fatal(err)
	}
	fmt.Printf(
		"panel1=%d,%d,%d,%d panel2=%d,%d,%d,%d tabs=%d,%d,%d,%d scroll=%d,%d,%d,%d sb=%d,%d,%d,%d\n",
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
		scene.Scrollbar.X,
		scene.Scrollbar.Y,
		scene.Scrollbar.W,
		scene.Scrollbar.H,
	)
	fmt.Printf(
		"button=%d,%d,%d,%d check=%d,%d,%d,%d toggle=%d,%d,%d,%d dec=%d,%d,%d,%d progress=%d,%d,%d,%d\n",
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
		scene.Decorator.X,
		scene.Decorator.Y,
		scene.Decorator.W,
		scene.Decorator.H,
		scene.Progress.X,
		scene.Progress.Y,
		scene.Progress.W,
		scene.Progress.H,
	)
	fmt.Printf(
		"number=%d,%d,%d,%d slider=%d,%d,%d,%d text=%d,%d,%d,%d dropdown=%d,%d,%d,%d swatch=%d,%d,%d,%d\n",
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
		scene.Swatch.X,
		scene.Swatch.Y,
		scene.Swatch.W,
		scene.Swatch.H,
	)
	img := r.Image()
	f, err := os.Create("/tmp/opencode/rasm-demo.png")
	if err != nil {
		panic(err)
	}
	defer func() { _ = f.Close() }()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
	fmt.Println("wrote /tmp/opencode/rasm-demo.png")
}

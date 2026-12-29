// SPDX-License-Identifier: GPL-3.0-or-later

// Rasm demo: a real node tree rendered through Context.Render, for
// visual verification of the panel/tabs/scroll classes.

package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoscene"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

func rasmDemo() {
	const W, H = 480, 360

	r := gpu.NewRaster(W, H)
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	ctx.SetAnimations(false)

	scene := demoscene.Build(root)

	if _, err := ctx.Render(r, W, H, true); err != nil {
		log.Fatal(err)
	}

	box := func(b rasm.Bounds) string { return fmt.Sprintf("%d,%d,%d,%d", b.X, b.Y, b.W, b.H) }
	fmt.Printf(
		"panel1=%s panel2=%s tabs=%s scroll=%s sb=%s\n",
		box(scene.Panel.Box()),
		box(scene.Collapsed.Box()),
		box(scene.Tabs.Box()),
		box(scene.Scroll.Box()),
		box(scene.Scrollbar.Box()),
	)
	fmt.Printf(
		"button=%s check=%s toggle=%s dec=%s progress=%s\n",
		box(scene.Button.Box()),
		box(scene.Check.Box()),
		box(scene.Toggle.Box()),
		box(scene.Decorator.Box()),
		box(scene.Progress.Box()),
	)
	fmt.Printf(
		"number=%s slider=%s text=%s dropdown=%s swatch=%s\n",
		box(scene.Number.Box()),
		box(scene.Slider.Box()),
		box(scene.Text.Box()),
		box(scene.Dropdown.Box()),
		box(scene.Swatch.Box()),
	)

	dumpDemo(r)
}

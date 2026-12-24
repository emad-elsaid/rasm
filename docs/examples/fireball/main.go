// SPDX-License-Identifier: GPL-3.0-or-later

// Command fireball animates a fire shader with a software fallback.
package main

import (
	_ "embed"

	"github.com/emad-elsaid/rasm/widgets/flex"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/docs/examples/fireball/fireball"
	"github.com/emad-elsaid/rasm/widgets/split"
)

// #region fireball
func main() {
	fire := fireball.New()
	root := split.New(fire, fire.Controls(), split.Opt{
		Factor: new(.64),
	})

	window := app.New().NewWindowWith(
		"fireball", [2]int{720, 420}, app.Opts{
			Padding: new(0),
			Spacing: new(0),
		}, root,
	)
	window.Root.SetItem(root, flex.Item{Grow: 1})
	example.Run(window)
}

// #endregion fireball

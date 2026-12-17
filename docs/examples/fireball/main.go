// SPDX-License-Identifier: GPL-3.0-or-later

// Command fireball animates a fire shader with a software fallback.
package main

import (
	_ "embed"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/docs/examples/fireball/fireball"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
)

// #region fireball
func main() {
	fire := fireball.New()
	root := split.New(fire, fire.Controls(), split.Opt{
		Factor: new(.64),
	})
	root.SetFill(true)
	example.Run(app.NewAppWith(
		"fireball", [2]int{720, 420}, app.AppOpts{
			Padding: new(0),
			Spacing: new(0),
		}, root,
	))
}

// #endregion fireball

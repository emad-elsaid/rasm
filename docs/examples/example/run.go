// SPDX-License-Identifier: GPL-3.0-or-later

package example

import (
	"fmt"
	"log"
	"os"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/column"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Run runs the example window's application and exits on failure.
func Run(window *app.Window) {
	if err := runAndClose(window.App()); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", window.Title, err)
		log.Fatal(err)
	}
}

func runAndClose(a *app.App) error {
	defer a.Close()

	return a.Run()
}

// ShowFilled gives a single example the remaining window height.
func ShowFilled(name string, w, h int, child rasm.Widget) {
	root := rasm.Init(&column.Column{Padding: 16, Items: []flex.Item{{Grow: 1}}, Content: []rasm.Widget{child}})
	Run(app.New().NewWindowWith(name, [2]int{w, h}, app.Opts{}, root))
}

// Show stacks children in a padded column.
func Show(name string, w, h int, children ...rasm.Widget) {
	root := rasm.Init(&column.Column{Padding: 16, Spacing: 10, Content: children})
	Run(app.New().NewWindowWith(name, [2]int{w, h}, app.Opts{}, root))
}

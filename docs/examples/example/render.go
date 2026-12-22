// SPDX-License-Identifier: GPL-3.0-or-later

package example

import (
	"fmt"
	"log"
	"os"

	"github.com/emad-elsaid/rasm/app"

	"github.com/emad-elsaid/rasm"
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

// Show wraps children in a padded app, then runs it.
func Show(name string, w, h int, children ...rasm.Widget) {
	Run(app.New().NewWindowWith(name, [2]int{w, h}, app.Opts{
		Padding: new(16),
		Spacing: new(10),
	}, children...))
}

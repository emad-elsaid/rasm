// SPDX-License-Identifier: GPL-3.0-or-later

package example

import (
	"fmt"
	"log"
	"os"

	"github.com/emad-elsaid/bui-go/kit/app"

	"github.com/emad-elsaid/bui-go/kit"
)

// Run opens app, closes it on return and exits on failure.
func Run(app *app.App) {
	if err := runAndClose(app); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", app.Title, err)
		log.Fatal(err)
	}
}

func runAndClose(app *app.App) error {
	defer app.Close()

	return app.Run()
}

// Show wraps children in a padded app, then runs it.
func Show(name string, w, h int, children ...kit.Widget) {
	Run(app.NewAppWith(name, [2]int{w, h}, app.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, children...))
}

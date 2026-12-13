// SPDX-License-Identifier: GPL-3.0-or-later

package example

import (
	"fmt"
	"log"
	"os"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

// Run opens app. Startup failures are fatal so an example cannot look
// successful when its window never opened.
func Run(app *ui.App) {
	if err := run(app); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", app.Title, err)
		log.Fatal(err)
	}
}

func run(app *ui.App) error {
	defer app.Close()
	return app.Run()
}

// Show wraps children in a padded app, then runs it.
func Show(name string, w, h int, children ...*kit.Node) {
	Run(ui.NewWith(name, [2]int{w, h}, ui.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, children...))
}

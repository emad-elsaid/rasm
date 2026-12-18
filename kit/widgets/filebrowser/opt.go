// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the initial selection, filters and dialog callbacks.
type Opt struct {
	kit.Opt
	File         string
	Mode         FBMode // "open", "save" or "directory"
	Multiple     bool
	HistoryLimit int      // Per navigation stack; nonpositive retains every directory.
	RecentLimit  int      // Recent directories; nonpositive retains all.
	Filters      []string // "Label\tpattern ..." entries
	Button       string
	OnChange     func(directory string)
	OnSubmit     func(paths []string)
}

// SPDX-License-Identifier: GPL-3.0-or-later

// Command file-list shows the sort controls on an empty directory listing.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/filelist"
)

func main() {
	// #region file-list
	list := rasm.Init(&filelist.Filelist{})
	// #endregion file-list
	example.Show("File list", 640, 200, list)
}

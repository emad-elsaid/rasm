// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	dir := b.TempDir()
	b.Chdir(dir)
	b.Setenv("HOME", dir)
	b.Setenv("XDG_CONFIG_HOME", dir)
	b.Setenv("RASM_BOOKMARKS", "bookmarks.txt")

	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&Filebrowser{Directory: dir})
		w.SetSearch("missing-asset")

		return w
	})
}

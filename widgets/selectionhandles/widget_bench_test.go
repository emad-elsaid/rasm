// SPDX-License-Identifier: GPL-3.0-or-later

package selectionhandles_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		editor := rasm.Init(&textarea.Textarea{Text: "Example"})
		editor.Ime().SetCaret(128, 80, 1, 20)
		editor.Ime().SetAnchor(rasm.Pixels(64, 80, 1, 20))

		return rasm.Init(&selectionhandles.SelectionHandles{Owner: editor})
	})
}

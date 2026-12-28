// SPDX-License-Identifier: GPL-3.0-or-later

package hotkey

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Hotkey{Label: "Save", Text: "Ctrl+S"})
	})
}

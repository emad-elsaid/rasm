// SPDX-License-Identifier: GPL-3.0-or-later

package logview

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&LogView{})
		w.Append("Started", "Ready")

		return w
	})
}

// SPDX-License-Identifier: GPL-3.0-or-later

package pie

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	actions := []rasm.MenuItem{{Text: "Open", Enabled: 1}, {Text: "Save", Enabled: 1}}

	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&Pie{Context: &rasm.Context{PointerX: 128, PointerY: 96}, Items: actions})

		w.Anim = 1

		return w
	})
}

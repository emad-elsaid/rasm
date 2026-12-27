// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		w := rasm.Init(&Frame{Content: []rasm.Widget{text.New("Scene", text.Opt{})}})

		w.SetText("Scene")

		return w
	})
}

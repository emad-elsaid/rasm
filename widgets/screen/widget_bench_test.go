// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Screen{
			Areas: []*area.Area{rasm.Init(&area.Area{EditorName: "Scene", Body: rasm.Init(&text.Text{Text: "Scene"})})},
		})
	})
}

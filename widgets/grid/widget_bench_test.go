// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Grid{Content: []rasm.Widget{content(), content()}})
	})
}

// SPDX-License-Identifier: GPL-3.0-or-later

package reorderable

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Reorderable{Content: []rasm.Widget{content(), content()}})
	})
}

// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Split{Left: content(), Right: content()})
	})
	b.Run("resizable", func(b *testing.B) {
		coretest.MeasureWidget(b, func() rasm.Widget {
			return rasm.Init(&Split{Left: content(), Right: content(), Resizable: true})
		})
	})
}
